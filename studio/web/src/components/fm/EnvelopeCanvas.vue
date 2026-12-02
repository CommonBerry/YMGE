<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import type { FmOperator } from '../../api/client'

// Stylized YM2612 envelope: AR -> D1R (to SL) -> D2R (towards 0) -> RR after
// a fixed key-off point. Rates are inverse times (31 = fastest, 0 = frozen).
const props = defineProps<{ op: FmOperator; color?: string }>()
const canvas = ref<HTMLCanvasElement | null>(null)

function rateWidth(rate: number, scale: number): number {
  if (rate === 0) return scale * 4 // very slow, drawn clamped
  return Math.min(scale * 4, Math.pow(2, (31 - rate) / 2.2) * (scale / 32))
}

function draw() {
  const el = canvas.value
  const ctx = el?.getContext('2d')
  if (!el || !ctx) return
  const dpr = window.devicePixelRatio || 1
  const w = el.clientWidth
  const h = el.clientHeight
  el.width = w * dpr
  el.height = h * dpr
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
  ctx.fillStyle = '#0C0C0D'
  ctx.fillRect(0, 0, w, h)
  ctx.strokeStyle = '#262629'
  ctx.lineWidth = 1
  ctx.setLineDash([1, 3])
  for (let x = 0; x <= w; x += 16) {
    ctx.beginPath(); ctx.moveTo(x, 0); ctx.lineTo(x, h); ctx.stroke()
  }
  for (let y = 0; y <= h; y += 16) {
    ctx.beginPath(); ctx.moveTo(0, y); ctx.lineTo(w, y); ctx.stroke()
  }
  ctx.setLineDash([])

  const top = 4
  const bottom = h - 4
  const keyOffX = Math.round(w * 0.72)
  const peak = 1 - props.op.tl / 127 // TL attenuates the maximum level
  const peakY = bottom - (bottom - top) * peak
  const slY = peakY + (bottom - peakY) * (props.op.sl / 15)

  const aW = props.op.ar === 0 ? w * 0.5 : rateWidth(props.op.ar, 24)
  const d1W = rateWidth(props.op.d1r, 30)
  const d2W = rateWidth(props.op.d2r, 40)
  const rrW = rateWidth(props.op.rr, 24)

  const p: Array<[number, number]> = [[0, bottom]]
  p.push([Math.min(aW, keyOffX - 4), peakY]) // attack
  const d1End = Math.min(p[p.length - 1][0] + d1W, keyOffX - 2)
  p.push([d1End, slY]) // first decay to sustain level
  // second decay keeps falling towards zero (or holds when d2r = 0)
  const d2Y = props.op.d2r === 0 ? slY : Math.min(bottom, slY + (bottom - slY) * Math.min(1, (keyOffX - d1End) / Math.max(1, d2W)))
  p.push([keyOffX, d2Y])
  p.push([Math.min(w, keyOffX + rrW), bottom]) // release
  if (p[p.length - 1][0] < w) p.push([w, bottom])

  // Crisp 1px telemetry trace over the dotted structural grid.
  ctx.beginPath()
  for (const [i, [x, y]] of p.entries()) {
    const px = Math.round(x)
    const py = Math.round(y)
    if (i === 0) ctx.moveTo(px, py)
    else ctx.lineTo(px, py)
  }
  ctx.strokeStyle = props.color ?? '#2D9CDB'
  ctx.lineWidth = 1
  ctx.stroke()

  // key-off marker
  ctx.strokeStyle = '#5A5A60'
  ctx.setLineDash([2, 2])
  ctx.beginPath(); ctx.moveTo(keyOffX, top); ctx.lineTo(keyOffX, bottom); ctx.stroke()
  ctx.setLineDash([])
}

onMounted(draw)
watch(() => props.op, draw, { deep: true })
</script>

<template>
  <canvas ref="canvas" class="envelope" />
</template>

<style scoped>
.envelope { width: 100%; height: 64px; display: block; background: var(--bg-void); border: 1px solid var(--border); }
</style>
