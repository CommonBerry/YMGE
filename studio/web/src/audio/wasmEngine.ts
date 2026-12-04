// TypeScript wrapper around the AudioWorklet preview engine.
// Owns the AudioContext, the worklet node and the transport state; the
// cursor is derived from the audio clock (sample-accurate for the UI).
// Double-buffered slots allow hot-swapping a freshly compiled .bym without
// stopping playback.

export interface LoadedSong {
  tickRate: number
  loopFlag: boolean
}

export interface ScopeData {
  frames: number
  left: Float32Array
  right: Float32Array
}

// Any unresponsive AudioWorklet step falls back to WAV after two seconds.
export const WORKLET_TIMEOUT_MS = 2000

export function withTimeout<T>(promise: Promise<T>, ms: number, label: string): Promise<T> {
  return Promise.race([
    promise,
    new Promise<T>((_, reject) => setTimeout(() => reject(new Error(`${label} timed out after ${ms}ms`)), ms)),
  ])
}

export class WasmPreview {
  private ctx: AudioContext | null = null
  private node: AudioWorkletNode | null = null
  private pending = new Map<number, (song: LoadedSong) => void>()
  private activeSlot = 0
  private tickRate = 0
  private startTick = 0
  private startCtxTime = 0
  private playingFlag = false
  private ready = false

  // Loop state (persisted across loads/swaps).
  private loopEnabled = true
  private loopStartTick = 0
  private loopEndTick = 0
  private songLoopFlag = false // whether the .bym has a loop point at all
  private pendingLoopRegion = false // region not yet sent to worklet

  onEnded: (() => void) | null = null
  onError: ((message: string) => void) | null = null

  get playing(): boolean {
    return this.playingFlag
  }

  get rate(): number {
    return this.tickRate
  }

  get isLooping(): boolean {
    return this.loopEnabled
  }

  async init(): Promise<void> {
    if (this.ready) return
    this.ctx = new AudioContext({ latencyHint: 'interactive' })
    console.log('[WasmPreview] AudioContext created, adding module...')
    await withTimeout(this.ctx.audioWorklet.addModule('/wasm/preview-worklet.js'), WORKLET_TIMEOUT_MS, 'audioWorklet.addModule')
    console.log('[WasmPreview] addModule resolved, creating node...')
    this.node = new AudioWorkletNode(this.ctx, 'bym-preview', {
      numberOfInputs: 0,
      numberOfOutputs: 1,
      outputChannelCount: [2],
    })
    this.node.port.onmessage = (event) => this.onMessage(event.data)
    this.node.connect(this.ctx.destination)
    await new Promise<void>((resolve, reject) => {
      const timer = setTimeout(() => reject(new Error('worklet init timeout')), WORKLET_TIMEOUT_MS)
      this.readyResolve = () => {
        clearTimeout(timer)
        resolve()
      }
    })
    console.log('[WasmPreview] worklet ready')
    this.ready = true
    // Apply any pending loop state after init.
    if (this.loopEnabled && this.songLoopFlag) this.sendLoopRegion()
  }

  private readyResolve: (() => void) | null = null

  private onMessage(msg: { type: string; slot?: number; tickRate?: number; loopFlag?: boolean; message?: string }) {
    switch (msg.type) {
      case 'ready':
        this.readyResolve?.()
        break
      case 'loaded': {
        const slot = msg.slot!
        this.pending.get(slot)?.({ tickRate: msg.tickRate!, loopFlag: msg.loopFlag! })
        this.pending.delete(slot)
        break
      }
      case 'ended':
        this.playingFlag = false
        this.onEnded?.()
        break
      case 'error':
        this.onError?.(msg.message ?? 'unknown worklet error')
        break
    }
  }

  private sendLoopRegion() {
    if (!this.node || !this.songLoopFlag) return
    this.node.port.postMessage({
      type: 'set-loop-region',
      startTick: this.loopStartTick,
      endTick: this.loopEndTick,
    })
    this.pendingLoopRegion = false
  }

  /** Compiles are posted to the inactive slot so the current song keeps
   * playing while the new one loads. */
  async load(bytes: Uint8Array): Promise<LoadedSong> {
    await this.init()
    const slot = 1 - this.activeSlot
    const promise = new Promise<LoadedSong>((resolve) => this.pending.set(slot, resolve))
    this.node!.port.postMessage({
      type: 'load',
      slot,
      bytes: bytes.buffer.slice(bytes.byteOffset, bytes.byteOffset + bytes.byteLength),
      rate: this.ctx!.sampleRate,
    })
    const song = await withTimeout(promise, WORKLET_TIMEOUT_MS, 'worklet song load')
    this.tickRate = song.tickRate
    this.songLoopFlag = song.loopFlag
    // Apply loop intent to the newly loaded song.
    if (this.loopEnabled && this.songLoopFlag) {
      this.node!.port.postMessage({ type: 'set-loop', enabled: true })
      this.pendingLoopRegion = true
    }
    return song
  }

  /** Activates the slot loaded by the last load() call. */
  private swap() {
    this.activeSlot = 1 - this.activeSlot
    this.node!.port.postMessage({ type: 'swap', slot: this.activeSlot })
    // Ensure loop intent follows the active slot.
    if (this.loopEnabled && this.songLoopFlag) {
      this.node!.port.postMessage({ type: 'set-loop', enabled: true })
      if (this.pendingLoopRegion) this.sendLoopRegion()
    }
  }

