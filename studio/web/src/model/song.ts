// Chronological, read-only overview of a .ymgl arrangement. The document is
// still edited track by track; this model only maps the play block to global
// ticks so the piano roll can display every section without flattening tracks.

import type { Project, Track } from './types'

export const SONG_VIEW = '__song__'

export interface SongSegment {
  track: Track
  /** Global start in the compiled song timeline. */
  startTick: number
  /** Exclusive global end. */
  endTick: number
  /** This segment is the target of the final loop (or of metadata.loop). */
  loopStart: boolean
  /** Zero-based occurrence of this track in the play sequence. */
  occurrence: number
}

function trackEnd(track: Track): number {
  let end = track.lengthTicks
  for (const channel of track.channels) {
    for (const note of channel.notes) end = Math.max(end, note.start + note.duration)
  }
  return end
}

/** Expands run statements exactly like ymglc. A loop statement selects the
 * loop point; its track is appended only when it was not already run. */
export function buildSongSegments(project: Project): SongSegment[] {
  const byName = new Map(project.tracks.map((track) => [track.name, track]))
  const runs = project.play.filter((step) => step.kind === 'run')
  const names = runs.map((step) => step.track)
  const loop = project.play.find((step) => step.kind === 'loop')
  if (loop && !names.includes(loop.track)) names.push(loop.track)

  // Keep malformed/imported drafts visible even before their play block is
  // complete. Valid compiled songs always take the branch above.
  if (names.length === 0) names.push(...project.tracks.map((track) => track.name))

  const segments: SongSegment[] = []
  const occurrences = new Map<string, number>()
  let tick = 0
  for (const name of names) {
    const track = byName.get(name)
    if (!track) continue
    const occurrence = occurrences.get(name) ?? 0
    occurrences.set(name, occurrence + 1)
    const end = tick + trackEnd(track)
    segments.push({ track, startTick: tick, endTick: end, loopStart: false, occurrence })
    tick = end
  }

  const loopName = loop?.track
  const loopSegment = loopName
    ? segments.find((segment) => segment.track.name === loopName)
    : project.metadata.loop
      ? segments[0]
      : undefined
  if (loopSegment) loopSegment.loopStart = true
  return segments
}

export function songLength(segments: SongSegment[]): number {
  return segments.reduce((end, segment) => Math.max(end, segment.endTick), 0)
}
