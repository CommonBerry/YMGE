<script setup lang="ts">
import { inject, onMounted, onBeforeUnmount, ref, watch } from 'vue'
import { WasmPreview } from '../audio/wasmEngine'
import type { InjectionKey } from 'vue'

const EngineKey: InjectionKey<WasmPreview> = Symbol('wasm-preview-engine')

// Scope window state
const isOpen = ref(false)
const mode = ref<'focus' | 'all'>('focus')
const focusSource = ref<'master' | 'ch1' | 'ch2' | 'ch3' | 'ch4' | 'ch5' | 'ch6'>('master')

// Scope rendering
const canvas = ref<HTMLCanvasElement | null>(null)
let ctx: CanvasRenderingContext2D | null = null
let dpr = 1
let scopeRaf: ReturnType<typeof setTimeout> | null = null
const SCOPE_UPDATE_MS = 33 // ~30fps

// Engine reference (injected via provide/inject from TransportBar)
const engine = inject(EngineKey)
let scopeEnabled = false

function close() {
  isOpen.value = false
  if (engine) {
    engine.setScopeEnabled(false)
    scopeEnabled = false
  }
}

// Draw the scope waveform
async function drawScope() {
  if (!isOpen.value || !canvas.value || !ctx || !engine || !scopeEnabled) return

  const el = canvas.value
  const w = el.clientWidth
  const h = el.clientHeight
  el.width = Math.max(1, Math.round(w * dpr))
  el.height = Math.max(1, Math.round(h * dpr))
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0)

  // Clear
  ctx.fillStyle = '#0C0C0D'
  ctx.fillRect(0, 0, w, h)

  // Grid
  drawGrid(w, h)

  // Fetch scope data
  const data = await engine.getScopeData(1024)
  if (data.frames === 0) return

  // Draw waveform
  drawWaveform(w, h, data)

  scopeRaf = setTimeout(drawScope, SCOPE_UPDATE_MS)
}

function drawGrid(w: number, h: number) {
  if (!ctx) return
  ctx.strokeStyle = '#212124'
  ctx.lineWidth = 1

  // Vertical divisions (10 divisions)
  for (let i = 1; i < 10; i++) {
    const x = (w / 10) * i
    ctx.beginPath()
    ctx.moveTo(x, 0)
    ctx.lineTo(x, h)
    ctx.stroke()
  }

  // Horizontal divisions (8 divisions)
  for (let i = 1; i < 8; i++) {
    const y = (h / 8) * i
    ctx.beginPath()
    ctx.moveTo(0, y)
    ctx.lineTo(w, y)
    ctx.stroke()
  }

  // Center lines
  ctx.strokeStyle = '#3A3A3E'
  ctx.beginPath()
  ctx.moveTo(w / 2, 0)
  ctx.lineTo(w / 2, h)
  ctx.stroke()
  ctx.beginPath()
  ctx.moveTo(0, h / 2)
  ctx.lineTo(w, h / 2)
  ctx.stroke()
}

function drawWaveform(w: number, h: number, data: { left: Float32Array; right: Float32Array }) {
  if (!ctx) return

  const samples = data.left.length
  if (samples === 0) return

  // For focus mode, draw selected source; for all mode, draw all stacked
  if (mode.value === 'focus') {
    const source = focusSource.value
    const channelData = source === 'master' ? data.left : data.left // placeholder for per-channel
    drawChannel(w, h, channelData, getSourceColor(source), source)
  } else {
    // All mode: draw master + 6 channels stacked
    const chHeight = h / 7
    drawChannel(w, chHeight, data.left, '#2D9CDB', 'Master', 0)
    // Placeholder for CH1-CH6 (would need C++ per-channel render)
    for (let ch = 1; ch <= 6; ch++) {
      drawChannel(w, chHeight, data.left, CH_COLORS[ch], `CH${ch}`, ch * chHeight)
    }
  }
}

const CH_COLORS = ['#2D9CDB', '#27AE60', '#F2994A', '#EB5757', '#94949B', '#1D6FA3']

function getSourceColor(source: string): string {
  if (source === 'master') return '#2D9CDB'
  const ch = parseInt(source.replace('ch', ''), 10)
  return CH_COLORS[ch - 1] || '#2D9CDB'
}

