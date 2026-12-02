<script setup lang="ts">
import { computed } from 'vue'
import { useProjectStore } from '../stores/project'
import { CHANNEL_NUMBERS } from '../model/types'
import AppIcon from './AppIcon.vue'

const project = useProjectStore()
const channels = computed(() => {
  const track = project.activeTrack
  return CHANNEL_NUMBERS.map((number) => ({
    number,
    channel: track.channels.find((c) => c.number === number),
  }))
})

function assignInstrument(number: number, name: string) {
  if (name === '__new__') {
    const instrument = prompt('New instrument name:', `inst${project.document.instruments.length + 1}`)
    if (!instrument) return
    if (project.document.instruments.some((i) => i.name === instrument)) return
    project.edit((doc) => {
      doc.instruments.push({ name: instrument, style: 'bright_lead' })
      assignChannel(doc, number, instrument)
    })
    return
  }
  if (!name) {
    // "none": remove the channel from the track.
    project.edit((doc) => {
      const track = doc.tracks.find((t) => t.name === project.trackName)!
      track.channels = track.channels.filter((c) => c.number !== number)
    })
    return
  }
  project.edit((doc) => assignChannel(doc, number, name))
}

function assignChannel(doc: ReturnType<typeof useProjectStore>['document'], number: number, instrument: string) {
  const track = doc.tracks.find((t) => t.name === project.trackName)!
  let channel = track.channels.find((c) => c.number === number)
  if (!channel) {
    channel = { number, instrument, notes: [] }
    track.channels.push(channel)
  }
  channel.instrument = instrument
}

function panLabel(number: number): string {
  const channel = project.activeTrack.channels.find((c) => c.number === number)
  const instrument = project.document.instruments.find((i) => i.name === channel?.instrument)
  const pan = instrument?.preset?.pan ?? 3
  return pan === 3 ? 'L+R' : pan === 2 ? 'L' : pan === 1 ? 'R' : '—'
}
</script>

<template>
  <div class="panel tracks">
    <div class="panel-title">Channels — {{ project.songView ? 'song overview' : project.trackName }}</div>
    <div
      v-for="{ number, channel } in channels"
      :key="number"
      class="channel"
      :class="{ selected: project.selectedChannel === number, muted: project.mute.includes(number), errored: project.errorChannels.includes(number) }"
      @click="project.selectedChannel = number"
    >
      <div class="row">
        <span class="ch-dot" :class="`ch${number}`" />
        <span class="ch-name">CH {{ number }}</span>
        <span v-if="project.errorChannels.includes(number)" class="error" title="Compile error on this channel"><AppIcon name="warning" label="Compile error" /></span>
        <span class="dim pan">{{ channel ? panLabel(number) : '' }}</span>
        <button
          class="mini mute"
          :class="{ on: project.mute.includes(number) }"
          title="Mute (preview only)"
          @click.stop="project.toggleMute(number)"
        >M</button>
        <button
          class="mini solo"
          :class="{ on: project.solo.includes(number) }"
          title="Solo (preview only)"
          @click.stop="project.toggleSolo(number)"
        >S</button>
      </div>
      <select
        class="instrument"
        :value="channel?.instrument ?? ''"
        :disabled="project.songView"
        :title="project.songView ? 'Choose a track above the roll to edit instruments' : ''"
        @change="assignInstrument(number, ($event.target as HTMLSelectElement).value)"
        @click.stop
      >
        <option value="">— none —</option>
        <option v-for="inst in project.document.instruments" :key="inst.name" :value="inst.name">
          {{ inst.name }}
        </option>
        <option value="__new__">＋ new instrument…</option>
      </select>
    </div>
    <div class="hint dim">
      <template v-if="project.songView">
        The overview shows every track in play order. Choose a track above the
        roll to edit its notes and instruments.
      </template>
      <template v-else>
        Click a channel to edit it in the roll. Pan comes from the instrument
        preset (editable in S2). Mute/solo affect preview only.
      </template>
    </div>
  </div>
</template>

<style scoped>
.tracks { padding-bottom: 8px; overflow-y: auto; }
.channel { margin: 4px 4px 0; padding: 4px; background: var(--bg-void); border: 1px solid var(--border); cursor: pointer; }
.channel:hover { border-color: var(--text-dim); }
.channel.selected { background: #1D6FA340; border-color: var(--accent); }
.channel.muted .ch-name, .channel.muted .instrument { color: var(--text-muted); }
.channel.errored { border-color: var(--error); }
.row { min-height: 20px; display: flex; align-items: center; gap: 4px; }
.ch-dot { width: 8px; height: 8px; flex: 0 0 8px; }
.ch1 { background: #2D9CDB; } .ch2 { background: #27AE60; } .ch3 { background: #F2994A; }
.ch4 { background: #EB5757; } .ch5 { background: #94949B; } .ch6 { background: #1D6FA3; }
.ch-name { font-size: 12px; font-weight: 600; line-height: 16px; }
.pan { margin-left: auto; font-size: 10px; line-height: 12px; }
.mini { width: 20px; min-height: 20px; height: 20px; padding: 0; font-size: 10px; line-height: 12px; }
.mute.on { color: var(--ink-inverse); background: var(--error); border-color: var(--error); }
.solo.on { color: var(--ink-inverse); background: var(--ok); border-color: var(--ok); }
.instrument { width: 100%; min-height: 20px; height: 20px; margin-top: 4px; font-size: 12px; }
.hint { padding: 8px 8px 4px; font-size: 10px; line-height: 12px; }
</style>
