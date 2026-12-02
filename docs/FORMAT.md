# FORMAT — `.ymgl`, `.ymas` and `.bym`

**Document version:** 1.0 (F1 — frozen)
**Format versions:** `format 1` / `.bym` version `1`
**Date:** 2026-11-02

This document is the contract for the three formats of the ecosystem. Any
implementation (`ymglc`, `ymas`, `libbym`, `bymdump`) must follow it.
Incompatible changes require a new format version.

---

## 1. General conventions

- **Text:** UTF-8, no BOM. Accepts `\n` and `\r\n`.
- **Numbers:** decimal (`120`) or hexadecimal (`0x7F`), unsigned.
- **Identifiers:** `[A-Za-z_][A-Za-z0-9_]*`, case-sensitive.
- **Bytecode:** explicit little-endian in every multibyte field.
- **Determinism:** the same input always produces the same bytes.
- **Pipeline:**

```
.ymgl ──► ymglc ──► .ymas ──► ymas ──► .bym ──► libbym
                     ▲                    │
                     └──── bymdump ───────┘
```

`ymglc` **never** emits `.bym` bytes; it emits `.ymas`. `ymas` is the only
implementation of the encoding. `ymglc --bym` calls the assembler in-process.

---

## 2. `.ymgl` — high-level language

### 2.1 Grammar

```ebnf
file          = { block } ;
block         = metadata | instruments | track | play ;

metadata      = "metadata" "{" { meta_attr } "}" ;
meta_attr     = "title" ":" STRING ","
              | "bpm" ":" NUMBER ","
              | "ticks_per_beat" ":" NUMBER ","
              | "loop" ":" BOOL "," ;

instruments   = "instruments" "{" { instrument } "}" ;
instrument    = IDENT ":" "{" ( style | explicit_preset ) "}" ;
style         = "style" ":" STRING "," ;
explicit_preset = "algo" ":" NUMBER ","
                "fb" ":" NUMBER ","
                [ "pan" ":" NUMBER "," ]
                [ "ams" ":" NUMBER "," ]
                [ "pms" ":" NUMBER "," ]
                operator operator operator operator ;
operator      = ( "op1" | "op2" | "op3" | "op4" ) ":" "{"
                "dt" ":" NUMBER "," "mul" ":" NUMBER ","
                "tl" ":" NUMBER "," "ar" ":" NUMBER ","
                "d1r" ":" NUMBER "," "d2r" ":" NUMBER ","
                "sl" ":" NUMBER "," "rr" ":" NUMBER ","
                "ssg" ":" NUMBER "," "}" "," ;

track         = "track" IDENT "{" { channel } "}" ;
channel       = "ch" DIGIT "{" "instrument" ":" IDENT ","
                             "notes" ":" STRING "," "}" ;

play          = "play" "{" { play_stmt } "}" ;
play_stmt     = ( "run" | "loop" ) ":" IDENT ;

BOOL          = "true" | "false" ;
DIGIT         = "1" | "2" | "3" | "4" | "5" | "6" ;
```

Trailing commas are optional. Comments: `//` to the end of the line.

### 2.2 Blocks

| Block | Required | Semantics |
|---|---|---|
| `metadata` | yes, exactly 1 | title, `bpm`, `ticks_per_beat`, `loop` |
| `instruments` | yes, exactly 1 | name → catalog `style` or explicit FM preset |
| `track` | yes, ≥ 1 | set of channels played in parallel |
| `play` | yes, exactly 1 | execution order and loop |

- `bpm`: 1–65535. `ticks_per_beat`: 1–255. `loop`: default `false`.
- `title` is informational; it does not enter the `.bym`.
- `style` is resolved by `ymglc` into an explicit `.preset` (see F6). An unknown
  `style` = compilation error.
- An explicit instrument declares `algo`, `fb` and `op1`–`op4`; `pan` defaults
  to `3` (stereo) and `ams`/`pms` default to `0`. The fields have the same
  ranges and semantics as a `.preset` block in `.ymas`.
