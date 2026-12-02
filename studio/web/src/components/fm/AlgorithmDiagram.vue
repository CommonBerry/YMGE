<script setup lang="ts">
import { computed } from 'vue'
import { ALGO_DIAGRAMS, isCarrier } from '../../model/fm'

const props = defineProps<{ algo: number }>()
const diagram = computed(() => ALGO_DIAGRAMS[props.algo])

// Normalize the source graph onto a strict 4px grid. Nodes are always 20x20;
// topology is preserved while routing remains orthogonal and pixel-aligned.
const layout = computed(() => {
  const xs = [...new Set(diagram.value.nodes.map((n) => n.x))].sort((a, b) => a - b)
  const ys = [...new Set(diagram.value.nodes.map((n) => n.y))].sort((a, b) => a - b)
  const nodes = new Map(diagram.value.nodes.map((node) => [node.op, {
    x: 4 + xs.indexOf(node.x) * 40,
    y: 4 + ys.indexOf(node.y) * 28,
  }]))
  const maxX = Math.max(...[...nodes.values()].map((node) => node.x))
  const height = Math.max(64, 4 + (ys.length - 1) * 28 + 28)
  const out = { x: maxX + 52, y: Math.round(height / 2) }
  return { nodes, out, height, width: out.x + 36 }
})

function nodePos(op: number) {
  return layout.value.nodes.get(op)!
}

function edgePath(from: number, to: number): string {
  const a = nodePos(from)
  const startX = a.x + 20
  const startY = a.y + 10
  const end = to === 0 ? layout.value.out : (() => {
    const b = nodePos(to)
    return { x: b.x, y: b.y + 10 }
  })()
  const midX = Math.round((startX + end.x) / 2)
  return `M ${startX} ${startY} H ${midX} V ${end.y} H ${end.x}`
}
</script>

<template>
  <svg :viewBox="`0 0 ${layout.width} ${layout.height}`" class="algo-diagram">
    <defs>
      <marker :id="`arrow-${algo}`" viewBox="0 0 6 6" refX="5" refY="3" markerWidth="4" markerHeight="4" orient="auto">
        <path d="M 0 0 L 6 3 L 0 6 Z" class="arrowhead" />
      </marker>
    </defs>
    <path
      v-for="(edge, i) in diagram.edges"
      :key="i"
      :d="edgePath(edge.from, edge.to)"
      class="edge"
      :marker-end="`url(#arrow-${algo})`"
    />
    <g v-for="node in diagram.nodes" :key="node.op">
      <rect
        :x="nodePos(node.op).x"
        :y="nodePos(node.op).y"
        width="20"
        height="20"
        :class="['node', isCarrier(algo, node.op - 1) ? 'carrier' : 'modulator']"
      />
      <text :x="nodePos(node.op).x + 10" :y="nodePos(node.op).y + 14" class="label">{{ node.op }}</text>
    </g>
    <text :x="layout.out.x + 4" :y="layout.out.y + 4" class="out-label">OUT</text>
  </svg>
</template>

<style scoped>
.algo-diagram { width: 100%; min-height: 64px; display: block; background: var(--bg-void); }
.edge { fill: none; stroke: var(--text-dim); stroke-width: 1; vector-effect: non-scaling-stroke; }
.arrowhead { fill: var(--text-dim); }
.node { stroke-width: 1; vector-effect: non-scaling-stroke; }
.node.carrier { fill: #2D9CDB40; stroke: var(--accent); }
.node.modulator { fill: var(--bg-void); stroke: var(--warning); }
.label { fill: var(--text); font-family: 'Cascadia Mono', 'SFMono-Regular', Consolas, monospace; font-size: 10px; text-anchor: middle; }
.out-label { fill: var(--ok); font-family: 'Cascadia Mono', 'SFMono-Regular', Consolas, monospace; font-size: 10px; }
</style>
