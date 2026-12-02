<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { api, ApiRequestError, type StyleInfo } from '../api/client'
import { useProjectStore } from '../stores/project'
import NumericScrubber from './NumericScrubber.vue'
import AppIcon from './AppIcon.vue'

const project = useProjectStore()
const styles = ref<StyleInfo[]>([])
const showYmas = ref(false)
const ymasLines = ref<string[]>([])
const ymasError = ref('')
let ymasTimer: ReturnType<typeof setTimeout> | undefined

// S2.6 — read-only generated .ymas with lightweight syntax classes,
// recompiled (debounced) whenever the document changes.
function toggleYmas() {
  showYmas.value = !showYmas.value
  if (showYmas.value) void refreshYmas()
}

async function refreshYmas() {
  try {
    const res = await api.compile(project.serialized)
    ymasLines.value = res.ymas.split('\n')
    ymasError.value = ''
  } catch (err) {
    ymasError.value = err instanceof ApiRequestError ? err.message : String(err)
  }
}

watch(
  () => project.document,
  () => {
    if (!showYmas.value) return
    if (ymasTimer) clearTimeout(ymasTimer)
    ymasTimer = setTimeout(() => void refreshYmas(), 500)
  },
  { deep: true },
)

function lineClass(line: string): string {
  const trimmed = line.trimStart()
  if (trimmed.startsWith(';')) return 'tok-comment'
  if (trimmed.startsWith('.')) return 'tok-directive'
  if (trimmed.endsWith(':')) return 'tok-label'
  return 'tok-code'
}

onMounted(async () => {
  try {
    styles.value = (await api.presets()).styles
  } catch {
    // offline: the style dropdown falls back to the current values
  }
})

function addInstrument() {
  const name = prompt('Instrument name:', `inst${project.document.instruments.length + 1}`)
  if (!name || project.document.instruments.some((i) => i.name === name)) return
  project.edit((doc) => doc.instruments.push({ name, style: 'bright_lead' }))
}

function removeInstrument(name: string) {
  const used = project.document.tracks.some((t) => t.channels.some((c) => c.instrument === name))
  if (used) {
    alert(`"${name}" is used by a channel; reassign it first.`)
    return
  }
  project.edit((doc) => {
    doc.instruments = doc.instruments.filter((i) => i.name !== name)
  })
}

function addStep(kind: 'run' | 'loop') {
  const track = project.document.tracks[0]?.name
  if (!track) return
  project.edit((doc) => {
    if (kind === 'loop') doc.play = doc.play.filter((s) => s.kind !== 'loop')
    doc.play.push({ kind, track })
  })
}

function removeStep(index: number) {
  project.edit((doc) => {
    doc.play.splice(index, 1)
  })
}

function moveStep(index: number, delta: number) {
  project.edit((doc) => {
    const target = index + delta
    if (target < 0 || target >= doc.play.length) return
    const [step] = doc.play.splice(index, 1)
    doc.play.splice(target, 0, step)
  })
}
</script>

