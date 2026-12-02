#!/usr/bin/env python3
"""
smps2ymas.py — Convert Sonic 1 SMPS assembly (.asm) to YMGE .ymas format.

Parses the smps2asm output from the s1disasm repository and produces a
self-contained .ymas file with explicit presets and tick-merged channels.

Usage: python3 tools/smps2ymas.py input.asm -o output.ymas [--bpm N]
"""

import re
import sys
import argparse
from dataclasses import dataclass, field
from typing import Optional

# ---------------------------------------------------------------------------
# SMPS note table (Sonic 1 driver)
# nRst = $80, nC0 = $81, each octave = 12 semitones
# ---------------------------------------------------------------------------

SMPS_NOTE_NAMES = {}
_pitches = ["C", "Cs", "D", "Eb", "E", "F", "Fs", "G", "Ab", "A", "Bb", "B"]
for _oct in range(10):
    for _semi, _pname in enumerate(_pitches):
        _smps_val = 0x81 + _oct * 12 + _semi
        SMPS_NOTE_NAMES[_smps_val] = f"n{_pname}{_oct}"

SMPS_NAME_TO_VAL = {v: k for k, v in SMPS_NOTE_NAMES.items()}
# Aliases (sharps written as 's', flats as 'b' in the source)
SMPS_NAME_TO_VAL["nRst"] = 0x80

# YMGE note names (sharps as '#')
YMGE_PITCHES = ["C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"]


def smps_to_ymge_note(smps_val, pitch_offset=0):
    """Convert an SMPS note byte to a YMGE note name, applying pitch offset."""
    if smps_val == 0x80:
        return None  # rest
    semitone = (smps_val - 0x81) + pitch_offset
    if semitone < 0:
        return None
    octave = semitone // 12
    pitch = semitone % 12
    if octave > 9 or (octave == 9 and pitch > 3):
        return None  # out of YMGE range
    return f"{YMGE_PITCHES[pitch]}{octave}"


def smps_to_ymge_op(smps_val, pitch_offset=0):
    """Convert an SMPS note byte to a YMGE opcode."""
    if smps_val == 0x80:
        return 0x00  # rest opcode
    semitone = (smps_val - 0x81) + pitch_offset
    if semitone < 0:
        return 0x00
    if semitone > 111:
        return 0x00
    return 0x10 + semitone


# ---------------------------------------------------------------------------
# SMPS voice → YMGE preset
# ---------------------------------------------------------------------------

@dataclass
class Voice:
    algo: int = 0
    fb: int = 0
    detune: list = field(default_factory=lambda: [0, 0, 0, 0])
    mul: list = field(default_factory=lambda: [0, 0, 0, 0])
    rs: list = field(default_factory=lambda: [0, 0, 0, 0])
    ar: list = field(default_factory=lambda: [0, 0, 0, 0])
    am: list = field(default_factory=lambda: [0, 0, 0, 0])
    d1r: list = field(default_factory=lambda: [0, 0, 0, 0])
    d2r: list = field(default_factory=lambda: [0, 0, 0, 0])
    sl: list = field(default_factory=lambda: [0, 0, 0, 0])
    rr: list = field(default_factory=lambda: [0, 0, 0, 0])
    tl: list = field(default_factory=lambda: [0, 0, 0, 0])

    def to_ymas_preset(self, name, pan=3):
        """Emit a .preset block. SMPS operator order S1,S3,S2,S4 = YMGE OP1..OP4."""
        lines = []
        lines.append(f".preset {name} {{")
        lines.append(f"  algo {self.algo}")
        lines.append(f"  fb {self.fb}")
        lines.append(f"  pan {pan}")
        lines.append(f"  ams 0")
        lines.append(f"  pms 0")
        for i in range(4):
            # SMPS DT: 0-3 = positive, 4 = none, 5-7 = negative
            # YMGE DT: same encoding (0-7), direct passthrough
            dt = self.detune[i]
            lines.append(
                f"  op{i+1} {{ dt {dt}, mul {self.mul[i]}, tl {self.tl[i]}, "
                f"ar {self.ar[i]}, d1r {self.d1r[i]}, d2r {self.d2r[i]}, "
                f"sl {self.sl[i]}, rr {self.rr[i]}, ssg 0 }}"
            )
        lines.append("}")
        return "\n".join(lines)


