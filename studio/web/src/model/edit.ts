// Monophonic editing rules (one note at a time per YM2612 channel).
// The edited note always wins; neighbours are shortened, shifted or removed
// so no two notes overlap inside a channel. Pure functions for testability.

import type { NoteEvent } from './types'

function overlaps(a: NoteEvent, b: NoteEvent): boolean {
  return a.start < b.start + b.duration && b.start < a.start + a.duration
}

/** Resolves every overlap against `edited`, returning a sorted note list. */
export function clampAround(notes: NoteEvent[], edited: NoteEvent): NoteEvent[] {
  const out: NoteEvent[] = []
  const editEnd = edited.start + edited.duration
  for (const other of notes) {
    if (other === edited || !overlaps(edited, other)) {
      if (other !== edited) out.push(other)
      continue
    }
    const otherEnd = other.start + other.duration
    if (other.start < edited.start && otherEnd > editEnd) {
      // Other spans the whole edited note: shorten to the left part; the
      // right part is dropped (monophonic channels have no split primitive).
      out.push({ ...other, duration: edited.start - other.start })
    } else if (other.start < edited.start) {
      // Other starts before and ends inside: trim its tail.
      out.push({ ...other, duration: edited.start - other.start })
    } else if (otherEnd > editEnd) {
      // Other starts inside and ends after: shift its start to the edit end.
      out.push({ ...other, start: editEnd, duration: otherEnd - editEnd })
    }
    // Fully contained notes are dropped.
  }
  out.push(edited)
  return sortNotes(out.filter((n) => n.duration > 0))
}

export function sortNotes(notes: NoteEvent[]): NoteEvent[] {
  return [...notes].sort((a, b) => a.start - b.start || a.pitch - b.pitch)
}

/** Adds a note, clamping neighbours. */
export function addNote(notes: NoteEvent[], note: NoteEvent): NoteEvent[] {
  return clampAround(notes, note)
}

/** Moves an existing note (matched by identity) to a new start/pitch. */
export function moveNote(notes: NoteEvent[], note: NoteEvent, start: number, pitch: number): NoteEvent[] {
  return clampAround(notes.filter((n) => n !== note), { ...note, start, pitch })
}

/** Resizes an existing note (matched by identity). */
export function resizeNote(notes: NoteEvent[], note: NoteEvent, duration: number): NoteEvent[] {
  return clampAround(notes.filter((n) => n !== note), { ...note, duration: Math.max(1, duration) })
}

export function deleteNote(notes: NoteEvent[], note: NoteEvent): NoteEvent[] {
  return notes.filter((n) => n !== note)
}

/** Validates the monophonic invariant (used by tests and debug checks). */
export function hasOverlap(notes: NoteEvent[]): boolean {
  const sorted = sortNotes(notes)
  for (let i = 1; i < sorted.length; i++) {
    if (sorted[i].start < sorted[i - 1].start + sorted[i - 1].duration) return true
  }
  return false
}