<template>
  <div class="panel inspector">
    <div class="panel-title">Metadata</div>
    <div class="form">
      <label>title</label>
      <input
        :value="project.document.metadata.title"
        @change="project.edit((doc) => { doc.metadata.title = ($event.target as HTMLInputElement).value })"
      />
      <label>ticks/beat</label>
      <NumericScrubber
        label="TPB"
        :model-value="project.document.metadata.ticksPerBeat"
        :min="1"
        :max="255"
        @update:model-value="project.editTagged('metadata.ticksPerBeat', (doc) => { doc.metadata.ticksPerBeat = $event })"
      />
      <label>loop song</label>
      <input
        type="checkbox"
        :checked="project.document.metadata.loop"
        @change="project.edit((doc) => { doc.metadata.loop = ($event.target as HTMLInputElement).checked })"
      />
    </div>

    <div class="panel-title">Instruments</div>
    <div v-for="inst in project.document.instruments" :key="inst.name" class="instrument-row">
      <button class="inst-name mono inst-edit" title="Open FM editor" @click="project.openInstrumentEditor(inst.name)">
        <span>{{ inst.name }}</span><AppIcon name="settings" />
      </button>
      <select
        v-if="!inst.preset"
        :value="inst.style"
        @change="project.edit((doc) => { const i = doc.instruments.find((x) => x.name === inst.name); if (i) i.style = ($event.target as HTMLSelectElement).value })"
      >
        <option v-for="s in styles" :key="s.name" :value="s.name">{{ s.name }}</option>
        <option v-if="inst.style && !styles.some((s) => s.name === inst.style)" :value="inst.style">
          {{ inst.style }}
        </option>
      </select>
      <span v-else class="dim">custom FM</span>
      <button class="mini icon-button" title="Remove instrument" aria-label="Remove instrument" @click="removeInstrument(inst.name)"><AppIcon name="close" /></button>
    </div>
    <button class="add" @click="addInstrument">＋ instrument</button>

    <div class="panel-title">Play block</div>
    <div v-for="(step, i) in project.document.play" :key="i" class="play-row">
      <span class="kind" :class="step.kind">{{ step.kind }}</span>
      <select
        :value="step.track"
        @change="project.edit((doc) => { doc.play[i].track = ($event.target as HTMLSelectElement).value })"
      >
        <option v-for="t in project.document.tracks" :key="t.name" :value="t.name">{{ t.name }}</option>
      </select>
      <button class="mini icon-button" title="Move up" aria-label="Move play step up" @click="moveStep(i, -1)"><AppIcon name="up" /></button>
      <button class="mini icon-button" title="Move down" aria-label="Move play step down" @click="moveStep(i, 1)"><AppIcon name="down" /></button>
      <button class="mini icon-button" title="Remove play step" aria-label="Remove play step" @click="removeStep(i)"><AppIcon name="close" /></button>
    </div>
    <div class="play-actions">
      <button class="add" @click="addStep('run')">＋ run</button>
      <button class="add" @click="addStep('loop')">＋ loop</button>
    </div>
    <div class="hint dim">loop: restarts at that track when the song ends (one max).</div>

    <template v-if="project.compileErrors.length">
      <div class="panel-title">Compile errors</div>
      <div class="errors mono error">
        <div v-for="(err, i) in project.compileErrors" :key="i">
          {{ err.line ? `${err.line}:${err.col}: ` : '' }}{{ err.message }}
        </div>
      </div>
    </template>

    <div class="panel-title ymas-toggle" @click="toggleYmas">
      Generated .ymas [{{ showYmas ? '−' : '+' }}]
    </div>
    <div v-if="showYmas" class="ymas-view">
      <div v-if="ymasError" class="error ymas-error">{{ ymasError }}</div>
      <pre v-else class="mono output"><span
        v-for="(line, i) in ymasLines"
        :key="i"
        :class="lineClass(line)"
      >{{ line + '\n' }}</span></pre>
    </div>
  </div>
</template>

<style scoped>
.inspector { padding-bottom: 8px; overflow-y: auto; }
.form { display: grid; grid-template-columns: 80px minmax(0, 1fr); gap: 4px; padding: 8px; align-items: center; font-size: 12px; }
.form label { color: var(--text-dim); }
.instrument-row, .play-row { min-height: 28px; display: flex; align-items: center; gap: 4px; padding: 4px 8px; font-size: 12px; }
.inst-name { min-width: 0; flex: 1; }
.inst-edit { display: flex; align-items: center; justify-content: space-between; gap: 4px; text-align: left; background: var(--bg-control); }
.play-row select { min-width: 0; flex: 1; min-height: 20px; height: 20px; }
.kind { width: 36px; font-size: 10px; font-weight: 600; line-height: 12px; text-transform: uppercase; }
.kind.loop { color: var(--ok); }
.kind.run { color: var(--accent); }
.add { margin: 4px 8px; font-size: 12px; }
.play-actions { display: flex; }
.hint { padding: 4px 8px; font-size: 10px; line-height: 12px; }
.errors { padding: 8px; font-size: 12px; white-space: pre-wrap; }
.mini { width: 20px; min-height: 20px; height: 20px; padding: 0; }
.icon-button { display: inline-grid; place-items: center; }
.icon-button:active:not(:disabled) { padding: 0; }
.ymas-toggle { cursor: pointer; user-select: none; }
.ymas-toggle:hover { color: var(--accent); }
.ymas-view .output { max-height: 320px; margin: 4px 8px; overflow: auto; font-size: 12px; line-height: 14px; }
.ymas-error { padding: 8px; font-size: 12px; }
.tok-comment { color: var(--text-muted); }
.tok-directive { color: var(--accent); }
.tok-label { color: var(--ok); }
.tok-code { color: var(--text-dim); }
</style>
