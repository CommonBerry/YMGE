<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useProjectStore } from '../stores/project'
import { PITCH_COUNT, isBlackKey, pitchName } from '../model/pitch'
import { addNote, deleteNote, moveNote, resizeNote } from '../model/edit'
import type { Channel, NoteEvent } from '../model/types'
import { buildSongSegments, SONG_VIEW, songLength, type SongSegment } from '../model/song'
import AppIcon from './AppIcon.vue'
import { clampRowHeight, clampZoomX, DEFAULT_ROW_HEIGHT, DEFAULT_ZOOM_X, MAX_ZOOM_X, MIN_ZOOM_X } from '../model/viewport'

// Interactive Canvas 2D piano roll. One channel is editable at a time; the
// other channels of the active track render as ghosts for context.
const project = useProjectStore()
const canvas = ref<HTMLCanvasElement | null>(null)
const wrap = ref<HTMLDivElement | null>(null)
const emit = defineEmits<{ (e: 'seek', tick: number): void }>()

const GUTTER_W = 56
const RULER_H = 28
// Ruler is split into two horizontal bands so the playhead handle and
// bar numbers never overlap:
//   - Handle band: y = 0 .. HANDLE_BAND_H (exclusive)
//   - Text band:   y = HANDLE_BAND_H .. RULER_H
const HANDLE_BAND_H = 14
const RESIZE_PX = 4
const GRID_FONT = '10px "JetBrains Mono Variable", monospace'

const CHANNEL_COLORS: Record<number, string> = {
  1: '#2D9CDB', 2: '#27AE60', 3: '#F2994A', 4: '#EB5757', 5: '#94949B', 6: '#1D6FA3',
}

let ctx: CanvasRenderingContext2D | null = null
let dpr = 1
const scrollX = ref(0) // pixels
const scrollY = ref(0)
const rowH = ref(DEFAULT_ROW_HEIGHT)
const viewportH = ref(0)
const viewportW = ref(0)
let rafPending = false
let observer: ResizeObserver | null = null

const tpb = computed(() => project.document.metadata.ticksPerBeat)
const snapTicks = computed(() => Math.max(1, Math.round(tpb.value / project.snapDiv)))
const track = computed(() => project.activeTrack)
const activeChannel = computed<Channel | undefined>(() =>
  track.value.channels.find((c) => c.number === project.selectedChannel),
)
const arrangement = computed(() => buildSongSegments(project.document))
const segments = computed<SongSegment[]>(() => {
  if (project.songView) return arrangement.value
  return [{
    track: track.value,
    startTick: 0,
    endTick: track.value.lengthTicks,
    loopStart: project.document.play.some((s) => s.kind === 'loop' && s.track === track.value.name),
    occurrence: 0,
  }]
})
const arrangementTicks = computed(() =>
  project.songView ? songLength(arrangement.value) : track.value.lengthTicks,
)
const baseTotalTicks = computed(() =>
  Math.max(arrangementTicks.value + (project.songView ? 0 : 32), 4 * tpb.value * 4),
)
// Virtual timeline: grows monotonically as the user approaches the right
// edge, instead of stopping at four bars for an empty project.
const virtualEndTick = ref(0)
const totalTicks = computed(() => Math.max(baseTotalTicks.value, virtualEndTick.value))

function displayedPlaybackTick(): number {
  if (project.songView) return project.playbackTick
  const segment = arrangement.value.find((s) => s.track.name === track.value.name)
  return project.playbackTick - (segment?.startTick ?? 0)
}

// --- coordinate helpers -----------------------------------------------------

function tickToX(tick: number): number {
  return Math.round(GUTTER_W + tick * project.zoomX - scrollX.value)
}
function xToTick(x: number): number {
  return (x - GUTTER_W + scrollX.value) / project.zoomX
}
function pitchToY(pitch: number): number {
  return Math.round(RULER_H + (PITCH_COUNT - 1 - pitch) * rowH.value - scrollY.value)
}
function yToPitch(y: number): number {
  return PITCH_COUNT - 1 - Math.floor((y - RULER_H + scrollY.value) / rowH.value)
}
function snapFloor(tick: number): number {
  return Math.max(0, Math.floor(tick / snapTicks.value) * snapTicks.value)
}
function clampPitch(pitch: number): number {
  return Math.max(0, Math.min(PITCH_COUNT - 1, pitch))
}

/** Keeps at least two bars of grid beyond the visible/rightmost requested
 * tick. Reaching the scrollbar edge extends maxScrollX again, so horizontal
 * navigation and playhead placement are effectively unbounded. */
function ensureGridEnd(targetTick = 0) {
  if (viewportW.value <= 0) return
  const visibleEnd = xToTick(viewportW.value)
  const margin = Math.max(1, 2 * 4 * tpb.value)
  const required = Math.ceil(Math.max(visibleEnd, targetTick) + margin)
  if (required > virtualEndTick.value) virtualEndTick.value = required
}

// --- drawing ----------------------------------------------------------------

function scheduleDraw() {
  if (rafPending) return
  rafPending = true
  requestAnimationFrame(() => {
    rafPending = false
    draw()
  })
}

