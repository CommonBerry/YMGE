<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api, ApiRequestError, type ProjectSummary } from '../api/client'
import { exportProject, type ExportFormat } from '../api/download'
import { demoProject, sixChannelProject } from '../model/templates'
import { emptyProject } from '../model/types'
import { YmglError } from '../model/ymgl'
import { useProjectStore } from '../stores/project'

const project = useProjectStore()
const projects = ref<ProjectSummary[]>([])
const examples = ref<string[]>([])
const showOpen = ref(false)
const showNew = ref(false)
const exporting = ref('')
const message = ref('')
const fileInput = ref<HTMLInputElement | null>(null)

onMounted(refresh)

async function refresh() {
  try {
    projects.value = (await api.listProjects()).projects
    examples.value = (await api.listExamples()).examples
  } catch {
    projects.value = []
  }
}

async function save() {
  message.value = ''
  try {
    if (!project.name) {
      const name = prompt('Project name:', 'untitled')
      if (!name) return
      await project.saveAs(name)
    } else {
      await project.save()
    }
    await refresh()
  } catch (err) {
    message.value = err instanceof ApiRequestError ? err.message : String(err)
  }
}

defineExpose({ save, refresh })

async function saveAs() {
  const name = prompt('Save as:', project.name || 'untitled')
  if (!name) return
  try {
    await project.saveAs(name)
    await refresh()
  } catch (err) {
    message.value = err instanceof ApiRequestError ? err.message : String(err)
  }
}

async function open(name: string) {
  if (project.dirty && !confirm('Discard unsaved changes?')) return
  try {
    await project.open(name)
    showOpen.value = false
  } catch (err) {
    message.value = err instanceof ApiRequestError ? err.message : String(err)
  }
}

async function remove(name: string) {
  if (!confirm(`Delete project "${name}"?`)) return
  await api.deleteProject(name)
  await refresh()
}

function newProject(template?: Parameters<typeof project.newProject>[0]) {
  if (project.dirty && !confirm('Discard unsaved changes?')) return
  project.newProject(template)
  showNew.value = false
}

async function newFromExample(name: string) {
  if (project.dirty && !confirm('Discard unsaved changes?')) return
  try {
    const text = await api.exampleText(name)
    project.importText(text)
    project.saving = `example "${name}" (unsaved)`
    showNew.value = false
  } catch (err) {
    message.value = err instanceof ApiRequestError ? err.message : String(err)
  }
}

// S4.9 — import an arbitrary .ymgl file from disk (parsed client-side).
function pickFile() {
  fileInput.value?.click()
}

async function onFilePicked(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  if (project.dirty && !confirm('Discard unsaved changes?')) return
  try {
    const text = await file.text()
    project.importText(text)
    message.value = ''
  } catch (err) {
    message.value = err instanceof YmglError ? err.message : String(err)
  }
}

async function doExport(format: ExportFormat) {
  exporting.value = format
  message.value = ''
  try {
    await exportProject(project.document, format, project.name || 'untitled')
  } catch (err) {
    message.value = err instanceof ApiRequestError ? err.message : String(err)
  } finally {
    exporting.value = ''
  }
}
</script>

<template>
  <div class="project-menu">
    <button title="New project (empty, templates, examples)" @click="showNew = true; refresh()">New</button>
    <button title="Open project" @click="showOpen = true; refresh()">Open</button>
    <button title="Import a .ymgl file from disk" @click="pickFile">Import</button>
    <input ref="fileInput" type="file" accept=".ymgl" style="display: none" @change="onFilePicked" />
    <button class="primary" title="Save (Ctrl+S)" @click="save">Save</button>
    <button title="Save as" @click="saveAs">Save as</button>
    <span class="sep" />
    <button
      v-for="fmt in ['ymgl', 'ymas', 'bym', 'wav'] as ExportFormat[]"
      :key="fmt"
      :disabled="exporting !== ''"
      title="Export the current buffer (no save required)"
      @click="doExport(fmt)"
    >
      {{ exporting === fmt ? '…' : fmt }}
    </button>
    <span class="project-name dim">
      {{ project.name || 'untitled' }}{{ project.dirty ? ' *' : '' }}
      <span class="saving">{{ project.saving }}</span>
    </span>
    <span v-if="message" class="error msg">{{ message }}</span>

    <div v-if="showNew" class="overlay" @click.self="showNew = false">
      <div class="dialog panel">
        <div class="panel-title">New project</div>
        <div class="project-row"><button class="open-name" @click="newProject(emptyProject())">Empty</button></div>
        <div class="project-row"><button class="open-name" @click="newProject(demoProject())">Demo — 3 channels (bass, lead, kick)</button></div>
        <div class="project-row"><button class="open-name" @click="newProject(sixChannelProject())">Six channels — all instruments</button></div>
        <template v-if="examples.length">
          <div class="panel-title">From an official example</div>
          <div v-for="name in examples" :key="name" class="project-row">
            <button class="open-name" @click="newFromExample(name)">{{ name }}</button>
          </div>
        </template>
        <button class="close" @click="showNew = false">Close</button>
      </div>
    </div>

    <div v-if="showOpen" class="overlay" @click.self="showOpen = false">
      <div class="dialog panel">
        <div class="panel-title">Open project</div>
        <div v-if="!projects.length" class="empty dim">No saved projects yet.</div>
        <div v-for="p in projects" :key="p.name" class="project-row">
          <button class="open-name" @click="open(p.name)">{{ p.name }}</button>
          <span class="dim date">{{ new Date(p.updated_at).toLocaleString() }}</span>
          <button class="mini" title="Delete" @click="remove(p.name)">✕</button>
        </div>
        <button class="close" @click="showOpen = false">Close</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.project-menu { min-width: 0; display: flex; align-items: center; justify-content: flex-end; gap: 4px; flex-wrap: wrap; }
.sep { width: 4px; }
.project-name { min-width: 0; max-width: 200px; margin-left: 4px; overflow: hidden; font-size: 10px; line-height: 12px; text-overflow: ellipsis; white-space: nowrap; }
.saving { margin-left: 4px; color: var(--text-muted); }
.msg { max-width: 240px; overflow: hidden; font-size: 10px; line-height: 12px; text-overflow: ellipsis; white-space: nowrap; }
.overlay { position: fixed; inset: 0; z-index: 40; display: flex; align-items: center; justify-content: center; background: #0C0C0DCC; }
.dialog { width: 460px; max-width: calc(100vw - 32px); max-height: 70vh; padding-bottom: 8px; background: var(--bg-raised); border-color: var(--border-modal); overflow-y: auto; }
.project-row { min-height: 28px; display: flex; align-items: center; gap: 8px; padding: 4px 8px; }
.open-name { flex: 1; text-align: left; }
.date { font-size: 10px; line-height: 12px; }
.empty { padding: 16px; }
.close { margin: 4px 8px 0; }
.mini { width: 20px; min-height: 20px; height: 20px; padding: 0; }
</style>