- `style` and explicit fields cannot be mixed in the same instrument.

### 2.3 Timeline

Each channel has a timeline string. One token = **1 tick**:

| Token | Semantics |
|---|---|
| `C4`, `C#4`, `Db4` | note-on at the tick; the note lasts until the next channel event |
| `-` | sustain (tie): emits no event, just advances 1 tick |
| `.` | rest: note-off at the tick (silence), and advances 1 tick |
| `\|` | bar line: ignored, does not consume a tick |

- Tokens separated by space/tab. `|` may appear in any position.
- All channels of the same `track` must have the **same number of ticks**
  (bar lines do not count). A difference = `E_TIMELINE_LENGTH` error.
- Valid notes: `C0`–`D#9` (see `docs/NOTES.md`). Out of range = error.
- At the end of a channel's timeline, `ymglc` emits a `rest` to release the last
  note (if any).

### 2.4 `play`

- `run:` plays the track once, in the order it appears. May repeat.
- `loop:` may appear **at most once** and must be the last statement. The loop
  point is the start of the indicated track.
- If `metadata.loop = true` and there is no `loop:`, the loop returns to the
  start of the file.
- If `loop:` is present, the loop flag is enabled even when
  `metadata.loop = false`.
- Missing track = `E_UNKNOWN_TRACK` error.

### 2.5 Example

```yaml
metadata {
  title: "Demo"
  bpm: 140
  ticks_per_beat: 4
  loop: true
}

instruments {
  bass: { style: "heavy_bass" }
  lead: { style: "bright_lead" }
  // An explicit patch does not need the style catalog.
  // All operator fields are mandatory.
  custom: {
    algo: 0, fb: 3, pan: 3,
    op1: { dt: 0, mul: 1, tl: 32, ar: 31, d1r: 8, d2r: 4, sl: 3, rr: 8, ssg: 0 },
    op2: { dt: 0, mul: 2, tl: 24, ar: 31, d1r: 8, d2r: 4, sl: 3, rr: 8, ssg: 0 },
    op3: { dt: 0, mul: 3, tl: 16, ar: 31, d1r: 8, d2r: 4, sl: 3, rr: 8, ssg: 0 },
    op4: { dt: 0, mul: 1, tl:  0, ar: 31, d1r: 8, d2r: 4, sl: 3, rr: 8, ssg: 0 }
  }
}

track main {
  ch1 { instrument: bass, notes: "C2 - - - G1 - - - | A#1 - - - C2 - - -" }
  ch2 { instrument: lead, notes: "C4 . E4 . G4 - - - | F4 . A4 . C5 - - -" }
  ch3 { instrument: custom, notes: "C3 - - - G3 - - - | A#3 - - - C4 - - -" }
}

track drums {
  ch6 { instrument: bass, notes: "C2 . . . C2 . . . | C2 . . . C2 . . ." }
}

play {
  run: main
  loop: drums
}
```

### 2.6 Translation rules to `.ymas`

1. Emit `.format 1`, `.bpm`, `.ticks_per_beat`.
2. `.loop on` if `metadata.loop` or if there is a `loop:`; otherwise
   `.loop off`.
3. `.loop_point` = label of the `loop:` track; if absent, the `.entry`.
4. `.channels` = highest channel used across all tracks.
5. Emit one `.preset` per distinct preset image, in the order of the first
   declaration in the `instruments` block; `style` is expanded and identical
   aliases are deduplicated.
6. Emit the tracks in `play` order. For each track, merge the channels by tick:
   at tick `t`, emit the events of all channels (with `ch`/`ins` when needed)
   and then `wait` to cover the interval until the next event. Ticks without
   events are compressed into a single `wait N`.
7. `ymglc` emits commented, readable `.ymas` (track/channel names in the
   comments).

---

## 3. `.ymas` — YM Assembly

### 3.1 Lexicon