function draw() {
  const el = canvas.value
  if (!el || !ctx) return
  const w = el.clientWidth
  const h = el.clientHeight
  ensureGridEnd()
  ctx.fillStyle = '#0C0C0D'
  ctx.fillRect(0, 0, w, h)

  drawGrid(w, h)
  drawSectionMarkers()
  drawGhosts()
  drawNotes()
  drawMarquee()
  drawLoopMarker(h)
  drawGutter(h)
  drawRuler(w)
  drawCursor(h)
}

function drawGrid(w: number, h: number) {
  if (!ctx) return
  const firstPitch = clampPitch(yToPitch(h) - 1)
  const lastPitch = clampPitch(yToPitch(RULER_H) + 1)

  // Horizontal rows: black keys get a darker lane, C rows an octave line.
  for (let pitch = firstPitch; pitch <= lastPitch; pitch++) {
    const y = pitchToY(pitch)
    if (isBlackKey(pitch)) {
      ctx.fillStyle = '#111112'
      ctx.fillRect(GUTTER_W, y, w - GUTTER_W, rowH.value)
    }
    if (pitch % 12 === 0) {
      ctx.strokeStyle = '#3A3A3E'
      ctx.beginPath(); ctx.moveTo(GUTTER_W, y); ctx.lineTo(w, y); ctx.stroke()
    }
  }

  // Vertical lines: iterate by grid line type instead of every tick.
  // This is O(visible grid lines) instead of O(visible ticks), critical for
  // large songs at zoom-out.
  const startTick = Math.max(0, Math.floor(xToTick(GUTTER_W)))
  const endTick = Math.min(totalTicks.value, Math.ceil(xToTick(w)) + 1)
  const barTicks = 4 * tpb.value

  // Major (bar) lines: always drawn.
  const majorStep = Math.max(1, Math.ceil(24 / (barTicks * project.zoomX)))
  const majorInterval = barTicks * majorStep
  const firstMajor = Math.ceil(startTick / majorInterval) * majorInterval
  ctx.strokeStyle = '#3A3A3E'
  for (let tick = firstMajor; tick <= endTick; tick += majorInterval) {
    const x = tickToX(tick)
    ctx.beginPath(); ctx.moveTo(x, RULER_H); ctx.lineTo(x, h); ctx.stroke()
  }

  // Beat lines: drawn when wide enough.
  if (tpb.value * project.zoomX >= 6) {
    const firstBeat = Math.ceil(startTick / tpb.value) * tpb.value
    ctx.strokeStyle = '#262629'
    for (let tick = firstBeat; tick <= endTick; tick += tpb.value) {
      if (tick % majorInterval === 0) continue // already drawn as major
      const x = tickToX(tick)
      ctx.beginPath(); ctx.moveTo(x, RULER_H); ctx.lineTo(x, h); ctx.stroke()
    }
  }

  // Snap lines: drawn when wide enough.
  if (snapTicks.value * project.zoomX >= 4) {
    const firstSnap = Math.ceil(startTick / snapTicks.value) * snapTicks.value
    ctx.strokeStyle = '#212124'
    for (let tick = firstSnap; tick <= endTick; tick += snapTicks.value) {
      if (tick % majorInterval === 0 || (tpb.value * project.zoomX >= 6 && tick % tpb.value === 0)) continue
      const x = tickToX(tick)
      ctx.beginPath(); ctx.moveTo(x, RULER_H); ctx.lineTo(x, h); ctx.stroke()
    }
  }
}

function drawSectionMarkers() {
  if (!ctx || !project.songView) return
  ctx.font = GRID_FONT
  for (const segment of segments.value) {
    const x = tickToX(segment.startTick)
    if (x > ctx.canvas.clientWidth || tickToX(segment.endTick) < GUTTER_W) continue
    ctx.strokeStyle = '#94949B'
    ctx.beginPath()
    ctx.moveTo(Math.max(GUTTER_W, x), RULER_H)
    ctx.lineTo(Math.max(GUTTER_W, x), ctx.canvas.clientHeight)
    ctx.stroke()
    if (x >= GUTTER_W && (segment.endTick - segment.startTick) * project.zoomX >= 48) {
      ctx.fillStyle = '#E4E4E7'
      ctx.fillText(segment.track.name + (segment.loopStart ? '  ↩ loop' : ''), x + 5, RULER_H + 12)
    }
  }
}

function drawNoteRect(note: NoteEvent, color: string, ghost: boolean, channelNumber = 0, offset = 0) {
  if (!ctx) return
  const x = tickToX(offset + note.start)
  const width = Math.max(1, Math.round(note.duration * project.zoomX))
  const y = pitchToY(note.pitch)
  const canvasW = ctx.canvas.clientWidth
  const canvasH = ctx.canvas.clientHeight
  if (x + width < GUTTER_W || x > canvasW || y + rowH.value < RULER_H || y > canvasH) return

  const left = Math.max(x, GUTTER_W)
  const top = Math.max(y, RULER_H)
  const visibleW = Math.min(x + width, canvasW) - left
  const visibleH = Math.min(y + rowH.value, canvasH) - top
  if (visibleW <= 0 || visibleH <= 0) return
  const insetX = visibleW >= 4 ? 1 : 0
  const insetY = visibleH >= 4 ? 1 : 0

  ctx.globalAlpha = ghost ? (project.songView ? 0.48 : 0.22) : 1
  ctx.fillStyle = color
  ctx.fillRect(
    left + insetX,
    top + insetY,
    Math.max(1, visibleW - 2 * insetX),
    Math.max(1, visibleH - 2 * insetY),
  )
  if (!ghost && visibleW >= 5 && visibleH >= 5) {
    const selected = project.isSelected(channelNumber, note)
    ctx.strokeStyle = selected ? '#E4E4E7' : '#E4E4E755'
    ctx.lineWidth = selected ? 2 : 1
    ctx.strokeRect(left + 2, top + 2, visibleW - 4, visibleH - 4)
    ctx.lineWidth = 1
  }
  ctx.globalAlpha = 1
}

