import { defineStore } from 'pinia'
import { api, ApiRequestError } from '../api/client'
import { parseYmgl, serializeYmgl } from '../model/ymgl'
import { addNote, clampAround, deleteNote } from '../model/edit'
import { emptyProject, findTrack, type NoteEvent, type Project, type Track } from '../model/types'
import { SONG_VIEW } from '../model/song'
import { clampZoomX } from '../model/viewport'

export interface NoteRef {
  channel: number
  start: number
  pitch: number
}

export interface Toast {
  id: number
  kind: 'info' | 'success' | 'error'
  message: string
}

const UNDO_LIMIT = 100
const AUTOSAVE_MS = 800

export type UiState = {
  zoomX: number
  snapDiv: number
  selectedChannel: number
  trackName: string
  /** Chronological all-tracks overview; notes remain stored per track. */
  songView?: boolean
}

export const useProjectStore = defineStore('project', {
  state: () => ({
    /** Server-side project name; empty means never saved. */
    name: '',
    document: emptyProject() as Project,
    trackName: 'main',
    songView: false,
    /** Changes only when a whole document is loaded/imported. */
    loadRevision: 0,
    selectedChannel: 1,
    mute: [] as number[],
    solo: [] as number[],
    snapDiv: 4, // 1/4 beat grid by default
    zoomX: 12, // pixels per tick
    dirty: false,
    saving: '' as string,
    undoStack: [] as string[],
    redoStack: [] as string[],
    playing: false,
    playbackTick: 0,
    editingInstrument: '',
    lastEditKey: '',
    lastEditTime: 0,
    selection: [] as NoteRef[],
    clipboard: null as { channel: number; notes: NoteEvent[] } | null,
    editCursorTick: 0,
    toasts: [] as Toast[],
    compileErrors: [] as Array<{ line: number; col: number; code: string; message: string }>,
    errorChannels: [] as number[],
    autosaveTimer: undefined as ReturnType<typeof setTimeout> | undefined,
  }),

  getters: {
    activeTrack(state): Track {
      return findTrack(state.document, state.trackName) ?? state.document.tracks[0]
    },
    serialized(state): string {
      return serializeYmgl(state.document)
    },
    previewSource(state): string {
      return serializeYmgl(state.document, {
        mute: new Set(state.mute),
        solo: new Set(state.solo),
      })
    },
    uiState(state): UiState {
      return {
        zoomX: state.zoomX,
        snapDiv: state.snapDiv,
        selectedChannel: state.selectedChannel,
        trackName: state.trackName,
        songView: state.songView,
      }
    },
  },

  actions: {
    /** Pushes an undo snapshot. Call before a mutation or gesture. */
    checkpoint() {
      this.undoStack.push(JSON.stringify(this.document))
      if (this.undoStack.length > UNDO_LIMIT) this.undoStack.shift()
      this.redoStack = []
    },
    /** Marks the document changed and schedules autosave. */
    commit() {
      this.dirty = true
      this.scheduleAutosave()
    },
    edit(mutator: (doc: Project) => void) {
      this.checkpoint()
      mutator(this.document)
      this.commit()
    },
    /** Like edit(), but coalesces rapid changes to the same control (e.g.
     * slider drags) into a single undo step within an 800 ms window. */
    editTagged(key: string, mutator: (doc: Project) => void) {
      const now = Date.now()
      if (key !== this.lastEditKey || now - this.lastEditTime > 800) this.checkpoint()
      this.lastEditKey = key
      this.lastEditTime = now
      mutator(this.document)
      this.commit()
    },
    openInstrumentEditor(name: string) {
      this.editingInstrument = name
    },
    closeInstrumentEditor() {
      this.editingInstrument = ''
    },
    undo() {
      const previous = this.undoStack.pop()
      if (!previous) return
      this.redoStack.push(JSON.stringify(this.document))
      this.document = JSON.parse(previous)
      this.commit()
    },
    redo() {
      const next = this.redoStack.pop()
      if (!next) return
      this.undoStack.push(JSON.stringify(this.document))
      this.document = JSON.parse(next)
      this.commit()
    },

    selectTrack(name: string) {
      if (name === SONG_VIEW) {
        this.songView = true
        this.selection = []
        return
      }
      if (findTrack(this.document, name)) {
        this.trackName = name
        this.songView = false
      }
    },
    toggleMute(channel: number) {
      this.mute = this.mute.includes(channel) ? this.mute.filter((c) => c !== channel) : [...this.mute, channel]
    },
    toggleSolo(channel: number) {
      this.solo = this.solo.includes(channel) ? this.solo.filter((c) => c !== channel) : [...this.solo, channel]
    },

    // --- toasts + compile errors (S4.1) --------------------------------------

    toast(message: string, kind: Toast['kind'] = 'info') {
      const id = Date.now() + Math.random()
      this.toasts.push({ id, kind, message })
      setTimeout(() => {
        this.toasts = this.toasts.filter((t) => t.id !== id)
      }, 5000)
    },
    dismissToast(id: number) {
      this.toasts = this.toasts.filter((t) => t.id !== id)
    },

    /** Records compiler diagnostics and maps them to the offending channels
     * by inspecting the serialized .ymgl lines (chN { ... } per line). */
    setCompileErrors(errors: Array<{ line: number; col: number; code: string; message: string }>) {
      this.compileErrors = errors
      const lines = this.serialized.split('\n')
      const channels = new Set<number>()
      for (const err of errors) {
        const text = lines[err.line - 1] ?? ''
        const match = /^ch([1-6])\b/.exec(text.trimStart())
        if (match) channels.add(Number(match[1]))
      }
      this.errorChannels = [...channels]
      if (errors.length) this.toast(errors[0].message + (errors.length > 1 ? ` (+${errors.length - 1})` : ''), 'error')
    },

    // --- selection (S4.3) ---------------------------------------------------

    isSelected(channel: number, note: NoteEvent): boolean {
      return this.selection.some((r) => r.channel === channel && r.start === note.start && r.pitch === note.pitch)
    },

    selectNotes(refs: NoteRef[], additive = false) {
      this.selection = additive ? [...this.selection, ...refs] : refs
    },

    toggleSelectNote(ref: NoteRef, additive = false) {
      if (!additive) {
        this.selection = [ref]
        return
      }
      const exists = this.selection.some((r) => r.channel === ref.channel && r.start === ref.start && r.pitch === ref.pitch)
      this.selection = exists
        ? this.selection.filter((r) => !(r.channel === ref.channel && r.start === ref.start && r.pitch === ref.pitch))
        : [...this.selection, ref]
    },

    clearSelection() {
      this.selection = []
    },

    selectAllInChannel() {
      if (this.songView) return
      const channel = this.activeTrack.channels.find((c) => c.number === this.selectedChannel)
      this.selection = (channel?.notes ?? []).map((n) => ({ channel: this.selectedChannel, start: n.start, pitch: n.pitch }))
    },

    /** Resolves the currently selected refs into live note objects. */
    selectedNotes(): Array<{ channel: number; note: NoteEvent }> {
      const out: Array<{ channel: number; note: NoteEvent }> = []
      for (const ref of this.selection) {
        const channel = this.activeTrack.channels.find((c) => c.number === ref.channel)
        const note = channel?.notes.find((n) => n.start === ref.start && n.pitch === ref.pitch)
        if (note) out.push({ channel: ref.channel, note })
      }
      return out
    },

    deleteSelection() {
      if (this.songView) return
      const targets = this.selectedNotes()
      if (!targets.length) return
      this.edit((doc) => {
        const track = doc.tracks.find((t) => t.name === this.trackName)!
        for (const { channel, note } of targets) {
          const ch = track.channels.find((c) => c.number === channel)
          if (ch) ch.notes = deleteNote(ch.notes, note)
        }
      })
      this.clearSelection()
    },

    duplicateSelection() {
      if (this.songView) return
      const targets = this.selectedNotes()
      if (!targets.length) return
      // Duplicate the whole selected block right after its own end,
      // preserving the relative layout (offset = block length + gap).
      const minStart = Math.min(...targets.map((t) => t.note.start))
      const maxEnd = Math.max(...targets.map((t) => t.note.start + t.note.duration))
      this.edit((doc) => {
        const track = doc.tracks.find((t) => t.name === this.trackName)!
        for (const { channel, note } of targets) {
          const ch = track.channels.find((c) => c.number === channel)
          if (!ch) continue
          const start = maxEnd + (note.start - minStart)
          ch.notes = addNote(ch.notes, { ...note, start })
        }
      })
    },

    copySelection() {
      const targets = this.selectedNotes()
      if (!targets.length) return
      const base = Math.min(...targets.map((t) => t.note.start))
      this.clipboard = {
        channel: targets[0].channel,
        notes: targets.map((t) => ({ ...t.note, start: t.note.start - base })),
      }
    },

    /** Pastes the clipboard at the edit cursor, into the active channel
     * (cross-channel paste is allowed). */
    pasteSelection() {
      if (this.songView || !this.clipboard) return
      const tick = Math.max(0, this.editCursorTick)
      this.edit((doc) => {
        const track = doc.tracks.find((t) => t.name === this.trackName)!
        let ch = track.channels.find((c) => c.number === this.selectedChannel)
        if (!ch) {
          ch = { number: this.selectedChannel, instrument: doc.instruments[0]?.name ?? 'lead', notes: [] }
          track.channels.push(ch)
        }
        for (const note of this.clipboard!.notes) {
          ch.notes = addNote(ch.notes, { ...note, start: note.start + tick })
        }
      })
    },

    /** Moves a group of selected notes by a uniform tick/pitch delta. */
    moveSelection(deltaTick: number, deltaPitch: number) {
      if (this.songView) return
      const targets = this.selectedNotes()
      if (!targets.length) return
      const track = this.document.tracks.find((t) => t.name === this.trackName)!
      for (const { channel, note } of targets) {
        const ch = track.channels.find((c) => c.number === channel)
        if (!ch) continue
        const start = Math.max(0, note.start + deltaTick)
        const pitch = Math.max(0, Math.min(111, note.pitch + deltaPitch))
        ch.notes = clampAround(ch.notes.filter((n) => n !== note), { ...note, start, pitch })
      }
      // keep the selection aligned with the moved notes
      for (const ref of this.selection) {
        ref.start = Math.max(0, ref.start + deltaTick)
        ref.pitch = Math.max(0, Math.min(111, ref.pitch + deltaPitch))
      }
    },

    applyUi(ui?: Partial<UiState>) {
      if (!ui) return
      if (ui.zoomX) this.zoomX = clampZoomX(ui.zoomX)
      if (ui.snapDiv) this.snapDiv = ui.snapDiv
      if (ui.selectedChannel) this.selectedChannel = ui.selectedChannel
      if (ui.trackName && findTrack(this.document, ui.trackName)) this.trackName = ui.trackName
      if (ui.songView !== undefined) this.songView = ui.songView
    },

    scheduleAutosave() {
      if (this.autosaveTimer) clearTimeout(this.autosaveTimer)
      this.autosaveTimer = setTimeout(() => {
        if (this.dirty && this.name) void this.save()
      }, AUTOSAVE_MS)
    },

    async save(name?: string) {
      const target = name ?? this.name
      if (!target) throw new Error('project has no name')
      this.saving = 'saving…'
      try {
        if (target !== this.name || !this.name) {
          await api.createProject({ name: target, ymgl: this.serialized, ui: this.uiState })
          this.name = target
        } else {
          await api.saveProject(target, this.serialized, this.uiState).catch(async (err) => {
            if (err instanceof ApiRequestError && err.status === 404) {
              await api.createProject({ name: target, ymgl: this.serialized, ui: this.uiState })
            } else {
              throw err
            }
          })
        }
        this.dirty = false
        this.saving = `saved "${target}"`
      } catch (err) {
        this.saving = err instanceof ApiRequestError ? err.message : String(err)
        throw err
      }
    },

    async saveAs(name: string) {
      const previous = this.name
      this.name = '' // force the create path
      try {
        await this.save(name)
      } catch (err) {
        this.name = previous
        throw err
      }
    },

    /** Shared reset after loading a document (open, import, template). */
    loadParsed(doc: Project, name: string, ui?: Partial<UiState>) {
      this.document = doc
      this.name = name
      this.trackName = doc.tracks[0]?.name ?? 'main'
      // Multi-track imports initially show the whole arrangement, not only
      // the first section. Saved UI state can explicitly override this.
      this.songView = doc.tracks.length > 1
      this.applyUi(ui)
      this.undoStack = []
      this.redoStack = []
      this.mute = []
      this.solo = []
      this.selection = []
      this.playing = false
      this.playbackTick = 0
      this.dirty = false
      this.loadRevision++
    },

    async open(name: string) {
      const proj = await api.getProject(name)
      this.loadParsed(parseYmgl(proj.ymgl), name, proj.ui as Partial<UiState>)
      this.saving = `opened "${name}"`
    },

    /** S4.9 — import an arbitrary .ymgl file from disk: parsed client-side,
     * no server round-trip; the document stays unsaved (dirty). */
    importText(text: string) {
      const doc = parseYmgl(text)
      this.loadParsed(doc, '')
      this.dirty = true
      this.saving = 'imported .ymgl (unsaved)'
      return doc
    },

    newProject(template?: Project) {
      this.loadParsed(template ?? emptyProject(), '')
      this.saving = 'new project'
    },
  },
})
