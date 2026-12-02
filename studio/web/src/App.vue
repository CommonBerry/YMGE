<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { api } from './api/client'
import { useProjectStore } from './stores/project'
import TransportBar from './components/TransportBar.vue'
import TrackList from './components/TrackList.vue'
import PianoRoll from './components/PianoRoll.vue'
import InspectorPanel from './components/InspectorPanel.vue'
import ProjectMenu from './components/ProjectMenu.vue'
import InstrumentEditor from './components/fm/InstrumentEditor.vue'
import Toasts from './components/Toasts.vue'
import AppIcon from './components/AppIcon.vue'

const project = useProjectStore()
const serverInfo = ref('connecting…')
const menu = ref<InstanceType<typeof ProjectMenu> | null>(null)
const transport = ref<InstanceType<typeof TransportBar> | null>(null)
const leftOpen = ref(true)
const rightOpen = ref(true)
const workspaceStyle = computed(() => ({
  gridTemplateColumns: `${leftOpen.value ? 'clamp(184px, 16vw, 224px)' : '0px'} minmax(0, 1fr) ${rightOpen.value ? 'clamp(248px, 20vw, 288px)' : '0px'}`,
}))

function onKeydown(event: KeyboardEvent) {
  const target = event.target as HTMLElement
  if (target.closest('input, textarea, select, button, [role="slider"], [contenteditable="true"]')) return
  const mod = event.ctrlKey || event.metaKey

  if (event.key === ' ' && !mod) {
    event.preventDefault()
    if (project.playing) transport.value?.pause()
    else void transport.value?.play()
    return
  }
  if (event.key === 'Escape') {
    project.clearSelection()
    project.closeInstrumentEditor()
    return
  }
  if (!mod) {
    if (event.key === 'Delete' || event.key === 'Backspace') {
      event.preventDefault()
      project.deleteSelection()
    }
    return
  }

  switch (event.key.toLowerCase()) {
    case 's':
      event.preventDefault()
      menu.value?.save()
      break
    case 'z':
      event.preventDefault()
      if (event.shiftKey) project.redo()
      else project.undo()
      break
    case 'y':
      event.preventDefault()
      project.redo()
      break
    case 'a':
      event.preventDefault()
      project.selectAllInChannel()
      break
    case 'd':
      event.preventDefault()
      project.duplicateSelection()
      break
    case 'c':
      event.preventDefault()
      project.copySelection()
      break
    case 'v':
      event.preventDefault()
      project.pasteSelection()
      break
  }
}

onMounted(async () => {
  window.addEventListener('keydown', onKeydown)
  try {
    const health = await api.health()
    serverInfo.value = `server v${health.version} · render ${health.render ? 'ready' : 'unavailable'}`
  } catch {
    serverInfo.value = 'server offline'
  }
})

watch(() => project.loadRevision, () => transport.value?.stop())

onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown))
</script>

<template>
  <div class="studio">
    <header class="topbar">
      <span class="brand">YMGE <strong>Studio</strong></span>
      <TransportBar ref="transport" />
      <ProjectMenu ref="menu" />
    </header>

    <div class="workspace" :style="workspaceStyle">
      <TrackList v-show="leftOpen" class="tracks" />
      <PianoRoll class="roll" @seek="transport?.seekTick" />
      <InspectorPanel v-show="rightOpen" class="inspector" />
    </div>

    <footer class="statusbar dim">
      <span class="server-info">{{ serverInfo }}</span>
      <span class="shortcut-help">Space play · drag ruler to seek · Ctrl+S save · Ctrl+Z/Y undo/redo</span>
      <div class="status-actions">
        <button class="panel-toggle" :class="{ on: leftOpen }" :aria-pressed="leftOpen" @click="leftOpen = !leftOpen">Channels</button>
        <button class="panel-toggle" :class="{ on: rightOpen }" :aria-pressed="rightOpen" @click="rightOpen = !rightOpen">Inspector</button>
      </div>
    </footer>

    <InstrumentEditor />
    <Toasts />
  </div>
  <div class="small-screen-warning" role="alert">
    <AppIcon name="warning" label="Desktop viewport required" />
    <strong>Desktop viewport required</strong>
    <span>YMGE Studio needs at least 1024 × 640 pixels.</span>
    <span class="dim">Increase the window or use a desktop display. Small screens are not supported.</span>
  </div>
</template>

<style scoped>
.studio {
  height: 100%;
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 4px;
  background: var(--bg);
}
.topbar {
  display: grid;
  grid-template-columns: 160px minmax(0, 1fr);
  grid-template-areas: 'brand project' 'transport transport';
  align-items: center;
  gap: 4px 8px;
  padding: 4px;
  background: var(--bg-panel);
  border: 1px solid var(--border);
}
.brand {
  grid-area: brand;
  font-size: 12px;
  font-weight: 700;
  line-height: 16px;
  letter-spacing: 0.05em;
  text-transform: uppercase;
  white-space: nowrap;
}
.brand strong { color: var(--text); }
.topbar :deep(.transport) { grid-area: transport; }
.topbar :deep(.project-menu) { grid-area: project; justify-content: flex-end; }
.workspace {
  flex: 1;
  min-height: 0;
  display: grid;
  gap: 4px;
}
.workspace :deep(.tracks) { grid-column: 1; }
.workspace :deep(.roll) { grid-column: 2; }
.workspace :deep(.inspector) { grid-column: 3; }
.statusbar {
  min-height: 24px;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 4px;
  font-size: 10px;
  line-height: 12px;
  white-space: nowrap;
}
.server-info { overflow: hidden; text-overflow: ellipsis; }
.shortcut-help { color: var(--text-muted); overflow: hidden; text-overflow: ellipsis; }
.status-actions { display: flex; gap: 4px; margin-left: auto; }
.panel-toggle { min-height: 20px; height: 20px; font-size: 10px; line-height: 12px; text-transform: uppercase; }
.panel-toggle.on { color: var(--ink-inverse); background: var(--accent); border-color: var(--accent); }
.small-screen-warning { display: none; }
@media (max-width: 1199px) {
  .shortcut-help { display: none; }
}
@media (max-width: 1023px), (max-height: 639px) {
  .studio { display: none; }
  .small-screen-warning {
    height: 100%;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 8px;
    padding: 24px;
    color: var(--text);
    background: var(--bg);
    text-align: center;
  }
  .small-screen-warning strong { font-size: 12px; line-height: 16px; text-transform: uppercase; }
}
</style>
