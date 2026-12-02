<script setup lang="ts">
import { nextTick, ref } from 'vue'

const props = withDefaults(defineProps<{
  label: string
  modelValue: number | undefined
  min: number
  max: number
  step?: number
  unit?: string
  disabled?: boolean
  hint?: string
}>(), {
  step: 1,
  unit: '',
  disabled: false,
  hint: '',
})

const emit = defineEmits<{ (e: 'update:modelValue', value: number): void }>()
const editing = ref(false)
const dragging = ref(false)
const draft = ref('')
const input = ref<HTMLInputElement | null>(null)
let drag: { id: number; startY: number; startValue: number } | null = null

function clampValue(raw: number): number {
  if (!Number.isFinite(raw)) return props.modelValue ?? props.min
  const stepped = props.min + Math.round((raw - props.min) / props.step) * props.step
  const value = Math.max(props.min, Math.min(props.max, stepped))
  return Number(value.toFixed(6))
}

function update(raw: number) {
  if (!props.disabled) emit('update:modelValue', clampValue(raw))
}

function onPointerDown(event: PointerEvent) {
  if (props.disabled || editing.value || event.button !== 0) return
  ;(event.currentTarget as HTMLElement).setPointerCapture(event.pointerId)
  dragging.value = true
  drag = { id: event.pointerId, startY: event.clientY, startValue: props.modelValue ?? props.min }
}

function onPointerMove(event: PointerEvent) {
  if (!drag || drag.id !== event.pointerId) return
  const fine = event.shiftKey || event.ctrlKey || event.altKey || event.metaKey
  const pixelsPerStep = fine ? 8 : 2
  update(drag.startValue + ((drag.startY - event.clientY) / pixelsPerStep) * props.step)
}

function onPointerUp(event: PointerEvent) {
  if (drag?.id !== event.pointerId) return
  drag = null
  dragging.value = false
  const target = event.currentTarget as HTMLElement
  if (target.hasPointerCapture(event.pointerId)) target.releasePointerCapture(event.pointerId)
}

async function beginEdit() {
  if (props.disabled) return
  drag = null
  dragging.value = false
  draft.value = String(props.modelValue ?? props.min)
  editing.value = true
  await nextTick()
  input.value?.focus()
  input.value?.select()
}

function commitEdit() {
  if (!editing.value) return
  update(Number(draft.value))
  editing.value = false
}

function onKeydown(event: KeyboardEvent) {
  if (props.disabled || editing.value) return
  let next: number | null = null
  if (event.key === 'ArrowUp' || event.key === 'ArrowRight') next = (props.modelValue ?? props.min) + props.step
  else if (event.key === 'ArrowDown' || event.key === 'ArrowLeft') next = (props.modelValue ?? props.min) - props.step
  else if (event.key === 'PageUp') next = (props.modelValue ?? props.min) + props.step * 10
  else if (event.key === 'PageDown') next = (props.modelValue ?? props.min) - props.step * 10
  else if (event.key === 'Home') next = props.min
  else if (event.key === 'End') next = props.max
  else if (event.key === 'Enter') {
    event.preventDefault()
    void beginEdit()
    return
  }
  if (next !== null) {
    event.preventDefault()
    update(next)
  }
}
</script>

<template>
  <div
    v-if="!editing"
    class="scrubber"
    :class="{ disabled, dragging }"
    role="slider"
    :tabindex="disabled ? -1 : 0"
    :aria-label="label"
    :aria-valuemin="min"
    :aria-valuemax="max"
    :aria-valuenow="modelValue ?? min"
    :title="`${hint ? hint + ' — ' : ''}drag: 1 step/2px · modifier: fine · double-click: type`"
    @pointerdown="onPointerDown"
    @pointermove="onPointerMove"
    @pointerup="onPointerUp"
    @pointercancel="onPointerUp"
    @dblclick="beginEdit"
    @keydown="onKeydown"
  >
    <span class="scrub-label">{{ label }}</span>
    <span class="scrub-value mono">{{ modelValue ?? '—' }}<span v-if="unit" class="unit">{{ unit }}</span></span>
  </div>
  <div v-else class="scrubber editing">
    <span class="scrub-label">{{ label }}</span>
    <input
      ref="input"
      v-model="draft"
      class="scrub-input mono"
      type="number"
      inputmode="decimal"
      :min="min"
      :max="max"
      :step="step"
      :aria-label="`${label} value`"
      @keydown.enter.prevent="commitEdit"
      @keydown.esc.prevent="editing = false"
      @blur="commitEdit"
    />
  </div>
</template>

<style scoped>
.scrubber {
  height: 20px;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 4px;
  color: var(--text);
  background: var(--bg-void);
  border: 1px solid var(--border);
  cursor: ns-resize;
  user-select: none;
  touch-action: none;
}
.scrubber:hover:not(.disabled), .scrubber.dragging { border-color: var(--accent); }
.scrubber.disabled { color: var(--text-muted); border-color: var(--border-subtle); cursor: default; }
.scrubber.editing { cursor: text; border-color: var(--accent); }
.scrub-label {
  min-width: 32px;
  overflow: hidden;
  color: var(--text-dim);
  font-size: 10px;
  font-weight: 600;
  line-height: 12px;
  letter-spacing: 0.04em;
  text-overflow: ellipsis;
  text-transform: uppercase;
  white-space: nowrap;
}
.scrub-value { margin-left: auto; font-size: 12px; line-height: 16px; white-space: nowrap; }
.unit { margin-left: 4px; color: var(--text-muted); font-size: 10px; }
.scrub-input { width: 72px; min-width: 0; height: 16px; min-height: 16px; margin-left: auto; padding: 0; border: 0; }
</style>
