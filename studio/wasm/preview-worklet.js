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

// Loop state independent of slots: applies to any song loaded, on swap, or via set-loop.
let loopRequested = false
let loopStartTick = 0
let loopEndTick = 0

// Scope (oscilloscope) state — master waveform ring buffer.
// Only active when scope is enabled via 'set-scope-enabled'.
const SCOPE_RING_FRAMES = 8192 // power of two, must match C++ analysis ring
let scopeRingL = null
let scopeRingR = null
let scopeWritePos = 0
let scopeEnabled = false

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
        // Apply pending loop intent to the newly loaded song.
        if (loopRequested) Module._song_set_loop(song, true)
        this.port.postMessage({
          type: 'loaded',
          slot,
          tickRate: Module._song_tick_rate(song),
          loopFlag: Module._song_loop_flag(song),
        })
        break
      }
      case 'swap':
        if (songs[msg.slot]) {
          active = msg.slot
          // Ensure loop intent follows the active slot.
          if (loopRequested) Module._song_set_loop(songs[active], true)
        }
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
        loopRequested = msg.enabled
        if (songs[active]) Module._song_set_loop(songs[active], msg.enabled)
        break
      case 'set-loop-region':
        loopStartTick = msg.startTick ?? 0
        loopEndTick = msg.endTick ?? 0
        break
      case 'set-scope-enabled':
        scopeEnabled = msg.enabled ?? false
        if (scopeEnabled) {
          // Allocate scope ring buffers on first enable.
          if (!scopeRingL) {
            scopeRingL = new Float32Array(SCOPE_RING_FRAMES)
            scopeRingR = new Float32Array(SCOPE_RING_FRAMES)
            scopeWritePos = 0
          }
          // Enable C++ analysis if available.
          if (songs[active] && Module._song_analysis_enabled) {
            Module._song_enable_analysis(songs[active])
          }
        } else {
          // Disable C++ analysis.
          if (songs[active] && Module._song_analysis_enabled) {
            Module._song_disable_analysis(songs[active])
          }
        }
        break
      case 'get-scope-data': {
        if (!scopeEnabled || !scopeRingL) {
          this.port.postMessage({ type: 'scope-data', frames: 0, left: [], right: [] })
          break
        }
        const frames = Math.min(msg.frames ?? 1024, SCOPE_RING_FRAMES)
        const left = new Float32Array(frames)
        const right = new Float32Array(frames)
        // Copy latest frames from ring buffer (newest at the end).
        const start = (scopeWritePos + SCOPE_RING_FRAMES - frames) % SCOPE_RING_FRAMES
        if (start + frames <= SCOPE_RING_FRAMES) {
          left.set(scopeRingL.subarray(start, start + frames))
          right.set(scopeRingR.subarray(start, start + frames))
        } else {
          const first = SCOPE_RING_FRAMES - start
          left.set(scopeRingL.subarray(start), 0)
          left.set(scopeRingL.subarray(0, frames - first), first)
          right.set(scopeRingR.subarray(start), 0)
          right.set(scopeRingR.subarray(0, frames - first), first)
        }
        this.port.postMessage({ type: 'scope-data', frames, left: Array.from(left), right: Array.from(right) })
        break
      }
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
      const l = heap[base + 2 * i] / 32768
      const r = heap[base + 2 * i + 1] / 32768
      left[i] = l
      right[i] = r

      // Write to scope ring buffer if enabled.
      if (scopeEnabled && scopeRingL) {
        scopeRingL[scopeWritePos] = l
        scopeRingR[scopeWritePos] = r
        scopeWritePos = (scopeWritePos + 1) % SCOPE_RING_FRAMES
      }
    }

    if (Module._song_finished(song)) {
      playing = false
      this.port.postMessage({ type: 'ended' })
    }
    return true
  }
}

registerProcessor('bym-preview', BymPreviewProcessor)