# ---------------------------------------------------------------------------
# SMPS channel event (intermediate representation)
# ---------------------------------------------------------------------------

@dataclass
class Event:
    tick: int          # absolute tick position
    kind: str          # 'note', 'rest', 'ins', 'vol', 'pan', 'wait'
    value: str = ""    # note name, preset name, volume, pan value
    duration: int = 0  # for notes/rests: duration in YMGE ticks


@dataclass
class ChannelState:
    voice: int = 0
    pitch: int = 0     # accumulated pitch offset in semitones
    volume: int = 0    # accumulated volume offset
    pan: str = "center"
    note_fill: int = 0 # smpsNoteFill value (rest fill between notes)
    mod_on: bool = False


# ---------------------------------------------------------------------------
# Parser
# ---------------------------------------------------------------------------

class SMPSParser:
    def __init__(self, text):
        self.lines = text.split("\n")
        self.labels = {}       # label_name -> line_index
        self.voices = []       # list of Voice
        self.channels = {}     # channel_name -> list of (label, parsed_line)
        self.header_tempo = 3
        self.fm_channels = []  # ordered list of FM channel labels
        self._index_labels()

    def _index_labels(self):
        for i, line in enumerate(self.lines):
            stripped = line.strip()
            if stripped.endswith(":") and not stripped.startswith(";"):
                label = stripped[:-1]
                self.labels[label] = i

    def parse(self):
        self._parse_header()
        self._parse_voices()
        self._parse_channels()

    def _parse_header(self):
        for line in self.lines:
            if "smpsHeaderTempo" in line:
                parts = line.split()
                # smpsHeaderTempo $01, $03
                for p in parts:
                    if p.startswith("$"):
                        self.header_tempo = int(p.replace("$", "").replace(",", ""), 16)
                        # We want the second value (tempo, not modifier)
                vals = re.findall(r'\$([0-9A-Fa-f]+)', line)
                if len(vals) >= 2:
                    self.header_tempo = int(vals[1], 16)
            if "smpsHeaderFM" in line:
                m = re.search(r'smpsHeaderFM\s+(\w+)', line)
                if m:
                    self.fm_channels.append(m.group(1))

    def _parse_voices(self):
        voice_start = None
        for i, line in enumerate(self.lines):
            if "_Voices:" in line:
                voice_start = i
                break
        if voice_start is None:
            return

        current = Voice()
        for line in self.lines[voice_start:]:
            stripped = line.strip()
            if stripped.startswith(";"):
                continue
            if "smpsVcAlgorithm" in stripped:
                if current.ar != [0, 0, 0, 0] or current.tl != [0, 0, 0, 0]:
                    self.voices.append(current)
                    current = Voice()
                current.algo = self._hex_val(stripped)
            elif "smpsVcFeedback" in stripped:
                current.fb = self._hex_val(stripped)
            elif "smpsVcDetune" in stripped:
                current.detune = self._hex_list(stripped)
            elif "smpsVcCoarseFreq" in stripped:
                current.mul = self._hex_list(stripped)
            elif "smpsVcRateScale" in stripped:
                current.rs = self._hex_list(stripped)
            elif "smpsVcAttackRate" in stripped:
                current.ar = self._hex_list(stripped)
            elif "smpsVcAmpMod" in stripped:
                current.am = self._hex_list(stripped)
            elif "smpsVcDecayRate1" in stripped:
                current.d1r = self._hex_list(stripped)
            elif "smpsVcDecayRate2" in stripped:
                current.d2r = self._hex_list(stripped)
            elif "smpsVcDecayLevel" in stripped:
                current.sl = self._hex_list(stripped)
            elif "smpsVcReleaseRate" in stripped:
                current.rr = self._hex_list(stripped)
            elif "smpsVcTotalLevel" in stripped:
                current.tl = self._hex_list(stripped)

        if current.ar != [0, 0, 0, 0] or current.tl != [0, 0, 0, 0]:
            self.voices.append(current)

    def _parse_channels(self):
        for fm_label in self.fm_channels:
            events = self._parse_channel(fm_label)
            self.channels[fm_label] = events

    def _parse_channel(self, start_label):
        """Parse one FM channel, resolving calls, loops and jumps."""
        events = []  # list of (kind, value, duration_smps)
        state = ChannelState()
        tick = 0  # SMPS tick accumulator

        pc = self.labels.get(start_label)
        if pc is None:
            return events

        call_stack = []
        loop_stack = []  # (counter_id, remaining, loop_start_pc)
        visited_jumps = set()
        max_instructions = 50000

        instructions = 0
        while pc < len(self.lines) and instructions < max_instructions:
            instructions += 1
            line = self.lines[pc].strip()
            pc += 1

            if not line or line.startswith(";"):
                continue

            # Labels (track for loop targets)
            if line.endswith(":"):
                continue

            # smpsCall
            if "smpsCall" in line:
                target = line.split()[-1]
                call_stack.append(pc)
                pc = self.labels[target]
                continue

            # smpsReturn
            if "smpsReturn" in line:
                if call_stack:
                    pc = call_stack.pop()
                continue

            # smpsLoop $counter, $count, $target
            if "smpsLoop" in line:
                m = re.match(r'smpsLoop\s+\$(\w+),\s*\$(\w+),\s*(\w+)', line)
                if m:
                    counter_id = int(m.group(1), 16)
                    count = int(m.group(2), 16)
                    target = m.group(3)
                    # Check if we're already tracking this loop
                    found = False
                    for j, (cid, remaining, start_pc) in enumerate(loop_stack):
                        if cid == counter_id:
                            remaining -= 1
                            if remaining > 0:
                                loop_stack[j] = (cid, remaining, start_pc)
                                pc = self.labels[target]
                            else:
                                loop_stack.pop(j)
                            found = True
                            break
                    if not found:
                        if count > 1:
                            loop_stack.append((counter_id, count - 1, pc))
                            pc = self.labels[target]
                continue

            # smpsJump
            if "smpsJump" in line:
                target = line.split()[-1]
                jump_key = (start_label, target)
                if jump_key in visited_jumps:
                    break  # prevent infinite loop
                visited_jumps.add(jump_key)
                pc = self.labels[target]
                continue

            # smpsSetvoice $XX
            if "smpsSetvoice" in line:
                state.voice = self._hex_val(line)
                events.append(("ins", state.voice, 0))
                continue

            # smpsPan
            if "smpsPan" in line:
                if "panLeft" in line:
                    state.pan = "left"
                elif "panRight" in line:
                    state.pan = "right"
                else:
                    state.pan = "center"
                events.append(("pan", state.pan, 0))
                continue

            # smpsAlterPitch $XX
            if "smpsAlterPitch" in line:
                val = self._hex_val(line)
                if val > 127:
                    val -= 256
                state.pitch += val
                continue

            # smpsAlterVol $XX
            if "smpsAlterVol" in line:
                val = self._hex_val(line)
                if val > 127:
                    val -= 256
                state.volume += val
                events.append(("vol", state.volume, 0))
                continue

            # smpsNoteFill $XX
            if "smpsNoteFill" in line:
                state.note_fill = self._hex_val(line)
                continue

            # smpsModSet / smpsModOff
            if "smpsModSet" in line:
                state.mod_on = True
                continue
            if "smpsModOff" in line:
                state.mod_on = False
                continue

            # smpsNop, smpsPSGvoice, smpsPSGform, smpsPSGAlterVol — skip
            if any(x in line for x in ["smpsNop", "smpsPSG", "smpsAlterNote", "smpsHeaderStart"]):
                continue

            # dc.b — note data
            if line.startswith("dc.b"):
                tokens = self._parse_dcb(line)
                i = 0
                while i < len(tokens):
                    tok = tokens[i]

                    # smpsNoAttack — next event is a tie/legato (no re-attack)
                    if tok == "smpsNoAttack":
                        i += 1
                        if i < len(tokens):
                            next_tok = tokens[i]
                            if self._is_duration(next_tok):
                                # Tie: sustain current note for N more ticks
                                dur = self._parse_val(next_tok)
                                events.append(("tie", None, dur))
                                tick += dur
                                i += 1
                            # If next is a note, it will be handled as legato
                            # (the note handler below emits without preceding rest)
                        continue

                    # nRst
                    if tok == "nRst":
                        i += 1
                        dur = 8  # default
                        if i < len(tokens) and self._is_duration(tokens[i]):
                            dur = self._parse_val(tokens[i])
                            i += 1
                        events.append(("rest", None, dur))
                        tick += dur
                        continue

                    # Note name (nC5, nEb6, etc.)
                    if tok.startswith("n") and tok in SMPS_NAME_TO_VAL:
                        note_val = SMPS_NAME_TO_VAL[tok]
                        i += 1
                        dur = 8  # default
                        if i < len(tokens) and self._is_duration(tokens[i]):
                            dur = self._parse_val(tokens[i])
                            i += 1

                        ymge_note = smps_to_ymge_note(note_val, state.pitch)
                        events.append(("note", ymge_note, dur, note_val, state.pitch))
                        tick += dur

                        # Apply note_fill (adds rests after the note)
                        if state.note_fill > 0:
                            events.append(("rest", None, state.note_fill))
                            tick += state.note_fill
                        continue

                    # Bare duration (continuation/tie)
                    if self._is_duration(tok):
                        dur = self._parse_val(tok)
                        events.append(("tie", None, dur))
                        tick += dur
                        i += 1
                        continue

                    i += 1
                continue

        return events

    def _parse_dcb(self, line):
        """Parse a dc.b line into tokens."""
        # Remove 'dc.b' and split by commas
        content = line[4:].strip()
        # Handle smpsNoAttack as a token
        content = content.replace("smpsNoAttack", "smpsNoAttack,")
        parts = [p.strip() for p in content.split(",")]
        return [p for p in parts if p]

    def _hex_val(self, line):
        vals = re.findall(r'\$([0-9A-Fa-f]+)', line)
        if vals:
            return int(vals[0], 16)
        return 0

    def _hex_list(self, line):
        vals = re.findall(r'\$([0-9A-Fa-f]+)', line)
        return [int(v, 16) for v in vals]

    def _parse_val(self, tok):
        tok = tok.strip()
        if tok.startswith("$"):
            return int(tok[1:], 16)
        return int(tok)

    def _is_duration(self, tok):
        tok = tok.strip()
        if tok.startswith("$"):
            return True
        try:
            int(tok)
            return True
        except ValueError:
            return False


