// Pitch model mirrors compiler/internal/notes: 112 notes, C0..D#9.
// The numeric id is the semitone index from C0 and equals the .bym note ID
// (opcode = 0x10 + id).

export const PITCH_COUNT = 112 // C0..D#9

const SHARP_NAMES = ['C', 'C#', 'D', 'D#', 'E', 'F', 'F#', 'G', 'G#', 'A', 'A#', 'B'] as const
const LETTER_PITCH: Record<string, number> = { C: 0, D: 2, E: 4, F: 5, G: 7, A: 9, B: 11 }
const BLACK_KEYS = new Set([1, 3, 6, 8, 10])

export function pitchName(id: number): string {
  if (id < 0 || id >= PITCH_COUNT) return '?'
  return SHARP_NAMES[id % 12] + Math.floor(id / 12)
}

/** Parses names such as "C#4", "Db4", "a4" (same rules as notes.Parse). */
export function parsePitch(name: string): number | null {
  if (name.length < 2 || name.length > 3) return null
  const letter = name[0].toUpperCase()
  if (!(letter in LETTER_PITCH)) return null

  let pitch = LETTER_PITCH[letter]
  let accidental = 0
  let octIndex = 1
  if (name.length === 3) {
    octIndex = 2
    if (name[1] === '#') accidental = 1
    else if (name[1] === 'b' || name[1] === 'B') accidental = -1
    else return null
  }
  const octChar = name[octIndex]
  if (octChar < '0' || octChar > '9') return null
  let octave = octChar.charCodeAt(0) - 48

  pitch += accidental
  if (pitch < 0) {
    pitch += 12
    octave--
  } else if (pitch >= 12) {
    pitch -= 12
    octave++
  }
  if (octave < 0 || octave > 9 || (octave === 9 && pitch > 3)) return null
  return octave * 12 + pitch
}

export function isBlackKey(id: number): boolean {
  return BLACK_KEYS.has(id % 12)
}
