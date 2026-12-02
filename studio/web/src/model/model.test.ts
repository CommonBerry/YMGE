import { describe, expect, it } from 'vitest'
import { readFileSync, readdirSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { parsePitch, pitchName, isBlackKey, PITCH_COUNT } from './pitch'
import { parseTimeline, parseYmgl, serializeTimeline, serializeYmgl } from './ymgl'
import { addNote, deleteNote, hasOverlap, moveNote, resizeNote } from './edit'
import { buildSongSegments, songLength } from './song'
import { emptyProject, hasProjectNotes, type NoteEvent } from './types'
import { clampRowHeight, clampZoomX, MAX_ROW_HEIGHT, MAX_ZOOM_X, MIN_ROW_HEIGHT, MIN_ZOOM_X } from './viewport'

const here = dirname(fileURLToPath(import.meta.url))
const examplesDir = join(here, '..', '..', '..', '..', 'examples')

describe('pitch', () => {
  it('round-trips every note id', () => {
    for (let id = 0; id < PITCH_COUNT; id++) {
      expect(parsePitch(pitchName(id))).toBe(id)
    }
  })

  it('parses flats, case and octave wrap like the Go compiler', () => {
    expect(parsePitch('C#4')).toBe(49)
    expect(parsePitch('Db4')).toBe(49)
    expect(parsePitch('a4')).toBe(57)
    expect(parsePitch('Cb4')).toBe(47) // B3
    expect(parsePitch('B#3')).toBe(48) // C4
    expect(parsePitch('A4')).toBe(57)
    expect(parsePitch('G6')).toBe(79)
    expect(parsePitch('D#9')).toBe(111)
  })

  it('rejects out-of-range and malformed names', () => {
    for (const bad of ['E9', 'C10', 'C-1', 'H2', 'C', 'C##4', 'G#']) {
      expect(parsePitch(bad)).toBeNull()
    }
  })

  it('classifies black keys', () => {
    expect(isBlackKey(parsePitch('C#4')!)).toBe(true)
    expect(isBlackKey(parsePitch('C4')!)).toBe(false)
  })
})

describe('timeline', () => {
  it('parses notes, holds and rests', () => {
    const { notes, length } = parseTimeline('C4 - - . G4 | - . .')
    expect(length).toBe(8)
    expect(notes).toEqual([
      { pitch: 48, start: 0, duration: 3 },
      { pitch: 55, start: 4, duration: 2 },
    ])
  })

  it('accepts attached bars and escaped newlines like the Go compiler', () => {
    const { notes, length } = parseTimeline('C0|-\n.|D#9')
    expect(length).toBe(4)
    expect(notes).toEqual([
      { pitch: 0, start: 0, duration: 2 },
      { pitch: 111, start: 3, duration: 1 },
    ])
  })

  it('serializes back to an equivalent token stream', () => {
    const original = 'C4 - - . G4 - . .'
    const { notes, length } = parseTimeline(original)
    expect(serializeTimeline(notes, length, 4)).toBe(original)
  })

  it('inserts bar separators every 4 beats', () => {
    const { notes } = parseTimeline('C4 - - -')
    const out = serializeTimeline(notes, 32, 4)
    expect(out.split(' | ')).toHaveLength(2)
    expect(out.startsWith('C4 ')).toBe(true)
  })

  it('extends length when a note passes the previous end', () => {
    const notes: NoteEvent[] = [{ pitch: 48, start: 0, duration: 4 }]
    expect(serializeTimeline(notes, 2, 4).split(' ')).toHaveLength(4)
  })
})

describe('ymgl document', () => {
  const files = readdirSync(examplesDir).filter((f) => f.endsWith('.ymgl'))

  it('finds the official examples', () => {
    expect(files.length).toBeGreaterThanOrEqual(6)
  })

  for (const file of files) {
    it(`round-trips ${file} (parse -> serialize -> parse)`, () => {
      const src = readFileSync(join(examplesDir, file), 'utf8')
      const first = parseYmgl(src)
      const second = parseYmgl(serializeYmgl(first))
      expect(second).toEqual(first)
    })
  }

  it('preserves timeline event equivalence on every channel', () => {
    for (const file of files) {
      const src = readFileSync(join(examplesDir, file), 'utf8')
      const doc = parseYmgl(src)
      const out = parseYmgl(serializeYmgl(doc))
      for (const [i, track] of doc.tracks.entries()) {
        for (const [j, channel] of track.channels.entries()) {
          expect(out.tracks[i].channels[j].notes).toEqual(channel.notes)
          expect(out.tracks[i].lengthTicks).toBe(track.lengthTicks)
        }
      }
    }
  })

  it('parses explicit FM presets with defaults', () => {
    const src = `metadata { bpm: 120, ticks_per_beat: 4 }
instruments {
  custom: {
    algo: 0, fb: 2, pan: 3, ams: 1, pms: 2,
    op1: { dt: 0, mul: 1, tl: 40, ar: 31, d1r: 8, d2r: 4, sl: 3, rr: 8, ssg: 0 },
    op2: { dt: 0, mul: 2, tl: 28, ar: 31, d1r: 8, d2r: 4, sl: 3, rr: 8, ssg: 0 },
    op3: { dt: 0, mul: 3, tl: 16, ar: 31, d1r: 8, d2r: 4, sl: 3, rr: 8, ssg: 0 },
    op4: { dt: 0, mul: 1, tl: 0, ar: 31, d1r: 8, d2r: 4, sl: 3, rr: 8, ssg: 0 }
  }
}
track main { ch1 { instrument: custom, notes: "A4 - - -" } }
play { run: main }
`
    const doc = parseYmgl(src)
    expect(doc.instruments[0].preset?.algo).toBe(0)
    expect(doc.instruments[0].preset?.ops[3].tl).toBe(0)
    expect(parseYmgl(serializeYmgl(doc))).toEqual(doc)
  })

  it('applies mute and solo for preview only', () => {
    const src = readFileSync(join(examplesDir, 'demo.ymgl'), 'utf8')
    const doc = parseYmgl(src)
    const muted = serializeYmgl(doc, { mute: new Set([1]) })
    const mutedDoc = parseYmgl(muted)
    const ch1 = mutedDoc.tracks[0].channels.find((c) => c.number === 1)!
    expect(ch1.notes).toEqual([])
    expect(mutedDoc.tracks[0].channels.find((c) => c.number === 2)!.notes.length).toBeGreaterThan(0)

    const soloed = parseYmgl(serializeYmgl(doc, { solo: new Set([2]) }))
    expect(soloed.tracks[0].channels.find((c) => c.number === 1)!.notes).toEqual([])
    expect(soloed.tracks[0].channels.find((c) => c.number === 2)!.notes.length).toBeGreaterThan(0)
  })
})

describe('chronological song overview', () => {
  it('shows every city-escape section in play order, including repeated runs', () => {
    const doc = parseYmgl(readFileSync(join(examplesDir, 'city-escape.ymgl'), 'utf8'))
    const segments = buildSongSegments(doc)
    expect(segments.map((s) => s.track.name)).toEqual([
      'intro', 'verse', 'chorus', 'bridge', 'verse', 'chorus',
    ])
    expect(segments.map((s) => [s.startTick, s.endTick])).toEqual([
      [0, 64], [64, 192], [192, 320], [320, 384], [384, 512], [512, 640],
    ])
    expect(songLength(segments)).toBe(640)
    expect(segments.find((s) => s.loopStart)?.startTick).toBe(64)

    const importedNotes = doc.tracks.reduce(
      (sum, track) => sum + track.channels.reduce((n, channel) => n + channel.notes.length, 0),
      0,
    )
    const displayedNotes = segments.reduce(
      (sum, segment) => sum + segment.track.channels.reduce((n, channel) => n + channel.notes.length, 0),
      0,
    )
    expect(importedNotes).toBe(841)
    // verse and chorus occur twice in the arrangement, so their notes are
    // intentionally drawn twice in the read-only chronological overview.
    expect(displayedNotes).toBe(1448)
  })

  it('appends a loop-only track and falls back to drafts without play steps', () => {
    const doc = parseYmgl(readFileSync(join(examplesDir, 'demo.ymgl'), 'utf8'))
    doc.play = [{ kind: 'loop', track: 'main' }]
    const segments = buildSongSegments(doc)
    expect(segments).toHaveLength(1)
    expect(segments[0].loopStart).toBe(true)

    doc.play = []
    expect(buildSongSegments(doc).map((s) => s.track.name)).toEqual(['main', 'drums'])
  })
})

describe('playback eligibility and viewport bounds', () => {
  it('requires at least one note in any track before playing', () => {
    const doc = emptyProject()
    expect(hasProjectNotes(doc)).toBe(false)
    doc.tracks[0].channels[0].notes.push({ pitch: 60, start: 0, duration: 1 })
    expect(hasProjectNotes(doc)).toBe(true)

    doc.tracks[0].channels[0].notes = []
    doc.tracks.push({ name: 'other', lengthTicks: 4, channels: [{ number: 2, instrument: 'lead', notes: [{ pitch: 61, start: 0, duration: 1 }] }] })
    expect(hasProjectNotes(doc)).toBe(true)
  })

  it('keeps horizontal and vertical zoom within human-scale bounds', () => {
    expect(clampZoomX(0.01)).toBe(MIN_ZOOM_X)
    expect(clampZoomX(1000)).toBe(MAX_ZOOM_X)
    expect(clampZoomX(Number.NaN)).toBe(12)
    expect(clampRowHeight(0)).toBe(MIN_ROW_HEIGHT)
    expect(clampRowHeight(1000)).toBe(MAX_ROW_HEIGHT)
    expect(clampRowHeight(Number.NaN)).toBe(16)
  })
})

describe('monophonic editing', () => {
  const note = (pitch: number, start: number, duration: number): NoteEvent => ({ pitch, start, duration })

  it('trims the previous note tail on overlap', () => {
    const notes = addNote([note(48, 0, 8)], note(50, 4, 4))
    expect(hasOverlap(notes)).toBe(false)
    expect(notes[0]).toEqual(note(48, 0, 4))
  })

  it('shifts a note that starts inside the new note and ends after it', () => {
    const notes = addNote([note(50, 6, 8)], note(48, 4, 4))
    expect(hasOverlap(notes)).toBe(false)
    expect(notes.find((n) => n.pitch === 50)).toEqual(note(50, 8, 6))
  })

  it('drops fully contained notes', () => {
    const notes = addNote([note(50, 2, 2), note(52, 6, 2)], note(48, 0, 10))
    expect(notes).toEqual([note(48, 0, 10)])
  })

  it('move and resize keep the invariant', () => {
    let notes = [note(48, 0, 4), note(50, 8, 4)]
    const target = notes[0]
    notes = moveNote(notes, target, 6, 60)
    expect(hasOverlap(notes)).toBe(false)
    const moving = notes.find((n) => n.pitch === 60)!
    expect(moving.start).toBe(6)
    notes = resizeNote(notes, notes.find((n) => n.pitch === 50)!, 12)
    expect(hasOverlap(notes)).toBe(false)
  })

  it('delete removes only the target', () => {
    const a = note(48, 0, 4)
    const b = note(50, 8, 4)
    expect(deleteNote([a, b], a)).toEqual([b])
  })
})
