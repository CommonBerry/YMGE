<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api, ApiRequestError, type FmOperator, type FmPreset, type StyleInfo } from '../../api/client'
import { useProjectStore } from '../../stores/project'
import { ALGO_NAMES, hasAudibleCarrier } from '../../model/fm'
import { auditionPreset, stopAudition } from '../../model/audition'
import AlgorithmDiagram from './AlgorithmDiagram.vue'
import OperatorPanel from './OperatorPanel.vue'
import NumericScrubber from '../NumericScrubber.vue'
import AppIcon from '../AppIcon.vue'

const project = useProjectStore()
const styles = ref<StyleInfo[]>([])
const auditioning = ref(false)
const error = ref('')

const OP_COLORS = ['#2D9CDB', '#27AE60', '#F2994A', '#EB5757']

const instrument = computed(() =>
  project.document.instruments.find((i) => i.name === project.editingInstrument),
)

/** The preset being edited (custom) or previewed (expanded from a style). */
const preset = computed<FmPreset | null>(() => {
  const inst = instrument.value
  if (!inst) return null
  if (inst.preset) return inst.preset
  const style = styles.value.find((s) => s.name === inst.style)
  return style?.preset ?? null
})

const isCustom = computed(() => !!instrument.value?.preset)
const silent = computed(() => (preset.value ? !hasAudibleCarrier(preset.value) : false))

onMounted(async () => {
  try {
    styles.value = (await api.presets()).styles
  } catch {
    // offline: styles stay empty; custom presets still work
  }
})

/** S2.5 — start from style: expand the built-in style into an editable
 * explicit preset stored in the project .ymgl. */
function convertToCustom() {
  const inst = instrument.value
  const style = styles.value.find((s) => s.name === inst?.style)
  if (!inst || !style) return
  project.edit((doc) => {
    const target = doc.instruments.find((i) => i.name === inst.name)
    if (!target) return
    target.preset = JSON.parse(JSON.stringify(style.preset))
    delete target.style
  })
}

function updateGlobal(field: 'algo' | 'fb' | 'pan' | 'ams' | 'pms', value: number) {
  project.editTagged(`${instrument.value?.name}.${field}`, (doc) => {
    const target = doc.instruments.find((i) => i.name === instrument.value?.name)
    if (target?.preset) target.preset[field] = value
  })
}

function updateOperator(index: number, field: keyof FmOperator, value: number) {
  project.editTagged(`${instrument.value?.name}.op${index + 1}.${field}`, (doc) => {
    const target = doc.instruments.find((i) => i.name === instrument.value?.name)
    if (target?.preset) target.preset.ops[index][field] = value
  })
}

async function test() {
  if (!preset.value) return
  error.value = ''
  auditioning.value = true
  try {
    await auditionPreset(preset.value)
  } catch (err) {
    error.value = err instanceof ApiRequestError ? err.message : String(err)
  } finally {
    auditioning.value = false
  }
}

function close() {
  stopAudition()
  project.closeInstrumentEditor()
}
</script>

