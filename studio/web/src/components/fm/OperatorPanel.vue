<script setup lang="ts">
import { computed } from 'vue'
import type { FmOperator } from '../../api/client'
import { FM_RANGES, isCarrier } from '../../model/fm'
import EnvelopeCanvas from './EnvelopeCanvas.vue'
import NumericScrubber from '../NumericScrubber.vue'

const props = defineProps<{
  op: FmOperator
  index: number // 0..3 (OP1..OP4)
  algo: number
  color: string
}>()

const emit = defineEmits<{
  (e: 'update', field: keyof FmOperator, value: number): void
}>()

const carrier = computed(() => isCarrier(props.algo, props.index))

const FIELDS: Array<{ key: keyof FmOperator; label: string; hint: string }> = [
  { key: 'dt', label: 'DT', hint: 'detune (0..7, 4 = -1?)' },
  { key: 'mul', label: 'MUL', hint: 'frequency multiplier (0..15)' },
  { key: 'tl', label: 'TL', hint: 'total level / attenuation (0 = loudest)' },
  { key: 'ar', label: 'AR', hint: 'attack rate (31 = fastest)' },
  { key: 'd1r', label: 'D1R', hint: 'first decay rate' },
  { key: 'd2r', label: 'D2R', hint: 'second decay rate' },
  { key: 'sl', label: 'SL', hint: 'sustain level (0 = max)' },
  { key: 'rr', label: 'RR', hint: 'release rate' },
  { key: 'ssg', label: 'SSG', hint: 'SSG-EG mode (0 = off)' },
]

function onUpdate(field: keyof FmOperator, value: number) {
  emit('update', field, Math.max(0, Math.min(FM_RANGES[field], value)))
}
</script>

<template>
  <div class="operator" :style="{ borderTopColor: color }">
    <div class="op-header">
      <span class="op-name" :style="{ color }">OP{{ index + 1 }}</span>
      <span class="role" :class="carrier ? 'carrier' : 'modulator'">
        {{ carrier ? 'carrier' : 'modulator' }}
      </span>
    </div>
    <EnvelopeCanvas :op="op" :color="color" />
    <NumericScrubber
      v-for="field in FIELDS"
      :key="field.key"
      class="field"
      :label="field.label"
      :hint="field.hint"
      :model-value="op[field.key]"
      :min="0"
      :max="FM_RANGES[field.key]"
      @update:model-value="onUpdate(field.key, $event)"
    />
  </div>
</template>

<style scoped>
.operator { padding: 4px; background: var(--bg-panel); border: 1px solid var(--border); border-top-color: inherit; }
.op-header { min-height: 20px; display: flex; align-items: center; gap: 4px; margin-bottom: 4px; }
.op-name { font-size: 12px; font-weight: 700; line-height: 16px; }
.role { margin-left: auto; padding: 0 4px; border: 1px solid currentColor; font-size: 10px; font-weight: 600; line-height: 12px; text-transform: uppercase; }
.role.carrier { color: var(--accent); background: #2D9CDB40; }
.role.modulator { color: var(--warning); background: var(--bg-void); }
.field { width: 100%; margin-top: 4px; }
</style>
