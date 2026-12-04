// TypeScript wrapper around the AudioWorklet preview engine.
// Owns the AudioContext, the worklet node and the transport state; the
// cursor is derived from the audio clock (sample-accurate for the UI).
// Double-buffered slots allow hot-swapping a freshly compiled .bym without
// stopping playback.

export interface LoadedSong {
  tickRate: number
  loopFlag: boolean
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

  onEnded: (() => void) | null = null
  onError: ((message: string) => void) | null = null

  get playing(): boolean {
    return this.playingFlag
  }

  get rate(): number {
    return this.tickRate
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
    return song
  }

  /** Activates the slot loaded by the last load() call. */
  private swap() {
    this.activeSlot = 1 - this.activeSlot
    this.node!.port.postMessage({ type: 'swap', slot: this.activeSlot })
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
    this.node?.port.postMessage({ type: 'set-loop', enabled })
  }

  cursorTick(): number {
    if (!this.ctx || this.tickRate === 0) return 0
    if (!this.playingFlag) return this.startTick
    return this.startTick + (this.ctx.currentTime - this.startCtxTime) * this.tickRate
  }

  destroy() {
    this.node?.disconnect()
    void this.ctx?.close()
    this.ctx = null
    this.node = null
    this.ready = false
  }
}
