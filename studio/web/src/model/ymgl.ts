// .ymgl parser and serializer, faithful to docs/FORMAT.md section 2 and the
// Go lexer (comments //, escapes \" \\ \n \t \r, optional trailing commas).
// The serializer only needs to be *event-equivalent*: compiling its output
// must yield a .bym identical to the CLI chain for the same document.

import type { FmPreset, FmOperator } from '../api/client'
import { parsePitch, pitchName } from './pitch'
import type { Channel, Instrument, NoteEvent, PlayStep, Project, Track } from './types'

export class YmglError extends Error {
  constructor(
    public line: number,
    public col: number,
    message: string,
  ) {
    super(`${line}:${col}: ${message}`)
  }
}

// ---------------------------------------------------------------------------
// Tokenizer
// ---------------------------------------------------------------------------

type TokKind = 'ident' | 'number' | 'string' | 'punct'

interface Token {
  kind: TokKind
  text: string
  line: number
  col: number
}

export function lexYmgl(src: string): Token[] {
  const tokens: Token[] = []
  let line = 1
  let col = 1
  let i = 0

  const advance = () => {
    if (src[i] === '\n') {
      line++
      col = 1
    } else {
      col++
    }
    i++
  }

  while (i < src.length) {
    const c = src[i]
    const start = { line, col }
    if (c === ' ' || c === '\t' || c === '\r' || c === '\n') {
      advance()
    } else if (c === '/') {
      if (src[i + 1] !== '/') throw new YmglError(line, col, "invalid character '/'")
      while (i < src.length && src[i] !== '\n') advance()
    } else if (c === '{' || c === '}' || c === ':' || c === ',') {
      tokens.push({ kind: 'punct', text: c, ...start })
      advance()
    } else if (c === '"') {
      advance()
      let text = ''
      let closed = false
      while (i < src.length) {
        const ch = src[i]
        if (ch === '"') {
          advance()
          closed = true
          break
        }
        if (ch === '\n') throw new YmglError(start.line, start.col, 'unterminated string')
        if (ch === '\\') {
          advance()
          const esc = src[i]
          if (esc === '"' || esc === '\\') text += esc
          else if (esc === 'n') text += '\n'
          else if (esc === 't') text += '\t'
          else if (esc === 'r') text += '\r'
          else throw new YmglError(line, col, `invalid escape \\${esc}`)
          advance()
        } else {
          text += ch
          advance()
        }
      }
      if (!closed) throw new YmglError(start.line, start.col, 'unterminated string')
      tokens.push({ kind: 'string', text, ...start })
    } else if (/[0-9]/.test(c)) {
      let text = ''
      while (i < src.length && /[0-9]/.test(src[i])) {
        text += src[i]
        advance()
      }
      tokens.push({ kind: 'number', text, ...start })
    } else if (/[A-Za-z_]/.test(c)) {
      let text = ''
      while (i < src.length && /[A-Za-z0-9_]/.test(src[i])) {
        text += src[i]
        advance()
      }
      tokens.push({ kind: 'ident', text, ...start })
    } else {
      throw new YmglError(line, col, `invalid character '${c}'`)
    }
  }
  return tokens
}

// ---------------------------------------------------------------------------
// Parser
// ---------------------------------------------------------------------------

class Parser {
  private pos = 0
  constructor(private tokens: Token[]) {}

  private peek(): Token | undefined {
    return this.tokens[this.pos]
  }

  private next(): Token {
    const tok = this.tokens[this.pos]
    if (!tok) {
      const last = this.tokens[this.tokens.length - 1]
      throw new YmglError(last?.line ?? 1, last?.col ?? 1, 'unexpected end of file')
    }
    this.pos++
    return tok
  }

  private expect(text: string): Token {
    const tok = this.next()
    if (tok.text !== text) throw new YmglError(tok.line, tok.col, `expected '${text}', got '${tok.text}'`)
    return tok
  }

  private comma() {
    if (this.peek()?.text === ',') this.pos++
  }

  private ident(): string {
    const tok = this.next()
    if (tok.kind !== 'ident') throw new YmglError(tok.line, tok.col, `expected identifier, got '${tok.text}'`)
    return tok.text
  }

  private number(): number {
    const tok = this.next()
    if (tok.kind !== 'number') throw new YmglError(tok.line, tok.col, `expected number, got '${tok.text}'`)
    return parseInt(tok.text, 10)
  }

  private string(): string {
    const tok = this.next()
    if (tok.kind !== 'string') throw new YmglError(tok.line, tok.col, `expected string, got '${tok.text}'`)
    return tok.text
  }

  private key(): string {
    // Field keys are identifiers; values follow after ':'.
    const key = this.ident()
    this.expect(':')
    return key
  }