  /** Hot-swap: seek the freshly loaded slot to the current cursor and
   * activate it without pausing. */
  hotSwap() {
    const tick = this.cursorTick()
    this.node!.port.postMessage({ type: 'seek', slot: 1 - this.activeSlot, seconds: tick / this.tickRate })
    this.swap()
    this.startTick = tick
    this.startCtxTime = this.ctx!.currentTime
    // destroy the previously active slot on the next tick of the event loop
    const old = 1 - this.activeSlot
    setTimeout(() => this.node?.port.postMessage({ type: 'destroy', slot: old }), 50)
  }

  async play() {
    await this.init()
    console.log('[WasmPreview] resuming AudioContext...')
    await withTimeout(this.ctx!.resume(), WORKLET_TIMEOUT_MS, 'AudioContext.resume')
    console.log('[WasmPreview] AudioContext resumed, state:', this.ctx!.state)
    this.startCtxTime = this.ctx!.currentTime
    this.node!.port.postMessage({ type: 'play' })
    this.playingFlag = true
  }

  /** First play after a fresh load: activate the loaded slot, seek to the
   * requested playhead (including a pre-play ruler drag), then start. */
  async playLoaded(startTick = 0) {
    this.swap()
    this.startTick = Math.max(0, startTick)
    this.node!.port.postMessage({ type: 'seek', seconds: this.startTick / this.tickRate })
    // Apply loop region now that the song is active.
    if (this.loopEnabled && this.songLoopFlag && this.pendingLoopRegion) {
      this.sendLoopRegion()
    }
    await this.play()
  }

  pause() {
    if (!this.ready) return
    this.startTick = this.cursorTick()
    this.node!.port.postMessage({ type: 'pause' })
    this.playingFlag = false
  }

  stop() {
    this.playingFlag = false
    this.startTick = 0
    if (!this.ready) return
    this.node!.port.postMessage({ type: 'stop' })
  }

  seekTick(tick: number) {
    // Keep the position even before init/load; playLoaded() consumes it when
    // the first song becomes available. This also covers the WAV fallback.
    this.startTick = Math.max(0, tick)
    if (!this.ready || this.tickRate === 0) return
    this.node!.port.postMessage({ type: 'seek', seconds: this.startTick / this.tickRate })
    this.startCtxTime = this.ctx!.currentTime
  }

  setLoop(enabled: boolean) {
    this.loopEnabled = enabled
    this.node?.port.postMessage({ type: 'set-loop', enabled })
  }

  /** Call after the song arrangement is known to set the loop region for the
   * cursor. If the song has no loop point, this disables loop for the cursor. */
  setLoopRegion(startTick: number, endTick: number, hasLoopPoint: boolean) {
    this.loopStartTick = startTick
    this.loopEndTick = endTick
    this.songLoopFlag = hasLoopPoint
    if (hasLoopPoint && this.loopEnabled) {
      this.pendingLoopRegion = true
      if (this.ready) this.sendLoopRegion()
    }
  }

  /** Enable or disable the oscilloscope (scope) in the worklet.
   * When enabled, the worklet captures master waveform into a ring buffer. */
  setScopeEnabled(enabled: boolean) {
    this.node?.port.postMessage({ type: 'set-scope-enabled', enabled })
  }

  /** Request the latest scope waveform data from the worklet.
   * Returns up to `maxFrames` of stereo float32 samples (-1..1). */
  async getScopeData(maxFrames = 1024): Promise<ScopeData> {
    if (!this.ready || !this.node) return { frames: 0, left: new Float32Array(0), right: new Float32Array(0) }
    return new Promise((resolve) => {
      const handler = (event: MessageEvent) => {
        const msg = event.data
        if (msg.type === 'scope-data') {
          this.node!.port.onmessage = (e) => this.onMessage(e.data)
          resolve({
            frames: msg.frames,
            left: new Float32Array(msg.left),
            right: new Float32Array(msg.right),
          })
        }
      }
      // Temporarily replace the message handler.
      const originalHandler = this.node!.port.onmessage
      this.node!.port.onmessage = handler
      this.node!.port.postMessage({ type: 'get-scope-data', frames: maxFrames })
      // Timeout fallback.
      setTimeout(() => {
        this.node!.port.onmessage = originalHandler
        resolve({ frames: 0, left: new Float32Array(0), right: new Float32Array(0) })
      }, 100)
    })
  }

  cursorTick(): number {
    if (!this.ctx || this.tickRate === 0) return 0
    if (!this.playingFlag) return this.startTick
    let elapsed = this.ctx.currentTime - this.startCtxTime
    let tick = this.startTick + elapsed * this.tickRate

    // Loop-aware cursor: if loop is enabled and we have a loop region,
    // wrap the cursor inside [loopStartTick, loopEndTick).
    if (this.loopEnabled && this.songLoopFlag && this.loopEndTick > this.loopStartTick) {
      const loopLength = this.loopEndTick - this.loopStartTick
      if (tick >= this.loopEndTick) {
        const over = tick - this.loopEndTick
        const loops = Math.floor(over / loopLength) + 1
        tick = this.loopStartTick + (over % loopLength)
        // Adjust startCtxTime so subsequent calls stay in sync.
        this.startCtxTime += loops * loopLength / this.tickRate
      }
    }
    return tick
  }

  destroy() {
    this.node?.disconnect()
    void this.ctx?.close()
    this.ctx = null
    this.node = null
    this.ready = false
  }
}