function drawChannel(w: number, h: number, samples: Float32Array, color: string, label: string, yOffset = 0) {
  if (!ctx || samples.length === 0) return

  const centerY = yOffset + h / 2
  const scale = h / 2 * 0.9 // 90% of half-height

  ctx.strokeStyle = color
  ctx.lineWidth = 1.5
  ctx.beginPath()

  const step = w / samples.length
  for (let i = 0; i < samples.length; i++) {
    const x = i * step
    const y = centerY - samples[i] * scale
    if (i === 0) ctx.moveTo(x, y)
    else ctx.lineTo(x, y)
  }
  ctx.stroke()

  // Label
  ctx.fillStyle = color
  ctx.font = '10px "JetBrains Mono Variable", monospace'
  ctx.fillText(label, 4, yOffset + 12)
}

onMounted(() => {
  const el = canvas.value
  if (!el) return
  dpr = window.devicePixelRatio || 1
  ctx = el.getContext('2d')
  if (isOpen.value) drawScope()
})

onBeforeUnmount(() => {
  if (scopeRaf) clearTimeout(scopeRaf)
  if (engine) engine.setScopeEnabled(false)
})

watch(() => isOpen.value, (open) => {
  if (open) drawScope()
})
</script>

<template>
  <div v-if="isOpen" class="overlay" @click.self="close">
    <div class="editor panel">
      <div class="editor-header">
        <span class="title mono">Oscilloscope</span>
        <span class="spacer" />
        <div class="mode-toggle" role="group" aria-label="Scope mode">
          <button
            class="tool"
            :class="{ on: mode === 'focus' }"
            @click="mode = 'focus'"
            title="Focus mode: single source enlarged"
          >Focus</button>
          <button
            class="tool"
            :class="{ on: mode === 'all' }"
            @click="mode = 'all'"
            title="All mode: master + 6 channels stacked"
          >All</button>
        </div>
        <div v-if="mode === 'focus'" class="source-select" title="Signal source">
          <label class="dim">Source</label>
          <select v-model="focusSource" class="mono">
            <option value="master">Master (L+R)</option>
            <option value="ch1">CH1</option>
            <option value="ch2">CH2</option>
            <option value="ch3">CH3</option>
            <option value="ch4">CH4</option>
            <option value="ch5">CH5</option>
            <option value="ch6">CH6</option>
          </select>
        </div>
        <button @click="close">Close</button>
      </div>

      <div class="editor-body">
        <canvas ref="canvas" class="scope-canvas" />
        <div class="scope-info dim mono">
          <span>{{ mode === 'focus' ? 'Focus: ' + focusSource : 'All channels (Master + CH1–CH6)' }}</span>
          <span class="sep" />
          <span>~30 fps</span>
          <span class="sep" />
          <span>Master only in WAV fallback</span>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.overlay { position: fixed; inset: 0; z-index: 40; display: flex; align-items: center; justify-content: center; background: #0C0C0DCC; }
.editor { width: min(1120px, calc(100vw - 32px)); max-height: calc(100vh - 32px); padding-bottom: 8px; overflow: hidden; background: var(--bg-raised); border-color: var(--border-modal); }
.editor-header { min-height: 32px; display: flex; align-items: center; gap: 8px; padding: 4px 8px; border-bottom: 1px solid var(--border); }
.title { font-size: 12px; font-weight: 700; line-height: 16px; }
.spacer { flex: 1; }
.mode-toggle { display: flex; gap: 2px; }
.mode-toggle .tool { min-width: 0; padding: 0 8px; }
.mode-toggle .tool.on { color: var(--ink-inverse); background: var(--accent); border-color: var(--accent); }
.source-select { display: flex; align-items: center; gap: 4px; }
.source-select select { min-height: 24px; height: 24px; }
.editor-body { display: flex; flex-direction: column; padding: 8px; gap: 4px; }
.scope-canvas { flex: 1; min-height: 200px; width: 100%; background: #0C0C0D; border: 1px solid var(--border); }
.scope-info { display: flex; align-items: center; gap: 4px; font-size: 10px; line-height: 12px; }
.sep { width: 4px; }
</style>