- One instruction or directive per line; `.preset`/`opN` blocks may span
  multiple lines.
- Comments: `;` or `#` to the end of the line. A `#` is a comment when it starts
  a token; in `C#4` it is part of the note.
- Labels: `name:` on its own line, case-sensitive.
- Directives start with `.`; directives and mnemonics are case-insensitive.
- Numbers in decimal or hexadecimal (`0x7F`).
- Notes: `C#4`, `Db4`, `A4` etc. (case-insensitive).
- Commas are optional separators.

File structure:

```
<directives and presets>       ; header section
<labels and instructions>      ; code section
```

No directive or `.preset` may appear after the first instruction.

### 3.2 Directives

| Directive | Required | Semantics |
|---|---|---|
| `.format 1` | yes | must be the first significant line |
| `.bpm N` | yes | 1–65535 |
| `.ticks_per_beat N` | yes | 1–255 |
| `.loop on\|off` | no | default `off` |
| `.loop_point LABEL` | if loop ≠ entry | target of `end`; default = `.entry` |
| `.entry LABEL` | no | start of execution; default = first instruction |
| `.channels N` | no | 1–6; validates the channels used |
| `.preset NAME { ... }` | no | defines an FM preset; IDs in declaration order (0–63) |

Reserved for v0.2: `.include`, `.db`, macros.

### 3.3 Mnemonics

| Mnemonic | Bytes | Consumes time? | Semantics |
|---|---|---|---|
| `ch 1..6` | `0x01`–`0x06` | no | selects the active channel |
| `ins NAME\|ID` | `0x07` + id | no | applies the preset to the active channel |
| `vol 0..127` | `0x08` + v | no | attenuates the active channel's carriers |
| `reg REG, VAL` | `0x0A` + LE16 reg + val | no | raw write to the YM2612 |
| `note NOTE` | `0x10`–`0x7F` | **no** | note-on on the active channel |
| `rest` | `0x00` | **no** | note-off on the active channel |
| `wait 1..126` | `0x81`–`0xFE` | N ticks | advances the clock |
| `end` | `0xFF` | — | end (or loop jump) |

- `note` and `rest` **do not** advance the clock; all duration comes from
  `wait`. This allows emitting events from multiple channels on the same tick.
- `ins` immediately writes all of the preset's registers to the active channel.
- `vol` writes `TL = min(127, preset_TL + attenuation)` to the carriers of the
  active preset's algorithm. Attenuation is **per channel** and persists until
  the next `vol`; a later `ins` reapplies the preset already adding the
  attenuation.
- Per-channel state: active channel, active preset (0–63), attenuation (0–127)
  and current note. `ch` only switches the active channel; the state of the
  other channels remains.
- `reg` uses the YM2612's 16-bit logical space: `0x000`–`0x0FF` = low bank
  (channels 1–3), `0x100`–`0x1FF` = high bank (channels 4–6). The value is the
  register already shifted; the author is responsible for the channel.
- `note` requires `ch` and `ins` to be defined beforehand (`E_NO_CHANNEL`,
  `E_NO_PRESET`).
- `end` must be the last instruction of the file and appear exactly once.

### 3.4 Preset block

```
.preset bass {
  algo 0..7
  fb   0..7
  pan  0..3
  ams  0..3
  pms  0..7
  op1 { dt 0..7, mul 0..15, tl 0..127, ar 0..31,
        d1r 0..31, d2r 0..31, sl 0..15, rr 0..15, ssg 0..15 }
  op2 { ... }
  op3 { ... }
  op4 { ... }
}
```

All fields are mandatory, except `pan` (default `3`), `ams` and `pms` (default
`0`). `op1`–`op4` are mandatory. Duplicate names = error.

### 3.5 Labels and two passes

- Label = `name:` on its own line; points to the offset of the next instruction.
- The first pass computes sizes and offsets; the second emits.
- `.entry` and `.loop_point` must point to a valid instruction offset.
- A label without a following instruction = `E_LABEL_TARGET` error.