function drawNotes() {
  const canvasW = ctx!.canvas.clientWidth
  const canvasH = ctx!.canvas.clientHeight
  const visLeft = GUTTER_W
  const visRight = canvasW
  const visTop = RULER_H
  const visBottom = canvasH

  for (const segment of segments.value) {
    const channel = segment.track.channels.find((c) => c.number === project.selectedChannel)
    if (!channel) continue
    const color = CHANNEL_COLORS[channel.number]
    const segOffset = segment.startTick
    for (const note of channel.notes) {
      // Quick viewport culling before the more expensive drawNoteRect.
      const noteLeft = tickToX(segOffset + note.start)
      const noteRight = noteLeft + note.duration * project.zoomX
      const noteTop = pitchToY(note.pitch)
      const noteBottom = noteTop + rowH.value
      if (noteRight < visLeft || noteLeft > visRight || noteBottom < visTop || noteTop > visBottom) {
        continue
      }
      drawNoteRect(note, color, false, channel.number, segOffset)
    }
  }
}

function drawMarquee() {
  if (!ctx || gesture?.kind !== 'marquee') return
  const { x1, y1, x2, y2 } = gesture
  const left = Math.max(GUTTER_W, Math.min(x1, x2))
  const top = Math.max(RULER_H, Math.min(y1, y2))
  const w = Math.abs(x2 - x1)
  const h = Math.abs(y2 - y1)
  ctx.fillStyle = '#2D9CDB40'
  ctx.fillRect(left, top, w, h)
  ctx.strokeStyle = '#2D9CDB'
  ctx.setLineDash([4, 3])
  ctx.strokeRect(left, top, w, h)
  ctx.setLineDash([])
}

function drawGhosts() {
  const canvasW = ctx!.canvas.clientWidth
  const canvasH = ctx!.canvas.clientHeight
  const visLeft = GUTTER_W
  const visRight = canvasW
  const visTop = RULER_H
  const visBottom = canvasH

  for (const segment of segments.value) {
    const segOffset = segment.startTick
    for (const channel of segment.track.channels) {
      if (channel.number === project.selectedChannel) continue
      const color = CHANNEL_COLORS[channel.number]
      for (const note of channel.notes) {
        const noteLeft = tickToX(segOffset + note.start)
        const noteRight = noteLeft + note.duration * project.zoomX
        const noteTop = pitchToY(note.pitch)
        const noteBottom = noteTop + rowH.value
        if (noteRight < visLeft || noteLeft > visRight || noteBottom < visTop || noteTop > visBottom) {
          continue
        }
        drawNoteRect(note, color, true, 0, segOffset)
      }
    }
  }
}

function drawLoopMarker(h: number) {
  if (!ctx) return
  const segment = segments.value.find((s) => s.loopStart)
  if (!segment) return
  ctx.fillStyle = '#27AE60'
  ctx.fillRect(Math.max(GUTTER_W, tickToX(segment.startTick)), RULER_H, 2, h - RULER_H)
}

function drawCursor(h: number) {
  if (!ctx) return
  const tick = displayedPlaybackTick()
  if (tick < 0 || tick > totalTicks.value) return
  const centerX = Math.round(tickToX(tick))
  if (centerX < GUTTER_W || centerX > ctx.canvas.clientWidth) return

  // Persistent playhead: visible and draggable before play, while paused and
  // during playback. All geometry is centered on a single centerX so the
  // handle, triangle and vertical line are perfectly aligned.
  // The handle lives in the top HANDLE_BAND_H of the ruler; the vertical
  // line extends through the entire canvas.
  ctx.fillStyle = '#2D9CDB'

  // Handle rectangle centered on centerX, full height of handle band.
  const handleW = 9
  const handleH = HANDLE_BAND_H
  ctx.fillRect(centerX - handleW / 2, 0, handleW, handleH)

  // Triangle centered on centerX, sitting on the bottom of the handle band.
  const triH = 6
  ctx.beginPath()
  ctx.moveTo(centerX - handleW / 2, handleH)
  ctx.lineTo(centerX + handleW / 2, handleH)
  ctx.lineTo(centerX, handleH + triH)
  ctx.closePath()
  ctx.fill()

  // Vertical line from the tip of the triangle through the entire canvas.
  ctx.fillRect(centerX, handleH + triH, 1, h - (handleH + triH))
}

