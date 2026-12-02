import { describe, expect, it, vi } from 'vitest'
import { WasmPreview } from './wasmEngine'

function readyPreview() {
  const preview = new WasmPreview()
  const postMessage = vi.fn()
  const ctx = {
    currentTime: 10,
    resume: vi.fn().mockResolvedValue(undefined),
  }
  Object.assign(preview as any, {
    ctx,
    ready: true,
    tickRate: 8,
    node: { port: { postMessage } },
  })
  return { preview, postMessage }
}

describe('WasmPreview playhead transport', () => {
  it('starts a newly loaded song at the requested tick', async () => {
    const { preview, postMessage } = readyPreview()
    await preview.playLoaded(24)

    expect(postMessage.mock.calls.map(([message]) => message)).toEqual([
      { type: 'swap', slot: 1 },
      { type: 'seek', seconds: 3 },
      { type: 'play' },
    ])
    expect(preview.playing).toBe(true)
    expect(preview.cursorTick()).toBe(24)
  })

  it('resumes an initialized song from a paused seek position', async () => {
    const { preview, postMessage } = readyPreview()
    preview.seekTick(16)
    postMessage.mockClear()

    await preview.play()
    expect(postMessage).toHaveBeenCalledWith({ type: 'play' })
    expect(preview.cursorTick()).toBe(16)
  })

  it('retains a playhead set before the audio engine is initialized', () => {
    const preview = new WasmPreview()
    preview.seekTick(32)
    expect((preview as any).startTick).toBe(32)
  })

  it('stop resets the playhead even before initialization', () => {
    const preview = new WasmPreview()
    preview.seekTick(32)
    preview.stop()
    expect((preview as any).startTick).toBe(0)
  })
})
