// Project templates for the "New" menu (S4.4). Small, musical starting
// points that compile cleanly through the normal pipeline.

import type { Project } from './types'
import { emptyProject } from './types'

export function demoProject(): Project {
  return {
    metadata: { title: 'Demo (3 channels)', bpm: 140, ticksPerBeat: 4, loop: true },
    instruments: [
      { name: 'bass', style: 'heavy_bass' },
      { name: 'lead', style: 'bright_lead' },
      { name: 'kick', style: 'kick' },
    ],
    tracks: [
      {
        name: 'main',
        lengthTicks: 16,
        channels: [
          {
            number: 1,
            instrument: 'bass',
            notes: [
              { pitch: 36, start: 0, duration: 4 }, // C2
              { pitch: 31, start: 4, duration: 4 }, // G1
              { pitch: 34, start: 8, duration: 4 }, // A#1
              { pitch: 36, start: 12, duration: 4 }, // C2
            ],
          },
          {
            number: 2,
            instrument: 'lead',
            notes: [
              { pitch: 60, start: 0, duration: 1 }, // C4? no: 60 = C5
              { pitch: 64, start: 2, duration: 1 },
              { pitch: 67, start: 4, duration: 4 },
              { pitch: 65, start: 8, duration: 1 },
              { pitch: 69, start: 10, duration: 1 },
              { pitch: 72, start: 12, duration: 4 },
            ],
          },
          {
            number: 6,
            instrument: 'kick',
            notes: [
              { pitch: 36, start: 0, duration: 1 },
              { pitch: 36, start: 4, duration: 1 },
              { pitch: 36, start: 8, duration: 1 },
              { pitch: 36, start: 12, duration: 1 },
            ],
          },
        ],
      },
    ],
    play: [{ kind: 'run', track: 'main' }],
  }
}

export function sixChannelProject(): Project {
  const doc = emptyProject()
  doc.metadata.title = 'Six channels'
  doc.metadata.loop = true
  doc.instruments = [
    { name: 'lead', style: 'bright_lead' },
    { name: 'pad', style: 'pad' },
    { name: 'arp', style: 'pluck' },
    { name: 'bass', style: 'heavy_bass' },
    { name: 'kick', style: 'kick' },
    { name: 'hat', style: 'hihat' },
  ]
  const track = doc.tracks[0]
  track.lengthTicks = 32
  track.channels = [
    { number: 1, instrument: 'lead', notes: [] },
    { number: 2, instrument: 'pad', notes: [] },
    { number: 3, instrument: 'arp', notes: [] },
    { number: 4, instrument: 'bass', notes: [] },
    { number: 5, instrument: 'kick', notes: [] },
    { number: 6, instrument: 'hat', notes: [] },
  ]
  return doc
}