function drawGutter(h: number) {
  if (!ctx) return
  ctx.fillStyle = '#18181A'
  ctx.fillRect(0, RULER_H, GUTTER_W, h - RULER_H)
  const firstPitch = clampPitch(yToPitch(h) - 1)
  const lastPitch = clampPitch(yToPitch(RULER_H) + 1)
  const keyHeight = Math.max(1, Math.round(rowH.value))

  // Traditional keyboard silhouette: long white keys first, then shorter
  // black keys overlaid at the grid edge. Every semitone keeps its own lane.
  for (let pitch = firstPitch; pitch <= lastPitch; pitch++) {
    if (isBlackKey(pitch)) continue
    const y = pitchToY(pitch)
    ctx.fillStyle = '#E4E4E7'
    ctx.fillRect(0, y, GUTTER_W - 2, keyHeight)
    if (rowH.value >= 6) {
      ctx.strokeStyle = '#94949B'
      ctx.beginPath(); ctx.moveTo(0, y); ctx.lineTo(GUTTER_W - 2, y); ctx.stroke()
    }
  }
  for (let pitch = firstPitch; pitch <= lastPitch; pitch++) {
    if (!isBlackKey(pitch)) continue
    const y = pitchToY(pitch)
    ctx.fillStyle = '#0C0C0D'
    ctx.fillRect(GUTTER_W - 26, y, 24, keyHeight)
  }

  ctx.font = GRID_FONT
  for (let pitch = firstPitch; pitch <= lastPitch; pitch++) {
    if (pitch % 12 !== 0) continue
    const y = pitchToY(pitch)
    ctx.fillStyle = '#3A3A3E'
    ctx.fillText(pitchName(pitch), 4, y + Math.max(9, rowH.value - 3))
  }
  ctx.strokeStyle = '#3A3A3E'
  ctx.beginPath(); ctx.moveTo(GUTTER_W - 1, RULER_H); ctx.lineTo(GUTTER_W - 1, h); ctx.stroke()
}

function drawRuler(w: number) {
  if (!ctx) return
  ctx.fillStyle = '#18181A'
  ctx.fillRect(0, 0, w, RULER_H)
  ctx.font = GRID_FONT
  const barTicks = 4 * tpb.value
  const startBar = Math.floor(Math.max(0, xToTick(GUTTER_W)) / barTicks)
  const endBar = Math.ceil(xToTick(w) / barTicks) + 1
  const barStep = Math.max(1, Math.ceil(32 / (barTicks * project.zoomX)))
  // Tick marks in the handle band (top part of ruler).
  for (let bar = startBar; bar <= endBar; bar += barStep) {
    const x = tickToX(bar * barTicks)
    if (x < GUTTER_W - 20) continue
    ctx.strokeStyle = '#3A3A3E'
    ctx.beginPath(); ctx.moveTo(x, HANDLE_BAND_H - 4); ctx.lineTo(x, HANDLE_BAND_H); ctx.stroke()
  }
  // Bar numbers in the text band (bottom part of ruler).
  const textY = HANDLE_BAND_H + (RULER_H - HANDLE_BAND_H) / 2 + 3 // vertically centered in text band
  for (let bar = startBar; bar <= endBar; bar += barStep) {
    const x = tickToX(bar * barTicks)
    if (x < GUTTER_W - 20) continue
    ctx.fillStyle = '#94949B'
    ctx.fillText(String(bar + 1), x + 4, textY)
  }
  // Bottom border of the ruler.
  ctx.strokeStyle = '#3A3A3E'
  ctx.beginPath(); ctx.moveTo(0, RULER_H - 1); ctx.lineTo(w, RULER_H - 1); ctx.stroke()
}

// --- editing gestures -------------------------------------------------------

type Gesture =
  | { kind: 'seek' }
  | { kind: 'draw'; note: NoteEvent }
  | { kind: 'move'; note: NoteEvent; startTick: number; startPitch: number }
  | { kind: 'resize'; note: NoteEvent }
  | { kind: 'marquee'; x1: number; y1: number; x2: number; y2: number; additive: boolean }
  | { kind: 'move-selection'; lastTick: number; lastPitch: number }
  | null

let gesture: Gesture = null
const tool = ref<'pencil' | 'select'>('pencil')

function hitNote(x: number, y: number): { note: NoteEvent; resize: boolean } | null {
  const channel = activeChannel.value
  if (!channel) return null
  for (let i = channel.notes.length - 1; i >= 0; i--) {
    const note = channel.notes[i]
    const nx = tickToX(note.start)
    const nw = note.duration * project.zoomX
    const ny = pitchToY(note.pitch)
    if (y >= ny && y < ny + rowH.value && x >= nx && x < nx + nw) {
      return { note, resize: x >= nx + nw - RESIZE_PX }
    }
  }
  return null
}

function seekFromPointer(event: PointerEvent) {
  const { x } = localPoint(event)
  const tick = snapFloor(xToTick(x))
  const base = project.songView
    ? 0
    : arrangement.value.find((s) => s.track.name === track.value.name)?.startTick ?? 0
  ensureGridEnd(base + tick)
  emit('seek', Math.max(0, base + tick))
  scheduleDraw()
}

