<script setup lang="ts">
withDefaults(defineProps<{
  name: 'play' | 'pause' | 'stop' | 'loop' | 'pencil' | 'select' | 'fit' |
    'previous' | 'next' | 'up' | 'down' | 'close' | 'settings' | 'warning' | 'zoom-in' | 'zoom-out' | 'scope'
  label?: string
}>(), { label: '' })
</script>

<template>
  <svg
    class="app-icon"
    viewBox="0 0 16 16"
    width="16"
    height="16"
    fill="none"
    stroke="currentColor"
    stroke-width="1"
    stroke-linecap="square"
    stroke-linejoin="miter"
    :role="label ? 'img' : undefined"
    :aria-label="label || undefined"
    :aria-hidden="label ? undefined : 'true'"
  >
    <path v-if="name === 'play'" d="M4 2 13 8 4 14Z" fill="currentColor" stroke="none" />
    <g v-else-if="name === 'pause'" fill="currentColor" stroke="none"><path d="M3 2h4v12H3zM9 2h4v12H9z" /></g>
    <path v-else-if="name === 'stop'" d="M3 3h10v10H3z" fill="currentColor" stroke="none" />
    <g v-else-if="name === 'loop'">
      <path d="M3 6V4h8V2l3 3-3 3V6H3ZM13 10v2H5v2l-3-3 3-3v2h8Z" fill="currentColor" stroke="none" />
    </g>
    <g v-else-if="name === 'pencil'"><path d="m3 13 1-4 7-7 3 3-7 7-4 1Z M10 3l3 3 M4 9l3 3" /></g>
    <g v-else-if="name === 'select'"><path d="M6 2H2v4M10 2h4v4M14 10v4h-4M6 14H2v-4" /><path d="m6 4 6 3-3 1-1 3-2-7Z" fill="currentColor" /></g>
    <g v-else-if="name === 'fit'"><path d="M6 2H2v4M10 2h4v4M14 10v4h-4M6 14H2v-4M2 6l4-4M14 6l-4-4M14 10l-4 4M2 10l4 4" /></g>
    <path v-else-if="name === 'previous'" d="m11 3-5 5 5 5" />
    <path v-else-if="name === 'next'" d="m5 3 5 5-5 5" />
    <path v-else-if="name === 'up'" d="m3 11 5-5 5 5" />
    <path v-else-if="name === 'down'" d="m3 5 5 5 5-5" />
    <g v-else-if="name === 'zoom-in'"><path d="M5 2h4l2 2v4L9 10H5L3 8V4l2-2ZM10 10l4 4M6 4v4M4 6h4" /></g>
    <g v-else-if="name === 'zoom-out'"><path d="M5 2h4l2 2v4L9 10H5L3 8V4l2-2ZM10 10l4 4M4 6h4" /></g>
    <path v-else-if="name === 'close'" d="m3 3 10 10M13 3 3 13" />
    <g v-else-if="name === 'settings'"><path d="M2 4h12M2 8h12M2 12h12" /><path d="M5 2v4M10 6v4M7 10v4" stroke-width="2" /></g>
    <g v-else-if="name === 'warning'"><path d="m8 1 7 13H1L8 1Z" /><path d="M8 5v4M8 12v1" stroke-width="2" /></g>
    <g v-else-if="name === 'scope'"><path d="M3 8h10M8 3v10" /><path d="M3 8c0-2 2-5 5-5s5 3 5 5-2 5-5 5" stroke-width="0.8" fill="none" /></g>
  </svg>
</template>

<style scoped>
.app-icon { display: block; flex: 0 0 16px; color: inherit; }
</style>