### 3.6 Example

```ymas
; hello.ymas — hand-written example
.format 1
.bpm 120
.ticks_per_beat 4
.loop off
.channels 1

.preset lead {
  algo 0
  fb 0
  pan 3
  op1 { dt 0, mul 1, tl 127, ar 31, d1r 0, d2r 0, sl 0, rr 15, ssg 0 }
  op2 { dt 0, mul 1, tl 127, ar 31, d1r 0, d2r 0, sl 0, rr 15, ssg 0 }
  op3 { dt 0, mul 1, tl 127, ar 31, d1r 0, d2r 0, sl 0, rr 15, ssg 0 }
  op4 { dt 0, mul 1, tl   0, ar 31, d1r 0, d2r 0, sl 0, rr 15, ssg 0 }
}

.entry start
start:
  ch 1
  ins lead
  note A4
  wait 4
  rest
  wait 4
  note A4
  wait 4
  end
```

### 3.7 `reg` escape hatch

```ymas
  reg 0x022, 0x08   ; LFO on (low bank, register 0x22)
  reg 0x1B4, 0xC0   ; L+R pan on channel 4 (high bank, register 0xB4)
```

`reg` is advanced: it can break preset and channel invariants. `bymdump`
re-emits `reg` exactly as it came.

---

## 4. `.bym` — bytecode

### 4.1 Header (36 bytes)

| Offset | Size | Field | Rule |
|---|---|---|---|
| 0 | 4 | magic | `"BYM1"` |
| 4 | 1 | version | `1` |
| 5 | 1 | flags | bit 0 = loop; others 0 |
| 6 | 1 | channel_count | 1–6 |
| 7 | 1 | ticks_per_beat | 1–255 |
| 8 | 2 | bpm | LE, 1–65535 |
| 10 | 1 | preset_count | 0–64 |
| 11 | 1 | reserved | 0 |
| 12 | 4 | loop_offset | LE, absolute; 0 = no loop |
| 16 | 4 | entry_offset | LE, absolute |
| 20 | 4 | code_offset | LE, absolute |
| 24 | 4 | code_size | LE, > 0 |
| 28 | 4 | preset_offset | LE, absolute |
| 32 | 4 | file_size | LE, total size |

### 4.2 Sections

```
offset 0                      header (36 bytes)
offset 36                     preset table (preset_count × 32)
offset 36 + 32*preset_count   code stream (code_size bytes)
offset file_size              end
```

- `preset_offset` must be exactly `36`.
- `code_offset` must be exactly `36 + 32 × preset_count`.
- `file_size` must be exactly the real size of the file.
- There is no padding between sections.

### 4.3 Opcodes

| Opcode | Operands | Semantics | Time |
|---|---|---|---|
| `0x00` | — | rest (note-off of the active channel) | 0 |
| `0x01`–`0x06` | — | selects channel 1–6 | 0 |
| `0x07` | 1 byte | selects/applies preset ID | 0 |
| `0x08` | 1 byte | volume/attenuation (0–127) | 0 |
| `0x09` | — | reserved | — |
| `0x0A` | 2 bytes LE + 1 byte | raw write: register, value | 0 |
| `0x0B`–`0x0F` | — | reserved | — |
| `0x10`–`0x7F` | — | note-on (note ID) | 0 |
| `0x80` | — | reserved | — |
| `0x81`–`0xFE` | — | waits `N = byte − 0x80` ticks (1–126) | N |
| `0xFF` | — | end; if the loop flag is set, jumps to `loop_offset` | — |

- The stream must end exactly at `0xFF` and `code_size` must cover every emitted
  byte.
- `entry_offset` and `loop_offset` must point to the start of an instruction
  (not to an operand).
- `loop_offset` must be `0` when the loop flag is off and different from `0`
  when it is on.

### 4.4 Execution semantics