function onPointerDown(event: PointerEvent) {
  if (event.button !== 0) return
  const { x, y } = localPoint(event)
  // Ruler drag: continuous seek before/during playback, including paused WAV.
  if (y < RULER_H && x >= GUTTER_W) {
    ;(event.target as Element).setPointerCapture(event.pointerId)
    gesture = { kind: 'seek' }
    seekFromPointer(event)
    return
  }
  if (x < GUTTER_W || y < RULER_H || project.songView) return
  const channel = activeChannel.value
  if (!channel) return
  ;(event.target as Element).setPointerCapture(event.pointerId)

  const additive = event.ctrlKey || event.metaKey || event.shiftKey
  const hit = hitNote(x, y)

  // Select tool (or Shift in pencil mode): marquee, selection and group move.
  if (tool.value === 'select' || event.shiftKey) {
    if (hit) {
      const ref = { channel: channel.number, start: hit.note.start, pitch: hit.note.pitch }
      if (!project.isSelected(channel.number, hit.note)) project.toggleSelectNote(ref, additive)
      project.checkpoint()
      gesture = { kind: 'move-selection', lastTick: xToTick(x), lastPitch: yToPitch(y) }
    } else {
      gesture = { kind: 'marquee', x1: x, y1: y, x2: x, y2: y, additive }
      if (!additive) project.clearSelection()
    }
    return
  }

  project.checkpoint()
  if (hit) {
    gesture = hit.resize
      ? { kind: 'resize', note: hit.note }
      : { kind: 'move', note: hit.note, startTick: xToTick(x) - hit.note.start, startPitch: hit.note.pitch }
    return
  }

  // Empty grid: draw a new note with the snap length.
  const note: NoteEvent = {
    pitch: clampPitch(yToPitch(y)),
    start: snapFloor(xToTick(x)),
    duration: snapTicks.value,
  }
  channel.notes = addNote(channel.notes, note)
  gesture = { kind: 'draw', note }
}

function onPointerMove(event: PointerEvent) {
  const { x, y } = localPoint(event)
  project.editCursorTick = Math.max(0, snapFloor(xToTick(x)))
  if (gesture?.kind === 'seek') {
    seekFromPointer(event)
    return
  }
  if (project.songView) {
    canvas.value!.style.cursor = y < RULER_H ? 'ew-resize' : 'default'
    return
  }
  if (!gesture) {
    const hit = x >= GUTTER_W && y >= RULER_H ? hitNote(x, y) : null
    canvas.value!.style.cursor = y < RULER_H && x >= GUTTER_W
      ? 'ew-resize'
      : tool.value === 'select'
        ? 'default'
        : hit ? (hit.resize ? 'ew-resize' : 'move') : 'crosshair'
    return
  }
  const channel = activeChannel.value
  if (!channel) return

  if (gesture.kind === 'marquee') {
    gesture.x2 = x
    gesture.y2 = y
    updateMarqueeSelection()
    scheduleDraw()
    return
  }
  if (gesture.kind === 'move-selection') {
    const tick = xToTick(x)
    const pitch = yToPitch(y)
    const deltaTick = snapFloor(tick) - snapFloor(gesture.lastTick)
    const deltaPitch = pitch - gesture.lastPitch
    if (deltaTick !== 0 || deltaPitch !== 0) {
      project.moveSelection(deltaTick, deltaPitch)
      gesture.lastTick = tick
      gesture.lastPitch = pitch
    }
    return
  }

  if (gesture.kind === 'move') {
    const start = Math.max(0, snapFloor(xToTick(x) - gesture.startTick))
    const pitch = clampPitch(yToPitch(y))
    channel.notes = moveNote(channel.notes, gesture.note, start, pitch)
    gesture.note = channel.notes.find((n) => n.start === start && n.pitch === pitch) ?? gesture.note
  } else {
    const note = gesture.note
    const end = Math.max(note.start + 1, snapFloor(xToTick(x)) + snapTicks.value)
    const duration = Math.max(1, end - note.start)
    channel.notes = resizeNote(channel.notes, note, duration)
    gesture.note = channel.notes.find((n) => n.start === note.start && n.pitch === note.pitch) ?? note
  }
}

/** Recomputes which notes fall inside the marquee rectangle (all channels
 * of the active track, so regions can be copied across channels). */
function updateMarqueeSelection() {
  if (gesture?.kind !== 'marquee') return
  const { x1, y1, x2, y2, additive } = gesture
  const tickA = Math.min(xToTick(x1), xToTick(x2))
  const tickB = Math.max(xToTick(x1), xToTick(x2))
  const pitchA = Math.min(yToPitch(y1), yToPitch(y2))
  const pitchB = Math.max(yToPitch(y1), yToPitch(y2))
  const refs: Array<{ channel: number; start: number; pitch: number }> = []
  for (const channel of track.value.channels) {
    for (const note of channel.notes) {
      const inside =
        note.start < tickB && note.start + note.duration > tickA &&
        note.pitch >= pitchA && note.pitch <= pitchB
      if (inside) refs.push({ channel: channel.number, start: note.start, pitch: note.pitch })
    }
  }
  project.selectNotes(refs, additive)
}

function onPointerUp() {
  if (!gesture) return
  const wasSeek = gesture.kind === 'seek'
  const wasMarquee = gesture.kind === 'marquee'
  gesture = null
  if (!wasSeek) {
    const channel = activeChannel.value
    if (channel) channel.notes = [...channel.notes]
    if (!wasMarquee) project.commit()
  }
  scheduleDraw()
}

function chooseTrack(name: string) {
  const leavingOverview = project.songView && name !== SONG_VIEW
  project.selectTrack(name)
  if (leavingOverview) {
    project.zoomX = 12
    rowH.value = DEFAULT_ROW_HEIGHT
    void nextTick(() => {
      resize()
      centerInitialPitch()
    })
  } else if (name === SONG_VIEW) {
    void nextTick(fitSong)
  }
}