# ---------------------------------------------------------------------------
# Emitter
# ---------------------------------------------------------------------------

def events_to_ymas_ticks(events):
    """Convert parsed SMPS events to a flat list of (tick, kind, value) tuples."""
    result = []
    tick = 0
    for ev in events:
        kind = ev[0]
        if kind == "ins":
            result.append((tick, "ins", ev[1]))
        elif kind == "vol":
            result.append((tick, "vol", ev[1]))
        elif kind == "pan":
            result.append((tick, "pan", ev[1]))
        elif kind == "note":
            ymge_name = ev[1]
            dur_smps = ev[2]
            note_val = ev[3]
            pitch_off = ev[4]
            op = smps_to_ymge_op(note_val, pitch_off)
            dur_ymge = max(1, dur_smps // 2)  # SMPS $08 = 1 beat = 4 YMGE ticks
            result.append((tick, "note", (op, ymge_name, dur_ymge)))
            tick += dur_ymge
        elif kind == "rest":
            dur_smps = ev[2]
            dur_ymge = max(1, dur_smps // 2)
            result.append((tick, "rest", dur_ymge))
            tick += dur_ymge
        elif kind == "tie":
            dur_smps = ev[2]
            dur_ymge = max(1, dur_smps // 2)
            tick += dur_ymge
    return result


def emit_ymas(parser, bpm=150):
    """Emit the complete .ymas file."""
    lines = []
    lines.append("; Green Hill Zone — Sonic the Hedgehog (1991)")
    lines.append("; Converted from SMPS assembly by smps2ymas.py")
    lines.append("; Original: Masato Nakamura")
    lines.append(".format 1")
    lines.append(f".bpm {bpm}")
    lines.append(".ticks_per_beat 4")
    lines.append(".loop on")
    lines.append(".loop_point main_loop")
    lines.append(".channels 6")
    lines.append("")

    # Emit presets
    preset_names = []
    for i, voice in enumerate(parser.voices):
        name = f"v{i:02d}"
        preset_names.append(name)
        lines.append(voice.to_ymas_preset(name))
        lines.append("")

    # Channel mapping: SMPS FM1..FM5 → YMGE ch1..ch5, DAC → ch6
    channel_map = {
        "Mus81_GHZ_FM1": 1,
        "Mus81_GHZ_FM2": 2,
        "Mus81_GHZ_FM3": 3,
        "Mus81_GHZ_FM4": 4,
        "Mus81_GHZ_FM5": 5,
    }

    # Parse all channels and find total length
    all_ticks = {}
    max_tick = 0
    for fm_label, ch_num in channel_map.items():
        if fm_label in parser.channels:
            events = parser.channels[fm_label]
            ticks = events_to_ymas_ticks(events)
            all_ticks[ch_num] = ticks
            if ticks:
                last = max(t[0] for t in ticks)
                max_tick = max(max_tick, last)

    # Add DAC channel (ch6) — kick/snare pattern from the DAC track
    # For now, use FM percussion presets
    lines.append(".entry start")
    lines.append("")
    lines.append("start:")

    # Emit channel initialization
    for ch_num in sorted(channel_map.values()):
        lines.append(f"  ch {ch_num}")
        if ch_num in all_ticks and all_ticks[ch_num]:
            # Find first instrument
            for tick, kind, val in all_ticks[ch_num]:
                if kind == "ins":
                    lines.append(f"  ins v{val:02d}")
                    break

    lines.append("")

    # Merge all channels by tick and emit
    # Build a timeline: tick -> [(ch, kind, value)]
    timeline = {}
    for ch_num, ticks in all_ticks.items():
        for tick, kind, val in ticks:
            if tick not in timeline:
                timeline[tick] = []
            timeline[tick].append((ch_num, kind, val))

    sorted_ticks = sorted(timeline.keys())

    lines.append("main_loop:")
    current_tick = 0
    current_ch = 0

    for tick in sorted_ticks:
        # Emit wait if needed
        gap = tick - current_tick
        if gap > 0:
            while gap > 0:
                w = min(gap, 126)
                lines.append(f"  wait {w}")
                gap -= w
            current_tick = tick

        for ch_num, kind, val in timeline[tick]:
            if ch_num != current_ch:
                lines.append(f"  ch {ch_num}")
                current_ch = ch_num

            if kind == "ins":
                lines.append(f"  ins v{val:02d}")
            elif kind == "vol":
                # Convert SMPS volume to YMGE attenuation
                atten = max(0, min(127, val))
                lines.append(f"  vol {atten}")
            elif kind == "pan":
                pan_map = {"left": 2, "right": 1, "center": 3}
                # Pan is handled per-preset, but we could emit reg writes
                pass
            elif kind == "note":
                op, name, dur = val
                if name:
                    lines.append(f"  note {name}")
                else:
                    lines.append(f"  rest")
            elif kind == "rest":
                lines.append(f"  rest")

    lines.append("  end")

    return "\n".join(lines) + "\n"


def main():
    ap = argparse.ArgumentParser(description="Convert SMPS .asm to YMGE .ymas")
    ap.add_argument("input", help="Input .asm file")
    ap.add_argument("-o", "--output", help="Output .ymas file")
    ap.add_argument("--bpm", type=int, default=150, help="BPM (default 150)")
    args = ap.parse_args()

    with open(args.input) as f:
        text = f.read()

    parser = SMPSParser(text)
    parser.parse()

    print(f"Parsed {len(parser.voices)} voices, {len(parser.channels)} FM channels")
    for i, v in enumerate(parser.voices):
        print(f"  Voice ${i:02X}: algo={v.algo} fb={v.fb} tl={v.tl}")

    ymas = emit_ymas(parser, bpm=args.bpm)

    if args.output:
        with open(args.output, "w") as f:
            f.write(ymas)
        print(f"Wrote {args.output}")
    else:
        print(ymas)


if __name__ == "__main__":
    main()