1. The PC starts at `entry_offset`.
2. Zero-time instructions execute until a `wait` or `end` is found.
3. `wait N` adds `N` ticks to the clock; execution resumes on the next tick.
4. `0xFF`:
   - with loop: keys off all channels and jumps to `loop_offset`;
   - without loop: keys off all channels and marks `finished`.
5. The clock is absolute (32.32) and does **not** restart on loop, avoiding
   drift. The implementation may use an exact rational remainder
   (mathematically equivalent and without cumulative rounding).

### 4.5 Mandatory loader validation

- magic, version, `file_size`, `code_size`, `preset_count`, `channel_count`,
  `ticks_per_beat`, `bpm`;
- exact, non-overlapping offsets;
- `entry_offset` and `loop_offset` on instruction boundaries;
- known opcodes and complete operands;
- `ins` with ID < `preset_count`;
- `vol` ≤ 127;
- stream ends at `0xFF`;
- size limit: file ≤ 16 MiB, code ≤ 4 MiB.

Any failure = rejection with an error; the loader does not try to "fix" the
file.

---

## 5. FM preset (32-byte blob)

**Raw** register images, always in operator order 1–4:

| Bytes | Registers | Content |
|---|---|---|
| 0–3 | `0x30/34/38/3C` | `(dt << 4) \| mul` |
| 4–7 | `0x40/44/48/4C` | `tl` |
| 8–11 | `0x50/54/58/5C` | `ar` |
| 12–15 | `0x60/64/68/6C` | `d1r` |
| 16–19 | `0x70/74/78/7C` | `d2r` |
| 20–23 | `0x80/84/88/8C` | `(sl << 4) \| rr` |
| 24–27 | `0x90/94/98/9C` | `ssg` (bits 3–0) |
| 28 | `0xB0` | `(fb << 3) \| algo` |
| 29 | `0xB4` | `(pan << 6) \| (ams << 4) \| pms` |
| 30–31 | — | reserved (0) |

Runtime application: add `0x000` (channels 1–3) or `0x100` (channels 4–6) to the
base register. The preset is applied by `ins`, without key-on/key-off.

---

## 6. Time semantics

- `tick = 60 / (bpm × ticks_per_beat)` seconds.
- `note`/`rest` cost 0 ticks; `wait N` costs N ticks.
- `.ymgl` merges the channels by tick and compresses empty intervals into
  `wait`.
- `.ymas` is explicit: each `wait` is written by the author or by `ymglc`.
- The clock uses a 32.32 accumulator (or an exact rational remainder);
  fractional ticks do not generate drift.
- A loop does not restart the clock: it only repositions the PC.

### 6.1 Timeline → bytecode example

Channel 1 timeline (`ticks_per_beat = 4`): `"C4 - - . E4 - - -"`

```
tick 0  note C4      (0x49)
tick 3  rest         (0x00)
tick 4  note E4      (0x4C)
tick 8  rest         (0x00)   ; end of the timeline
```

Emitted stream (one channel):

```
07 <preset>   ; ins
01            ; ch 1
49            ; note C4 @ tick 0
83            ; wait 3 -> tick 3
00            ; rest @ tick 3
81            ; wait 1 -> tick 4
4C            ; note E4 @ tick 4
84            ; wait 4 -> tick 8
00            ; rest @ tick 8 (releases the note)
FF            ; end
```

Note that `rest` and `note` do not advance the clock: the `wait` between them is
mandatory. Without the `81`, the `rest` and the `note E4` would both occur on
tick 3.

---

## 7. Notes

See `docs/NOTES.md`: 112 notes (`0x10`–`0x7F`), C0–D#9, with a `(block, fnum)`
LUT generated by an integer formula. The byte `0x00` is `rest`, never a note.

---

## 8. Limits and errors

### 8.1 v0.1 limits

