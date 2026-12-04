<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, provide, ref, watch } from 'vue'
import { api, ApiRequestError } from '../api/client'
import { useProjectStore } from '../stores/project'
import { WasmPreview } from '../audio/wasmEngine'
import NumericScrubber from './NumericScrubber.vue'
import AppIcon from './AppIcon.vue'
import ScopeWindow from './ScopeWindow.vue'
import { hasProjectNotes } from '../model/types'
import { buildSongSegments } from '../model/song'

// Injection key for the WasmPreview engine so ScopeWindow can access it.
import type { InjectionKey } from 'vue'
const EngineKey: InjectionKey<WasmPreview> = Symbol('wasm-preview-engine')

// S3 transport: real-time WASM preview (bit-identical to bymplay) with
// play/pause/stop, seek, loop and hot-swap during playback. The previous
// whole-song WAV path remains as a fallback for browsers without AudioWorklet.
const project = useProjectStore()
const engine = new WasmPreview()
provide(EngineKey, engine)
const busy = ref(false)
const status = ref('')
const loopEnabled = ref(true)
const fallback = ref(false)
const scopeOpen = ref(false)

let loadedSource = ''
let swapTimer: ReturnType<typeof setTimeout> | undefined
let raf = 0

function tickRate(): number {
  return (project.document.metadata.bpm / 60) * project.document.metadata.ticksPerBeat
}

const hasNotes = computed(() => hasProjectNotes(project.document))
const playTitle = computed(() => hasNotes.value ? 'Play from the playhead (Space)' : 'Add at least one note to enable playback')

const positionLabel = computed(() => {
  const tpb = project.document.metadata.ticksPerBeat
  const tick = Math.max(0, Math.floor(project.playbackTick))
  const barTicks = 4 * tpb
  const bar = Math.floor(tick / barTicks) + 1
  const beat = Math.floor((tick % barTicks) / tpb) + 1
  const withinBeat = (tick % tpb) + 1
  return `${String(bar).padStart(3, '0')}.${beat}.${String(withinBeat).padStart(2, '0')}`
})

// Loop region from the arrangement (last loop-marked segment).
const loopRegion = computed(() => {
  const segments = buildSongSegments(project.document)
  const loopSeg = segments.find((s) => s.loopStart)
  if (!loopSeg) return { startTick: 0, endTick: 0, hasLoop: false }
  return {
    startTick: loopSeg.startTick,
    endTick: loopSeg.endTick,
    hasLoop: true,
  }
})

function decodeBym(base64: string): Uint8Array {
  return Uint8Array.from(atob(base64), (c) => c.charCodeAt(0))
}

async function compileAndLoad(): Promise<boolean> {
  const res = await api.compile(project.previewSource)
  await engine.load(decodeBym(res.bym))
  loadedSource = project.previewSource
  return true
}

async function play() {
  if (busy.value) return
  if (!hasNotes.value) {
    status.value = 'Add at least one note to enable playback'
    return
  }
  busy.value = true
  status.value = ''
  try {
    if (fallback.value) {
      if (wavAudio && wavSource === project.previewSource) {
        await wavAudio.play()
        project.playing = true
        status.value = 'playing (WAV fallback)'
        animate()
      } else {
        await playWav()
      }
      return
    }
    await engine.init()
    project.setCompileErrors([])
    // Apply loop region (start/end ticks) before loading so the engine
    // can wrap the cursor and the worklet can enforce loop at the right point.
    const { startTick, endTick, hasLoop } = loopRegion.value
    engine.setLoopRegion(startTick, endTick, hasLoop)
    engine.setLoop(loopEnabled.value)
    if (loadedSource !== project.previewSource) {
      await compileAndLoad()
      await engine.playLoaded(project.playbackTick)
    } else {
      await engine.play()
    }
    project.playing = true
    animate()
  } catch (err) {
    console.error('[TransportBar] play error:', err)
    if (!fallback.value && !(err instanceof ApiRequestError)) {
      fallback.value = true
      status.value = `AudioWorklet error: ${err instanceof Error ? err.message : String(err)} — WAV preview`
      try {
        await playWav()
        return
      } catch (wavErr) {
        handleError(wavErr)
        return
      }
    }
    handleError(err)
  } finally {
    busy.value = false
  }
}

function pause() {
  if (fallback.value) {
    wavAudio?.pause()
    project.playing = false
    status.value = 'paused (WAV fallback)'
    return
  }
  engine.pause()
  project.playing = false
  status.value = 'paused'
}

function stop() {
  engine.stop()
  stopWav()
  project.playing = false
  project.playbackTick = 0
  status.value = ''
}

function seekTick(tick: number) {
  const target = Math.max(0, tick)
  project.playbackTick = target
  if (fallback.value) {
    if (wavAudio && Number.isFinite(wavAudio.duration)) {
      wavAudio.currentTime = Math.min(target / tickRate(), Math.max(0, wavAudio.duration - 0.001))
    }
    return
  }
  engine.seekTick(target)
}

function toggleLoop() {
  loopEnabled.value = !loopEnabled.value
  engine.setLoop(loopEnabled.value)
  // Re-apply region when loop is toggled so the worklet enables/disables
  // the loop point on the currently active song.
  const { startTick, endTick, hasLoop } = loopRegion.value
  engine.setLoopRegion(startTick, endTick, hasLoop)
  if (wavAudio) wavAudio.loop = loopEnabled.value
}

function handleError(err: unknown) {
  if (err instanceof ApiRequestError) {
    project.setCompileErrors(err.errors)
  } else {
    project.toast(err instanceof Error ? err.message : String(err), 'error')
  }
  status.value = err instanceof Error ? err.message : String(err)
  project.playing = false
}

