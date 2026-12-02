// Project model mirrors .ymgl 1:1 (docs/FORMAT.md section 2).
// Notes are edited as events and serialized into timeline strings.

import type { FmPreset } from '../api/client'

export interface Metadata {
  title: string
  bpm: number
  ticksPerBeat: number
  loop: boolean
}

export interface Instrument {
  name: string
  /** Built-in catalogue style; mutually exclusive with preset. */
  style?: string
  /** Explicit FM patch (S2 editor); style wins when both are absent. */
  preset?: FmPreset
}

export interface NoteEvent {
  /** Semitone index from C0 (0..111), see model/pitch. */
  pitch: number
  /** Start position in ticks. */
  start: number
  /** Length in ticks (note + holds); >= 1. */
  duration: number
}

export interface Channel {
  /** YM2612 channel number, 1..6. */
  number: number
  instrument: string
  notes: NoteEvent[]
}

export interface Track {
  name: string
  channels: Channel[]
  /** Timeline length shared by every channel of the track (E_TIMELINE_LENGTH). */
  lengthTicks: number
}

export interface PlayStep {
  kind: 'run' | 'loop'
  track: string
}

export interface Project {
  metadata: Metadata
  instruments: Instrument[]
  tracks: Track[]
  play: PlayStep[]
}

export const CHANNEL_NUMBERS = [1, 2, 3, 4, 5, 6] as const

export function emptyProject(): Project {
  return {
    metadata: { title: 'Untitled', bpm: 120, ticksPerBeat: 4, loop: false },
    instruments: [{ name: 'lead', style: 'bright_lead' }],
    tracks: [
      {
        name: 'main',
        lengthTicks: 16,
        channels: [{ number: 1, instrument: 'lead', notes: [] }],
      },
    ],
    play: [{ kind: 'run', track: 'main' }],
  }
}

export function findTrack(project: Project, name: string): Track | undefined {
  return project.tracks.find((t) => t.name === name)
}

/** Playback is available only when at least one track contains a real note. */
export function hasProjectNotes(project: Project): boolean {
  return project.tracks.some((track) => track.channels.some((channel) => channel.notes.length > 0))
}

export function channelOf(track: Track, number: number): Channel | undefined {
  return track.channels.find((c) => c.number === number)
}

/** Highest tick used by any note in the track (0 when empty). */
export function usedTicks(track: Track): number {
  let end = 0
  for (const ch of track.channels) {
    for (const n of ch.notes) end = Math.max(end, n.start + n.duration)
  }
  return end
}