function onDoubleClick(event: MouseEvent) {
  if (!project.songView) return
  const { x } = localPoint(event)
  if (x < GUTTER_W) return
  const tick = xToTick(x)
  const segment = segments.value.find((s) => tick >= s.startTick && tick < s.endTick)
  if (segment) chooseTrack(segment.track.name)
}

function onContextMenu(event: MouseEvent) {
  event.preventDefault()
  const { x, y } = localPoint(event)
  const hit = project.songView ? null : hitNote(x, y)
  const channel = activeChannel.value
  if (!hit || !channel) return
  project.checkpoint()
  channel.notes = deleteNote(channel.notes, hit.note)
  project.commit()
}

function localPoint(event: MouseEvent): { x: number; y: number } {
  const rect = canvas.value!.getBoundingClientRect()
  return { x: event.clientX - rect.left, y: event.clientY - rect.top }
}

const maxScrollX = computed(() =>
  Math.max(0, totalTicks.value * project.zoomX - (viewportW.value - GUTTER_W) + 80),
)
const maxScrollY = computed(() =>
  Math.max(0, PITCH_COUNT * rowH.value - (viewportH.value - RULER_H)),
)

function zoomVertical(factor: number, anchorY: number) {
  const previous = rowH.value
  const next = clampRowHeight(previous * factor)
  if (next === previous) return
  // Preserve the exact piano row under the pointer while changing its height.
  const row = (anchorY - RULER_H + scrollY.value) / previous
  rowH.value = next
  scrollY.value = Math.round(row * next - (anchorY - RULER_H))
}

const zoomLabel = computed(() => `${Number(project.zoomX.toFixed(2))} px`)

function zoomHorizontal(factor: number, anchorX = Math.max(GUTTER_W, viewportW.value / 2)) {
  const before = xToTick(anchorX)
  project.zoomX = clampZoomX(project.zoomX * factor)
  const after = xToTick(anchorX)
  scrollX.value += (after - before) * project.zoomX
}

function stepZoom(factor: number) {
  zoomHorizontal(factor)
  clampScroll()
  scheduleDraw()
}

function resetZoom() {
  zoomHorizontal(DEFAULT_ZOOM_X / project.zoomX)
  zoomVertical(DEFAULT_ROW_HEIGHT / rowH.value, RULER_H + (viewportH.value - RULER_H) / 2)
  clampScroll()
  scheduleDraw()
}

// Normalize wheel delta to pixels. Browsers report in pixels (DOM_DELTA_PIXEL=0),
// lines (DOM_DELTA_LINE=1), or pages (DOM_DELTA_PAGE=2). A typical line is ~40px.
const LINE_HEIGHT_PX = 40
const PAGE_HEIGHT_PX = 400
function normalizeWheelDelta(delta: number, deltaMode: number): number {
  if (deltaMode === 0) return delta // DOM_DELTA_PIXEL
  if (deltaMode === 1) return delta * LINE_HEIGHT_PX // DOM_DELTA_LINE
  if (deltaMode === 2) return delta * PAGE_HEIGHT_PX // DOM_DELTA_PAGE
  return delta
}

function onWheel(event: WheelEvent) {
  event.preventDefault()
  const point = localPoint(event)
  const deltaX = normalizeWheelDelta(event.deltaX, event.deltaMode)
  const deltaY = normalizeWheelDelta(event.deltaY, event.deltaMode)

  if (event.ctrlKey || event.metaKey) {
    zoomHorizontal(event.deltaY < 0 ? 1.2 : 1 / 1.2, point.x)
  } else if (event.altKey) {
    zoomVertical(event.deltaY < 0 ? 1.2 : 1 / 1.2, point.y)
  } else if (event.shiftKey || point.y < RULER_H) {
    // Horizontal scroll: use the dominant axis (many browsers map shift+wheel
    // to horizontal by setting deltaX, but some set deltaY). Pick the larger
    // absolute value to avoid double-scrolling.
    const h = Math.abs(deltaX) >= Math.abs(deltaY) ? deltaX : deltaY
    scrollX.value += h
  } else {
    scrollY.value += deltaY
    scrollX.value += deltaX
  }
  clampScroll()
  scheduleDraw()
}

function clampScroll() {
  const el = canvas.value
  if (!el) return
  ensureGridEnd()
  // Keep fractional scroll positions for smooth trackpad scrolling.
  // Rounding only happens when converting to canvas coordinates in draw().
  scrollX.value = Math.max(0, Math.min(scrollX.value, maxScrollX.value))
  scrollY.value = Math.max(0, Math.min(scrollY.value, maxScrollY.value))
}

function scrollOctave(direction: number) {
  scrollY.value += direction * 12 * rowH.value
  clampScroll()
  scheduleDraw()
}

function onVerticalScroll(event: Event) {
  scrollY.value = Number((event.target as HTMLInputElement).value)
  clampScroll()
  scheduleDraw()
}

function onHorizontalScroll(event: Event) {
  scrollX.value = Number((event.target as HTMLInputElement).value)
  clampScroll()
  scheduleDraw()
}

function scrollPage(direction: number) {
  scrollX.value += direction * Math.max(80, (viewportW.value - GUTTER_W) * 0.75)
  clampScroll()
  scheduleDraw()
}

