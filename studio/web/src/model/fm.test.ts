import { beforeAll, describe, expect, it } from 'vitest'
import {
  CARRIER_MASKS, clampPreset, hasAudibleCarrier, isCarrier, ALGO_DIAGRAMS, FM_RANGES,
} from './fm'
import { auditionProject } from './audition'
import { parseYmgl, serializeYmgl } from './ymgl'
import type { FmPreset } from '../api/client'

function preset(tl = 0): FmPreset {
  const op = () => ({ dt: 0, mul: 1, tl, ar: 31, d1r: 0, d2r: 0, sl: 0, rr: 15, ssg: 0 })
  return { algo: 0, fb: 0, pan: 3, ams: 0, pms: 0, ops: [op(), op(), op(), op()] }
}

describe('fm carriers', () => {
  it('matches the ymfm/Go carrier masks', () => {
    expect(CARRIER_MASKS).toEqual([0x8, 0x8, 0x8, 0x8, 0xa, 0xe, 0xe, 0xf])
    // algo 4: OP2 and OP4 are carriers
    expect(isCarrier(4, 1)).toBe(true)
    expect(isCarrier(4, 3)).toBe(true)
    expect(isCarrier(4, 0)).toBe(false)
    // algo 7: everyone is a carrier
    for (let i = 0; i < 4; i++) expect(isCarrier(7, i)).toBe(true)
    // algo 0: only OP4
    expect(isCarrier(0, 3)).toBe(true)
    expect(isCarrier(0, 2)).toBe(false)
  })

  it('has a diagram with 4 nodes for every algorithm', () => {
    for (const diagram of ALGO_DIAGRAMS) {
      expect(diagram.nodes).toHaveLength(4)
      for (const edge of diagram.edges) {
        expect(edge.from).toBeGreaterThanOrEqual(1)
        expect(edge.from).toBeLessThanOrEqual(4)
      }
    }
  })
})

describe('clampPreset', () => {
  it('clamps every field to the hardware ranges', () => {
    const p = preset()
    p.algo = 99
    p.fb = -3
    p.pan = 12
    p.ops[0].tl = 300
    p.ops[1].mul = 16
    p.ops[2].ar = -1
    const clamped = clampPreset(p)
    expect(clamped.algo).toBe(7)
    expect(clamped.fb).toBe(0)
    expect(clamped.pan).toBe(3)
    expect(clamped.ops[0].tl).toBe(FM_RANGES.tl)
    expect(clamped.ops[1].mul).toBe(15)
    expect(clamped.ops[2].ar).toBe(0)
  })
})

describe('hasAudibleCarrier', () => {
  it('rejects an all-silent patch (E_PRESET rule)', () => {
    expect(hasAudibleCarrier(preset(127))).toBe(false)
    expect(hasAudibleCarrier(preset(0))).toBe(true)
  })

  it('only carriers count: silent OP4 in algo 0 is silent even with others audible', () => {
    const p = preset(0)
    p.algo = 0
    p.ops[3].tl = 127 // the only carrier of algo 0
    expect(hasAudibleCarrier(p)).toBe(false)
    p.algo = 7 // in algo 7 the other operators become carriers
    expect(hasAudibleCarrier(p)).toBe(true)
  })
})

describe('audition project', () => {
  it('builds a valid one-note .ymgl that round-trips', () => {
    const doc = auditionProject(preset())
    const src = serializeYmgl(doc)
    const parsed = parseYmgl(src)
    expect(parsed.instruments[0].preset).toEqual(doc.instruments[0].preset)
    expect(parsed.tracks[0].channels[0].notes).toEqual([{ pitch: 57, start: 0, duration: 12 }])
  })
})

// e2e: the audition flow must render real audio through /api/render.
const base = process.env.STUDIO_URL ?? 'http://127.0.0.1:8080'
let serverUp = false
beforeAll(async () => {
  try {
    serverUp = (await fetch(base + '/api/health', { signal: AbortSignal.timeout(2000) })).ok
  } catch {
    serverUp = false
  }
})

describe('e2e: preset audition renders WAV', () => {
  it('renders a built-in style preset as an explicit patch', async (ctx) => {
    if (!serverUp) {
      ctx.skip()
      return
    }
    const styles = (await (await fetch(base + '/api/presets')).json()).styles
    const heavy = styles.find((s: { name: string }) => s.name === 'heavy_bass')
    const res = await fetch(base + '/api/render', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ymgl: serializeYmgl(auditionProject(heavy.preset)) }),
    })
    if (!res.ok) throw new Error(`audition render failed: ${await res.text()}`)
    expect(res.headers.get('content-type')).toBe('audio/wav')
    const wav = new Uint8Array(await res.arrayBuffer())
    expect(wav.length).toBeGreaterThan(48000 * 4) // > 1 second
    expect(String.fromCharCode(...wav.slice(0, 4))).toBe('RIFF')
  })

  it('rejects an all-silent patch with a structured E_PRESET error', async (ctx) => {
    if (!serverUp) {
      ctx.skip()
      return
    }
    const res = await fetch(base + '/api/render', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ymgl: serializeYmgl(auditionProject(preset(127))) }),
    })
    expect(res.status).toBe(422)
    const body = await res.json()
    expect(body.errors.length).toBeGreaterThan(0)
  })
})