  parseFile(): Project {
    const project: Project = {
      metadata: { title: '', bpm: 120, ticksPerBeat: 4, loop: false },
      instruments: [],
      tracks: [],
      play: [],
    }
    while (this.peek()) {
      const tok = this.next()
      switch (tok.text) {
        case 'metadata':
          this.expect('{')
          this.parseMetadata(project)
          break
        case 'instruments':
          this.expect('{')
          this.parseInstruments(project)
          break
        case 'track': {
          const name = this.ident()
          this.expect('{')
          project.tracks.push(this.parseTrack(name))
          break
        }
        case 'play':
          this.expect('{')
          this.parsePlay(project)
          break
        default:
          throw new YmglError(tok.line, tok.col, `unknown block '${tok.text}'`)
      }
    }
    return project
  }

  private parseMetadata(project: Project) {
    while (this.peek() && this.peek()!.text !== '}') {
      const key = this.key()
      switch (key) {
        case 'title':
          project.metadata.title = this.string()
          break
        case 'bpm':
          project.metadata.bpm = this.number()
          break
        case 'ticks_per_beat':
          project.metadata.ticksPerBeat = this.number()
          break
        case 'loop':
          project.metadata.loop = this.ident() === 'true'
          break
        default:
          throw new YmglError(this.peek()!.line, this.peek()!.col, `unknown metadata field '${key}'`)
      }
      this.comma()
    }
    this.expect('}')
  }

  private parseInstruments(project: Project) {
    while (this.peek() && this.peek()!.text !== '}') {
      const name = this.ident()
      this.expect(':')
      this.expect('{')
      const instrument: Instrument = { name }
      const preset: Partial<FmPreset> = { ops: undefined }
      const ops: FmOperator[] = []
      while (this.peek() && this.peek()!.text !== '}') {
        const key = this.key()
        if (key === 'style') {
          instrument.style = this.string()
        } else if (/^op[1-4]$/.test(key)) {
          this.expect('{')
          ops.push(this.parseOperator())
          this.expect('}')
        } else {
          const value = this.number()
          switch (key) {
            case 'algo': preset.algo = value; break
            case 'fb': preset.fb = value; break
            case 'pan': preset.pan = value; break
            case 'ams': preset.ams = value; break
            case 'pms': preset.pms = value; break
            default:
              throw new YmglError(this.peek()!.line, this.peek()!.col, `unknown instrument field '${key}'`)
          }
        }
        this.comma()
      }
      this.expect('}')
      this.comma()
      if (ops.length > 0) {
        if (ops.length !== 4) throw new YmglError(1, 1, `instrument '${name}' needs op1..op4`)
        instrument.preset = {
          algo: preset.algo ?? 0,
          fb: preset.fb ?? 0,
          pan: preset.pan ?? 3,
          ams: preset.ams ?? 0,
          pms: preset.pms ?? 0,
          ops: ops as FmPreset['ops'],
        }
      }
      project.instruments.push(instrument)
    }
    this.expect('}')
  }

  private parseOperator(): FmOperator {
    const op: Record<string, number> = {}
    while (this.peek() && this.peek()!.text !== '}') {
      const key = this.key()
      op[key] = this.number()
      this.comma()
    }
    return {
      dt: op.dt ?? 0, mul: op.mul ?? 0, tl: op.tl ?? 0, ar: op.ar ?? 0,
      d1r: op.d1r ?? 0, d2r: op.d2r ?? 0, sl: op.sl ?? 0, rr: op.rr ?? 0, ssg: op.ssg ?? 0,
    }
  }

  private parseTrack(name: string): Track {
    const track: Track = { name, channels: [], lengthTicks: 0 }
    while (this.peek() && this.peek()!.text !== '}') {
      const chName = this.ident()
      const match = /^ch([1-6])$/.exec(chName)
      if (!match) throw new YmglError(this.peek()!.line, this.peek()!.col, `expected channel, got '${chName}'`)
      this.expect('{')
      const channel: Channel = { number: parseInt(match[1], 10), instrument: '', notes: [] }
      while (this.peek() && this.peek()!.text !== '}') {
        const key = this.key()
        if (key === 'instrument') channel.instrument = this.ident()
        else if (key === 'notes') {
          const parsed = parseTimeline(this.string())
          channel.notes = parsed.notes
          track.lengthTicks = Math.max(track.lengthTicks, parsed.length)
        } else {
          throw new YmglError(this.peek()!.line, this.peek()!.col, `unknown channel field '${key}'`)
        }
        this.comma()
      }
      this.expect('}')
      track.channels.push(channel)
    }
    this.expect('}')
    return track
  }

  private parsePlay(project: Project) {
    while (this.peek() && this.peek()!.text !== '}') {
      const key = this.key()
      if (key !== 'run' && key !== 'loop') {
        throw new YmglError(this.peek()!.line, this.peek()!.col, `expected run or loop, got '${key}'`)
      }
      project.play.push({ kind: key, track: this.ident() } as PlayStep)
      this.comma()
    }
    this.expect('}')
  }
}

export function parseYmgl(src: string): Project {
  return new Parser(lexYmgl(src)).parseFile()
}