/** Fits the complete arrangement horizontally and all 112 notes vertically. */
function fitSong() {
  const el = canvas.value
  if (!el) return
  const length = Math.max(1, arrangementTicks.value)
  project.zoomX = clampZoomX((el.clientWidth - GUTTER_W - 24) / length)
  rowH.value = clampRowHeight(Math.floor((el.clientHeight - RULER_H) / PITCH_COUNT))
  scrollX.value = 0
  scrollY.value = 0
  clampScroll()
  scheduleDraw()
}

function centerInitialPitch() {
  scrollX.value = 0
  // Place C5 at y=200; the scrollbar and octave buttons expose C0..D#9.
  scrollY.value = RULER_H + (PITCH_COUNT - 1 - 60) * rowH.value - 200
  clampScroll()
  scheduleDraw()
}

function scrollToTick(tick: number) {
  const el = canvas.value
  if (!el) return
  ensureGridEnd(tick)
  const x = tickToX(tick)
  if (x < GUTTER_W + 40 || x > el.clientWidth - 80) {
    scrollX.value = Math.max(0, tick * project.zoomX - (el.clientWidth - GUTTER_W) / 2)
    clampScroll()
  }
}

// --- lifecycle --------------------------------------------------------------

function resize() {
  const el = canvas.value
  if (!el) return
  dpr = window.devicePixelRatio || 1
  el.width = Math.max(1, Math.round(el.clientWidth * dpr))
  el.height = Math.max(1, Math.round(el.clientHeight * dpr))
  viewportH.value = el.clientHeight
  viewportW.value = el.clientWidth
  ctx = el.getContext('2d')
  ctx?.setTransform(dpr, 0, 0, dpr, 0, 0)
  clampScroll()
  scheduleDraw()
}

let cursorRaf = 0
function animateCursor() {
  if (project.playing && gesture?.kind !== 'seek') {
    scrollToTick(displayedPlaybackTick())
    scheduleDraw()
  }
  cursorRaf = requestAnimationFrame(animateCursor)
}

onMounted(() => {
  resize()
  observer = new ResizeObserver(resize)
  if (wrap.value) observer.observe(wrap.value)
  centerInitialPitch()
  // Canvas does not participate in CSS font loading; redraw once the embedded
  // technical font is ready so ruler labels never retain fallback metrics.
  void document.fonts.load(GRID_FONT).then(scheduleDraw)
  cursorRaf = requestAnimationFrame(animateCursor)
  watch(
    () => [project.document, project.selectedChannel, project.trackName, project.songView, project.zoomX, project.snapDiv, project.selection],
    scheduleDraw,
    { deep: true },
  )
  watch(
    () => project.loadRevision,
    async () => {
      virtualEndTick.value = 0
      await nextTick()
      resize()
      if (project.songView) fitSong()
      else centerInitialPitch()
    },
  )
})

onBeforeUnmount(() => {
  observer?.disconnect()
  cancelAnimationFrame(cursorRaf)
})

// S4.9 — drag-and-drop a .ymgl file onto the roll to import it.
async function onDrop(event: DragEvent) {
  event.preventDefault()
  const file = event.dataTransfer?.files?.[0]
  if (!file || !file.name.endsWith('.ymgl')) return
  if (project.dirty && !confirm('Discard unsaved changes?')) return
  project.importText(await file.text())
}

function addTrack() {
  const name = prompt('Track name:', `track${project.document.tracks.length + 1}`)
  if (!name || project.document.tracks.some((t) => t.name === name)) return
  project.edit((doc) => {
    doc.tracks.push({
      name,
      lengthTicks: 4 * doc.metadata.ticksPerBeat * 4,
      channels: [{ number: project.selectedChannel, instrument: doc.instruments[0]?.name ?? 'lead', notes: [] }],
    })
    doc.play.push({ kind: 'run', track: name })
  })
  chooseTrack(name)
}
</script>