<template>
  <div v-if="instrument" class="overlay" @click.self="close">
    <div class="editor panel">
      <div class="editor-header">
        <span class="title mono">{{ instrument.name }}</span>
        <span class="badge" :class="isCustom ? 'custom' : 'style'">
          {{ isCustom ? 'custom FM' : `style: ${instrument.style}` }}
        </span>
        <span v-if="silent" class="silent error">all carriers silent (TL 127)</span>
        <span class="spacer" />
        <button class="primary" :disabled="!preset || auditioning || silent" @click="test">
          <AppIcon v-if="!auditioning" name="play" />{{ auditioning ? '…' : 'Test (A4)' }}
        </button>
        <button @click="close">Close</button>
      </div>

      <div v-if="error" class="error errline">{{ error }}</div>

      <div v-if="!isCustom" class="convert-note">
        This instrument uses the built-in <strong>{{ instrument.style }}</strong> style.
        <button class="primary" @click="convertToCustom">Start from style (make editable)</button>
        <span class="dim">— expands the style into an explicit preset in the .ymgl.</span>
      </div>

      <div class="editor-body" :class="{ readonly: !isCustom }">
        <div class="globals">
          <div class="section-title">Algorithm</div>
          <div class="algo-grid">
            <button
              v-for="algo in 8"
              :key="algo - 1"
              class="algo-btn"
              :class="{ selected: preset?.algo === algo - 1 }"
              :disabled="!isCustom"
              :title="ALGO_NAMES[algo - 1]"
              @click="updateGlobal('algo', algo - 1)"
            >
              <AlgorithmDiagram :algo="algo - 1" />
              <span class="algo-num">{{ algo - 1 }}</span>
            </button>
          </div>
          <div class="algo-name dim">{{ ALGO_NAMES[preset?.algo ?? 0] }}</div>

          <div class="global-fields">
            <NumericScrubber label="FB" :model-value="preset?.fb" :min="0" :max="7" :disabled="!isCustom" @update:model-value="updateGlobal('fb', $event)" />
            <label class="pan-field">Pan
              <select :value="preset?.pan" :disabled="!isCustom" @change="updateGlobal('pan', Number(($event.target as HTMLSelectElement).value))">
                <option :value="1">R</option>
                <option :value="2">L</option>
                <option :value="3">L+R</option>
                <option :value="0">off</option>
              </select>
            </label>
            <NumericScrubber label="AMS" :model-value="preset?.ams" :min="0" :max="3" :disabled="!isCustom" @update:model-value="updateGlobal('ams', $event)" />
            <NumericScrubber label="PMS" :model-value="preset?.pms" :min="0" :max="7" :disabled="!isCustom" @update:model-value="updateGlobal('pms', $event)" />
          </div>
        </div>

        <div class="operators">
          <OperatorPanel
            v-for="(op, i) in preset?.ops ?? []"
            :key="i"
            :op="op"
            :index="i"
            :algo="preset?.algo ?? 0"
            :color="OP_COLORS[i]"
            @update="(field: keyof FmOperator, value: number) => isCustom && updateOperator(i, field, value)"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.overlay { position: fixed; inset: 0; z-index: 40; display: flex; align-items: center; justify-content: center; background: #0C0C0DCC; }
.editor { width: min(1120px, calc(100vw - 32px)); max-height: calc(100vh - 32px); padding-bottom: 8px; overflow-y: auto; background: var(--bg-raised); border-color: var(--border-modal); }
.editor-header { min-height: 32px; display: flex; align-items: center; gap: 8px; padding: 4px 8px; border-bottom: 1px solid var(--border); }
.editor-header button { display: inline-flex; align-items: center; gap: 4px; }
.title { font-size: 12px; font-weight: 700; line-height: 16px; }
.badge { padding: 0 4px; border: 1px solid currentColor; font-size: 10px; font-weight: 600; line-height: 12px; text-transform: uppercase; }
.badge.custom { color: var(--accent); background: #2D9CDB40; }
.badge.style { color: var(--text-dim); background: var(--bg-control); }
.silent { font-size: 10px; line-height: 12px; }
.spacer { flex: 1; }
.errline { padding: 4px 8px; font-size: 12px; white-space: pre-wrap; }
.convert-note { display: flex; align-items: center; gap: 8px; padding: 8px 12px; flex-wrap: wrap; font-size: 12px; }
.editor-body { display: grid; grid-template-columns: 240px minmax(0, 1fr); gap: 8px; padding: 8px; }
.globals { min-width: 0; }
.section-title { margin-bottom: 4px; color: var(--text-dim); font-size: 11px; font-weight: 700; line-height: 16px; letter-spacing: 0.05em; text-transform: uppercase; }
.algo-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 4px; }
.algo-btn { position: relative; min-width: 0; padding: 4px; background: var(--bg-void); }
.algo-btn.selected { background: #2D9CDB40; border-color: var(--accent); }
.algo-num { position: absolute; right: 4px; bottom: 4px; color: var(--text-dim); font-family: 'Cascadia Mono', 'SFMono-Regular', Consolas, monospace; font-size: 10px; }
.algo-name { margin-top: 4px; font-size: 10px; line-height: 12px; }
.global-fields { margin-top: 8px; display: flex; flex-direction: column; gap: 4px; }
.pan-field { display: flex; align-items: center; gap: 8px; font-size: 12px; }
.pan-field select { flex: 1; min-height: 20px; height: 20px; }
.operators { min-width: 0; display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 4px; }
@media (max-width: 1199px) {
  .editor-body { grid-template-columns: 200px minmax(0, 1fr); }
  .operators { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
</style>