// ---------------------------------------------------------------------------
// Timelines: events <-> token strings
// ---------------------------------------------------------------------------

export function parseTimeline(src: string): { notes: NoteEvent[]; length: number } {
  const notes: NoteEvent[] = []
  let tick = 0
  let current: NoteEvent | null = null

  // Match Go strings.Fields(strings.ReplaceAll(text, "|", " ")): bars do
  // not need surrounding spaces and escaped newlines are valid whitespace.
  for (const field of src.replaceAll('|', ' ').split(/\s+/)) {
    if (field === '') continue
    if (field === '-') {
      if (current) current.duration++
    } else if (field === '.') {
      current = null
    } else {
      const pitch = parsePitch(field)
      if (pitch === null) throw new YmglError(1, 1, `invalid timeline token '${field}'`)
      current = { pitch, start: tick, duration: 1 }
      notes.push(current)
    }
    tick++
  }
  return { notes, length: tick }
}

export function serializeTimeline(notes: NoteEvent[], lengthTicks: number, ticksPerBeat: number): string {
  const length = Math.max(lengthTicks, ...notes.map((n) => n.start + n.duration), 0)
  if (length === 0) return ''

  // O(ticks + notes): precompute per-tick cell kinds once (start / hold /
  // rest) instead of scanning the note list for every tick (S4.5).
  const starts = new Map<number, NoteEvent>()
  const holds = new Uint8Array(length)
  for (const n of notes) {
    starts.set(n.start, n)
    const end = Math.min(length, n.start + n.duration)
    for (let tick = Math.max(0, n.start + 1); tick < end; tick++) holds[tick] = 1
  }

  const barTicks = 4 * ticksPerBeat
  const tokens: string[] = []
  for (let tick = 0; tick < length; tick++) {
    if (barTicks > 0 && tick > 0 && tick % barTicks === 0) tokens.push('|')
    const note = starts.get(tick)
    if (note) tokens.push(pitchName(note.pitch))
    else if (holds[tick]) tokens.push('-')
    else tokens.push('.')
  }
  return tokens.join(' ')
}

// ---------------------------------------------------------------------------
// Serializer
// ---------------------------------------------------------------------------

function quote(text: string): string {
  return '"' + text.replace(/\\/g, '\\\\').replace(/"/g, '\\"').replace(/\n/g, '\\n') + '"'
}

function serializeInstrument(instrument: Instrument): string[] {
  if (instrument.preset) {
    const p = instrument.preset
    const lines = [
      `  ${instrument.name}: {`,
      `    algo: ${p.algo}, fb: ${p.fb}, pan: ${p.pan}, ams: ${p.ams}, pms: ${p.pms},`,
    ]
    p.ops.forEach((op, i) => {
      const body = `dt: ${op.dt}, mul: ${op.mul}, tl: ${op.tl}, ar: ${op.ar}, d1r: ${op.d1r}, d2r: ${op.d2r}, sl: ${op.sl}, rr: ${op.rr}, ssg: ${op.ssg}`
      lines.push(`    op${i + 1}: { ${body} }${i < 3 ? ',' : ''}`)
    })
    lines.push('  }')
    return lines
  }
  return [`  ${instrument.name}: { style: ${quote(instrument.style ?? 'bright_lead')} }`]
}

export interface SerializeOptions {
  /** Muted channel numbers (preview only). */
  mute?: Set<number>
  /** When non-empty, only these channels sound (preview only). */
  solo?: Set<number>
}

export function serializeYmgl(project: Project, opts: SerializeOptions = {}): string {
  const out: string[] = []
  const meta = project.metadata
  out.push('metadata {')
  out.push(`  title: ${quote(meta.title)}`)
  out.push(`  bpm: ${meta.bpm}`)
  out.push(`  ticks_per_beat: ${meta.ticksPerBeat}`)
  out.push(`  loop: ${meta.loop}`)
  out.push('}', '')

  out.push('instruments {')
  for (const instrument of project.instruments) out.push(...serializeInstrument(instrument))
  out.push('}', '')

  for (const track of project.tracks) {
    out.push(`track ${track.name} {`)
    const length = Math.max(track.lengthTicks, ...track.channels.map((c) => Math.max(0, ...c.notes.map((n) => n.start + n.duration))), 0)
    for (const channel of [...track.channels].sort((a, b) => a.number - b.number)) {
      const silent =
        (opts.mute?.has(channel.number) ?? false) ||
        (opts.solo !== undefined && opts.solo.size > 0 && !opts.solo.has(channel.number))
      const notes = silent ? [] : channel.notes
      const timeline = serializeTimeline(notes, length, project.metadata.ticksPerBeat)
      out.push(`  ch${channel.number} { instrument: ${channel.instrument}, notes: ${quote(timeline)} }`)
    }
    out.push('}', '')
  }

  out.push('play {')
  for (const step of project.play) out.push(`  ${step.kind}: ${step.track}`)
  out.push('}')
  return out.join('\n') + '\n'
}
