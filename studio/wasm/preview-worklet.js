// YMGE Studio preview AudioWorklet: runs the same libbym+ymfm build that
// was proven bit-identical to bymplay (see studio/wasm/poc.mjs).
// The engine renders into a pre-allocated scratch buffer; nothing is
// allocated per process() call after init.
//
// AudioWorkletGlobalScope has neither ES-module imports nor importScripts().
// build.sh prepends the single-file UMD engine to this processor, producing
// one self-contained module with BYMModule and the embedded WASM in scope.
const MAX_FRAMES = 4096 // upper bound for one process() quantum

let Module = null
let scratchPtr = 0
const songs = [null, null] // double buffer for hot-swap
let active = 0
let playing = false

function silence(output) {
  for (const channel of output) channel.fill(0)
}

class BymPreviewProcessor extends AudioWorkletProcessor {
  constructor() {
    super()
    this.port.onmessage = (event) => this.onMessage(event.data)
    this.port.postMessage({ type: 'init-start' })
    BYMModule().then((module) => {
      Module = module
      scratchPtr = Module._malloc(MAX_FRAMES * 4)
      this.port.postMessage({ type: 'ready' })
    }).catch((err) => {
      this.port.postMessage({ type: 'error', message: String(err) })
    })
  }

  onMessage(msg) {
    switch (msg.type) {
      case 'load': {
        if (!Module) return
        const slot = msg.slot
        if (songs[slot]) {
          Module._song_destroy(songs[slot])
          songs[slot] = null
        }
        const bytes = new Uint8Array(msg.bytes)
        const ptr = Module._malloc(bytes.length)
        Module.HEAPU8.set(bytes, ptr)
        const song = Module._song_create(ptr, bytes.length, msg.rate)
        Module._free(ptr)
        if (!song) {
          this.port.postMessage({ type: 'error', message: 'invalid .bym image' })
          return
        }
        songs[slot] = song
        this.port.postMessage({
          type: 'loaded',
          slot,
          tickRate: Module._song_tick_rate(song),
          loopFlag: Module._song_loop_flag(song),
        })
        break
      }
      case 'swap':
        if (songs[msg.slot]) active = msg.slot
        break
      case 'play':
        playing = true
        break
      case 'pause':
        playing = false
        break
      case 'stop':
        playing = false
        if (songs[active]) Module._song_reset(songs[active])
        break
      case 'seek': {
        const slot = msg.slot ?? active
        if (songs[slot]) Module._song_seek_seconds(songs[slot], msg.seconds)
        break
      }
      case 'set-loop':
        if (songs[active]) Module._song_set_loop(songs[active], msg.enabled)
        break
      case 'destroy':
        if (songs[msg.slot]) {
          Module._song_destroy(songs[msg.slot])
          songs[msg.slot] = null
        }
        break
    }
  }

  process(_inputs, outputs) {
    const output = outputs[0]
    const song = songs[active]
    if (!Module || !song || !playing) {
      silence(output)
      return true
    }
    const frames = output[0].length
    if (frames > MAX_FRAMES) {
      silence(output)
      return true
    }

    Module._song_render(song, scratchPtr, frames)
    const heap = Module.HEAP16
    const base = scratchPtr >> 1
    const left = output[0]
    const right = output.length > 1 ? output[1] : output[0]
    for (let i = 0; i < frames; i++) {
      left[i] = heap[base + 2 * i] / 32768
      right[i] = heap[base + 2 * i + 1] / 32768
    }

    if (Module._song_finished(song)) {
      playing = false
      this.port.postMessage({ type: 'ended' })
    }
    return true
  }
}

registerProcessor('bym-preview', BymPreviewProcessor)