<template>
  <div class="panel roll">
    <div class="roll-toolbar">
      <select
        :value="project.songView ? SONG_VIEW : project.trackName"
        title="Song shows every track in play order; double-click a section to edit it"
        @change="chooseTrack(($event.target as HTMLSelectElement).value)"
      >
        <option :value="SONG_VIEW">Song — all tracks</option>
        <option v-for="t in project.document.tracks" :key="t.name" :value="t.name">{{ t.name }}</option>
      </select>
      <button title="Add track" @click="addTrack">+ track</button>
      <button class="tool labeled" title="Fit the whole arrangement and the full C0–D#9 keyboard" @click="fitSong"><AppIcon name="fit" /> Fit</button>
      <div class="zoom-controls" role="group" aria-label="Timeline zoom">
        <button class="tool" :disabled="project.zoomX <= MIN_ZOOM_X" title="Zoom out" aria-label="Zoom out" @click="stepZoom(1 / 1.25)"><AppIcon name="zoom-out" /></button>
        <span class="zoom-readout mono" title="Pixels per tick">{{ zoomLabel }}</span>
        <button class="tool" :disabled="project.zoomX >= MAX_ZOOM_X" title="Zoom in" aria-label="Zoom in" @click="stepZoom(1.25)"><AppIcon name="zoom-in" /></button>
        <button class="tool reset-zoom" title="Reset to 12 px/tick and 16 px lanes" aria-label="Reset zoom" @click="resetZoom">1:1</button>
      </div>
      <span class="sep" />
      <button class="tool" :class="{ on: tool === 'pencil' }" :disabled="project.songView" title="Pencil (draw/move/resize)" aria-label="Pencil tool" @click="tool = 'pencil'"><AppIcon name="pencil" /></button>
      <button class="tool" :class="{ on: tool === 'select' }" :disabled="project.songView" title="Select (marquee, group move; Shift works in pencil too)" aria-label="Selection tool" @click="tool = 'select'"><AppIcon name="select" /></button>
      <span v-if="project.selection.length" class="dim sel-count">{{ project.selection.length }} selected</span>
      <span class="sep" />
      <label class="dim">CH</label>
      <select v-model.number="project.selectedChannel">
        <option v-for="ch in [1, 2, 3, 4, 5, 6]" :key="ch" :value="ch">{{ ch }}</option>
      </select>
      <span class="sep" />
      <label class="dim">snap</label>
      <select v-model.number="project.snapDiv">
        <option :value="1">1 beat</option>
        <option :value="2">1/2</option>
        <option :value="4">1/4</option>
        <option :value="8">1/8</option>
        <option :value="16">1/16</option>
      </select>
    </div>
    <div ref="wrap" class="canvas-wrap">
      <div class="canvas-stack">
        <canvas
          ref="canvas"
          class="grid"
          :title="project.songView ? 'All tracks · double-click a section to edit · drag ruler to seek · wheel/Shift: scroll · Ctrl/Alt+wheel: zoom' : 'Drag: draw/move · edge: resize · right-click: delete · drag ruler to seek · wheel/Shift: scroll · Ctrl/Alt+wheel: zoom'"
          @pointerdown="onPointerDown"
          @pointermove="onPointerMove"
          @pointerup="onPointerUp"
          @pointercancel="onPointerUp"
          @dblclick="onDoubleClick"
          @contextmenu="onContextMenu"
          @wheel="onWheel"
          @dragover.prevent
          @drop="onDrop"
        />
        <div class="horizontal-nav">
          <button title="Scroll one page left" aria-label="Scroll one page left" @click="scrollPage(-1)"><AppIcon name="previous" /></button>
          <input
            class="horizontal-scroll"
            type="range"
            min="0"
            step="1"
            :max="maxScrollX"
            :value="scrollX"
            aria-label="Piano roll horizontal scroll"
            @input="onHorizontalScroll"
          />
          <button title="Scroll one page right" aria-label="Scroll one page right" @click="scrollPage(1)"><AppIcon name="next" /></button>
        </div>
      </div>
      <div class="vertical-nav" title="Full YM2612 keyboard: C0–D#9 (112 notes)">
        <button title="Up one octave" aria-label="Up one octave" @click="scrollOctave(-1)"><AppIcon name="up" /></button>
        <input
          class="vertical-scroll"
          type="range"
          orient="vertical"
          min="0"
          step="1"
          :max="maxScrollY"
          :value="scrollY"
          aria-label="Piano keyboard vertical scroll, C0 to D sharp 9"
          @input="onVerticalScroll"
        />
        <button title="Down one octave" aria-label="Down one octave" @click="scrollOctave(1)"><AppIcon name="down" /></button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.roll { min-width: 0; overflow: hidden; }
.roll-toolbar {
  min-height: 28px;
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 4px 8px;
  flex-wrap: wrap;
  border-bottom: 1px solid var(--border);
  font-size: 12px;
}
.roll-toolbar select { min-height: 24px; height: 24px; }
.sep { width: 4px; }
.tool { width: 24px; min-height: 24px; height: 24px; display: inline-grid; place-items: center; padding: 0; }
.tool.labeled { width: auto; display: inline-flex; align-items: center; gap: 4px; padding: 0 4px; }
.tool.on { color: var(--ink-inverse); background: var(--accent); border-color: var(--accent); }
.zoom-controls { display: flex; align-items: center; }
.zoom-controls .tool { border-right-width: 1px; }
.zoom-readout { min-width: 48px; height: 24px; display: inline-flex; align-items: center; justify-content: center; color: var(--text-dim); background: var(--bg-void); border-top: 1px solid var(--border); border-bottom: 1px solid var(--border); font-size: 10px; }
.reset-zoom { width: 36px; font-family: var(--font-mono); font-size: 10px; }
.sel-count { color: var(--accent); font-size: 10px; line-height: 12px; text-transform: uppercase; }
.canvas-wrap { flex: 1; min-height: 0; display: flex; background: var(--bg-void); }
.canvas-stack { flex: 1; min-width: 0; min-height: 0; display: flex; flex-direction: column; }
.grid { flex: 1; width: 100%; min-width: 0; min-height: 0; display: block; cursor: crosshair; touch-action: none; }
.horizontal-nav { height: 20px; display: flex; align-items: center; border-top: 1px solid var(--border); background: var(--bg-panel); }
.horizontal-nav button, .vertical-nav button { width: 20px; min-height: 20px; height: 20px; display: grid; place-items: center; border: 0; padding: 0; }
.horizontal-scroll { flex: 1; min-width: 0; height: 16px; margin: 0; cursor: ew-resize; }
.vertical-nav { width: 20px; display: flex; flex-direction: column; align-items: center; padding: 0; border-left: 1px solid var(--border); background: var(--bg-panel); }
.vertical-scroll { flex: 1; min-height: 0; width: 16px; margin: 0; writing-mode: vertical-lr; direction: ltr; cursor: ns-resize; }
</style>