| Item | Limit |
|---|---|
| Channels | 6 |
| Presets | 64 |
| Notes | 112 (C0–D#9) |
| BPM | 1–65535 |
| Ticks per beat | 1–255 |
| `wait` per instruction | 126 ticks |
| `.bym` size | 16 MiB |
| Code size | 4 MiB |
| Labels | no practical limit; ≤ 65535 recommended |

### 8.2 Error codes

**Assembler (`ymas`/`ymglc`)**

| Code | Situation |
|---|---|
| `E_LEX` | invalid character |
| `E_SYNTAX` | malformed line |
| `E_DIRECTIVE_ORDER` | `.format` is not the first directive |
| `E_MISSING_DIRECTIVE` | missing `.bpm`/`.ticks_per_beat` |
| `E_DUPLICATE_DIRECTIVE` | repeated directive |
| `E_RANGE` | number out of range |
| `E_NOTE_RANGE` | note outside C0–D#9 |
| `E_UNKNOWN_PRESET` | preset not declared |
| `E_DUPLICATE_PRESET` | repeated preset name |
| `E_PRESET_LIMIT` | more than 64 presets |
| `E_PRESET` | semantically invalid preset (silent patch) |
| `E_UNKNOWN_LABEL` | undefined label |
| `E_DUPLICATE_LABEL` | repeated label |
| `E_LABEL_TARGET` | label without a following instruction |
| `E_ENTRY` | invalid `.entry` |
| `E_LOOP_POINT` | invalid `.loop_point` |
| `E_CHANNEL` | channel outside 1–6 |
| `E_NO_CHANNEL` | `note`/`rest`/`ins`/`vol` without `ch` |
| `E_NO_PRESET` | `note`/`vol` without a preset |
| `E_END` | `end` missing, repeated or not last |
| `E_TIMELINE_LENGTH` | track channels with different lengths |
| `E_UNKNOWN_TRACK` | `play` references a missing track |
| `E_UNKNOWN_STYLE` | `style` outside the catalog |

**Loader (`libbym`)**

| Code | Situation |
|---|---|
| `E_MAGIC` | invalid magic |
| `E_VERSION` | unknown version |
| `E_SIZE` | invalid `file_size`/`code_size` |
| `E_OFFSET` | offset outside the file or misaligned |
| `E_COUNT` | count out of range |
| `E_FLAGS` | unknown flag |
| `E_OPCODE` | unknown/reserved opcode |
| `E_OPERAND` | missing/out-of-range operand |
| `E_ENTRY` | invalid `entry_offset` |
| `E_LOOP` | invalid `loop_offset` |

### 8.3 CLI exit codes

| Code | Meaning |
|---|---|
| 0 | success |
| 1 | usage error (flags) |
| 2 | input error (parse/validation) |
| 3 | internal error |

---

## 9. Versioning

YMGE separates the **release** version (`0.1.0`) from the **format** versions.
The full policy is in [`VERSIONING.md`](VERSIONING.md).

- `.ymas` declares `format 1`; `ymas` rejects versions it does not know.
- `.bym` has `version = 1` and magic `BYM1`.
- `libbym` 0.1.x accepts only `version 1` and rejects 0, 2, 255 and any other
  value with `LoadError::version`.
- The release version comes from `compiler/internal/version/VERSION`, read by
  CMake (`libbym`) and embedded by Go (`ymglc`/`ymas`/`bymdump`).
- Compatible additions (e.g. new presets) do not change the format version.
- A change of layout, opcode or semantics requires `version 2` and a new magic
  (`BYM2`), keeping the old loader available.

---

## 10. Conformance checklist

- [x] A hand-written `.ymas` assembles without edits.
- [x] `.ymgl` compiles to a `.ymas` that assembles without edits.
- [x] `.bym → .ymas → .bym` is byte-identical.
- [x] Multibyte fields are little-endian on x86_64 and ARM.
- [x] The loader rejects invalid offsets, opcodes and versions.
- [x] `note`/`rest` cost 0 ticks; only `wait` advances the clock.
- [x] No allocation in `render()`.