engine.onEnded = () => {
  project.playing = false
  project.playbackTick = 0
  loadedSource = '' // force a fresh load on the next play
}
engine.onError = (message) => {
  status.value = `audio engine error: ${message}`
}

watch(hasNotes, (present) => {
  if (!present && project.playing) stop()
})

// Hot-swap: while playing, recompile edits (debounced) and swap engines
// without stopping; the cursor position is preserved chip-accurately.
watch(
  () => project.document,
  () => {
    if (!project.playing || fallback.value) return
    if (swapTimer) clearTimeout(swapTimer)
    swapTimer = setTimeout(async () => {
      if (!project.playing || loadedSource === project.previewSource) return
      // Capture the current tick BEFORE compiling, so we can seek to the
      // same musical position after the new song loads (which may have a
      // different tickRate if BPM changed).
      const targetTick = engine.cursorTick()
      try {
        await compileAndLoad()
        // Apply loop region to the new song.
        const { startTick, endTick, hasLoop } = loopRegion.value
        engine.setLoopRegion(startTick, endTick, hasLoop)
        engine.setLoop(loopEnabled.value)
        // Seek to the captured tick using the NEW tickRate, then swap.
        engine.seekTick(targetTick)
        engine.hotSwap()
        status.value = 'live update'
      } catch (err) {
        handleError(err)
      }
    }, 600)
  },
  { deep: true },
)

function animate() {
  if (project.playing && !fallback.value) {
    project.playbackTick = engine.cursorTick()
  } else if (project.playing && wavAudio) {
    project.playbackTick = wavAudio.currentTime * tickRate()
  }
  raf = requestAnimationFrame(animate)
}

// --- WAV fallback (pre-S3 path) ----------------------------------------------

let wavAudio: HTMLAudioElement | null = null
let wavUrl = ''
let wavSource = ''

async function playWav() {
  const source = project.previewSource
  const startSeconds = Math.max(0, project.playbackTick / tickRate())
  const blob = await api.render({ ymgl: source })
  stopWav()
  wavUrl = URL.createObjectURL(blob)
  wavAudio = new Audio(wavUrl)
  wavAudio.preload = 'auto'
  wavAudio.loop = loopEnabled.value
  wavAudio.onended = () => stop()
  wavSource = source

  // currentTime is only reliable after metadata. Seek before play() so a
  // paused ruler position is honored without an audible jump from tick zero.
  await new Promise<void>((resolve, reject) => {
    const audio = wavAudio!
    audio.addEventListener('loadedmetadata', () => {
      audio.currentTime = Math.min(startSeconds, Math.max(0, audio.duration - 0.001))
      resolve()
    }, { once: true })
    audio.addEventListener('error', () => reject(new Error('could not load WAV preview')), { once: true })
    audio.load()
  })
  await wavAudio.play()
  project.playing = true
  status.value = 'playing (WAV fallback)'
  animate()
}

function stopWav() {
  wavAudio?.pause()
  if (wavUrl) URL.revokeObjectURL(wavUrl)
  wavUrl = ''
  wavAudio = null
  wavSource = ''
}

onMounted(() => {
  if (typeof AudioWorkletNode === 'undefined') fallback.value = true
})

onBeforeUnmount(() => {
  stop()
  engine.destroy()
  cancelAnimationFrame(raf)
})

defineExpose({ play, pause, stop, seekTick })
</script>

<template>
  <div class="transport">
    <button v-if="!project.playing" class="primary transport-btn" :disabled="busy || !hasNotes" :title="playTitle" @click="play"><AppIcon name="play" /> Play</button>
    <button v-else class="primary transport-btn" @click="pause"><AppIcon name="pause" /> Pause</button>
    <button class="transport-btn" @click="stop"><AppIcon name="stop" /> Stop</button>
    <button class="loop icon-btn" :class="{ on: loopEnabled }" title="Loop playback" aria-label="Loop playback" @click="toggleLoop"><AppIcon name="loop" /></button>
    <button class="scope icon-btn" :class="{ on: scopeOpen }" title="Oscilloscope" aria-label="Oscilloscope" @click="scopeOpen = !scopeOpen"><AppIcon name="scope" /></button>
    <span class="position mono" title="Playhead: bar.beat.tick">{{ positionLabel }}</span>
    <NumericScrubber
      class="bpm"
      label="BPM"
      :model-value="project.document.metadata.bpm"
      :min="1"
      :max="65535"
      @update:model-value="project.editTagged('metadata.bpm', (doc) => { doc.metadata.bpm = $event })"
    />
    <span class="tpb dim">{{ project.document.metadata.ticksPerBeat }} TPB</span>
    <span class="status dim">{{ status }}</span>
  </div>
  <ScopeWindow />
</template>

<style scoped>
.transport { min-width: 0; display: flex; align-items: center; gap: 4px; }
.transport-btn { display: inline-flex; align-items: center; gap: 4px; }
.icon-btn { width: 24px; display: inline-grid; place-items: center; padding: 0; }
.loop.on { color: var(--ink-inverse); background: var(--accent); border-color: var(--accent); }
.scope.on { color: var(--ink-inverse); background: var(--accent); border-color: var(--accent); }
.position {
  height: 20px;
  min-width: 80px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0 8px;
  color: var(--accent);
  background: var(--bg-void);
  border: 1px solid var(--border-subtle);
  font-size: 12px;
  line-height: 16px;
}
.bpm { width: 112px; }
.tpb { color: var(--text-muted); font-size: 10px; line-height: 12px; white-space: nowrap; }
.status { min-width: 0; margin-left: auto; overflow: hidden; color: var(--text-dim); font-size: 12px; text-overflow: ellipsis; white-space: nowrap; }
</style>
