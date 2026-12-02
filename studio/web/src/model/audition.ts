// Preset audition: builds a minimal one-note project around the edited
// preset and renders it through the existing stateless /api/render endpoint
// (no dedicated server endpoint needed). The chip output is identical to a
// song using the same preset.

import { api } from '../api/client'
import type { FmPreset } from '../api/client'
import type { Project } from './types'
import { serializeYmgl } from './ymgl'
import { clampPreset } from './fm'

let audio: HTMLAudioElement | null = null
let audioUrl = ''

export function auditionProject(preset: FmPreset, pitch = 57): Project {
  return {
    metadata: { title: 'Audition', bpm: 120, ticksPerBeat: 4, loop: false },
    instruments: [{ name: 'audition', preset: clampPreset(preset) }],
    tracks: [
      {
        name: 'main',
        lengthTicks: 16,
        channels: [
          { number: 1, instrument: 'audition', notes: [{ pitch, start: 0, duration: 12 }] },
        ],
      },
    ],
    play: [{ kind: 'run', track: 'main' }],
  }
}

/** Renders and plays a short A4 (by default) audition of the preset. */
export async function auditionPreset(preset: FmPreset, pitch = 57): Promise<void> {
  const ymgl = serializeYmgl(auditionProject(preset, pitch))
  const blob = await api.render({ ymgl })
  stopAudition()
  audioUrl = URL.createObjectURL(blob)
  audio = new Audio(audioUrl)
  audio.onended = stopAudition
  await audio.play()
}

export function stopAudition() {
  audio?.pause()
  audio = null
  if (audioUrl) URL.revokeObjectURL(audioUrl)
  audioUrl = ''
}
