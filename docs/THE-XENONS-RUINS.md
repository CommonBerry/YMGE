# THE XENON'S RUINS — Main Theme

> **License:** the materials of this composition are **Source Available** and
> are not covered by the MIT license of the rest of YMGE. Use is permitted only
> within the YMGE project; reusing the composition in other projects or in
> forks is not allowed. See
> [`LICENSE-THE-XENONS-RUINS.md`](../LICENSE-THE-XENONS-RUINS.md).

Original composition for the **YM2612** chip (Sega Mega Drive / Genesis),
written in `.ymgl` and delivered through the project pipeline:

```
examples/the-xenons-ruins.ymgl
        │  ymglc
        ▼
     .ymas  (explicit presets, self-contained)
        │  ymas
        ▼
     .bym   (bytecode for libbym)
```

The source file is [`examples/the-xenons-ruins.ymgl`](../examples/the-xenons-ruins.ymgl).
This document records the musical and technical decisions of the piece.

---

## 1. Composition sheet

| Item | Value |
|---|---|
| Title | **The Xenon's Ruins - Main Theme** |
| Key | **D major**, colored by E major (II) and C major (♭VII) |
| Tempo | **138 BPM** |
| Meter | **4/4** |
| Rhythmic grid | `ticks_per_beat = 4` → 1 token = 1 sixteenth note, 16 ticks per bar |
| Bars | **52** (intro 8 + theme 8 + variation 8 + development 8 + bond 8 + climax 8 + outro 4) |
| Total duration | ≈ **90.4 s** |
| Loop | `loop: theme` — the intro plays once; the loop is **44 bars** (≈ 76.5 s) |
| Channels | **6 FM channels** (no DAC) |
| Presets used | **13** distinct preset images |
| `.bym` size | **4 837 bytes** |
| Rendered peak | **24 433 / 32 767** (≈ 74.6 % of full scale) |
| CPU cost | ≈ **1.36 % of one core** at 48 kHz (73.7× real time) |

The piece was conceived from the start for six FM voices. There are no layers,
_samples_ or external effects: everything that sounds comes from YM2612 FM
operators.

---

## 2. Structure and harmony

| Section | Bars | Progression | Dramatic function |
|---|---:|---|---|
| **Intro** | 1–8 | Bm – Bm – Gmaj7 – Gmaj7 – D – D – Asus4 – A | Mystery, space, first sight of Xenon technology; pads, sparse arpeggio, bass drone and snare roll |
| **Theme** | 9–16 | D – E – C#m7 – F#m – Bm – Gmaj7 – Em7 – A | Franchise identity; main melody over a complete base |
| **Variation** | 17–24 | D – E – C#m7 – F#m – Bm – Gmaj7 – Em7 – A7 | The theme gains weight with a second lead an octave below and kick |
| **Development** | 25–32 | Em7 – A7 – D – Bm7 – Em7 – A7 – Cmaj7 – A7 | Sequence and energy; sixteenth-note arpeggio and ♭VII coloring (C major) |
| **Bond** | 33–40 | Gmaj7 – Bm7 – Em7 – A – Gmaj7 – F#m7 – Bm7 – A | Heiwa and Hasu: a warmer, reflective moment, no percussion, three pads and a soft lead |
| **Climax** | 41–48 | D – E – C#m7 – F#m – Bm – Gmaj7 – Em7 – A7 | Return of the theme with the full arrangement and harmony in sixths |
| **Outro** | 49–52 | D – Gmaj7 – A – D | Resolution; repeats the opening motif and lands on D |

The tonal center is **D major**. The piece avoids the predictable heroic
cadence: the **E major** in the theme's second bar works as a secondary
dominant (II), pulling the music forward, and the **Cmaj7** in the development
opens a window of wonder/mystery (♭VII) without darkening the atmosphere.

---

## 3. Melodic structure

The signature motif appears in the first four bars of the theme:

```
F#4  A4  D5   C#5  B4  A4
```

It is an ascending D major arpeggio (F#–A–D) followed by a descent through
adjacent degrees (C#–B–A). The rhythm — eighth, eighth, quarter, eighth, eighth,
quarter — gives the impulse of discovery without resorting to fanfares.

- **Bars 9–12 (question):** the motif rises to E5 and descends to A4.
- **Bars 13–16 (answer):** the motif reappears over Bm/Gmaj7/Em7 and ends with
  an ascending leap A4–B4–C#5–D5–E5–F#5, which works as a call back to the
  loop.
- **Variation:** the melody is doubled an octave below by a second lead,
  creating the "two leads" timbre typical of the Mega Drive.
- **Development:** the motif is sequenced over Em7–A7–D–Bm7; the Cmaj7
  introduces C natural and prepares the return.
- **Bond:** the melody descends and breathes in long notes (D5–B4–G4 etc.),
  with the organ answering in thirds/fifths.
- **Climax:** the theme returns with a second voice in sixths below and a
  sixteenth-note arpeggio.
- **Outro:** the first bar of the theme is reaffirmed and the piece resolves on
  a sustained D5.

### Relationship with the protagonists

- **Heiwa** (restrained, precise): main melody, clear phrasing, bright and
  centered lead.
- **Hasu** (energy, warmth): moving arpeggios, supporting organ, percussion and
  the second voice that appears in the variation and the climax.
- **The partnership:** the *Bond* section puts the soft lead and the organ in
  dialogue, without hierarchy; the climax joins the two voices in sixths.

---

## 4. FM instruments

`ymglc` expands each alias into an explicit `.preset` block. The resulting
`.ymas` is self-contained and does not consult the style catalog.

| Alias | Role | Source | Algorithm | FB | Pan | Character |
|---|---|---|---:|---:|---|---|
| `lead` | Main melody | `bright_lead` | 0 | 5 | Center | Cascade 4→2→1→1, bright attack mellowing to sustain |
| `warm_lead` | Bond melody | explicit preset | 0 | 2 | Center | Softer attack (AR 24–26), low FB; sweet and rounded |
| `organ` | Counter-melody / harmonic guides | `organ` | 7 | 0 | Center | Additive harmonics 1,2,3,4 (Hammond drawbars) |
| `arp_left` | Arpeggio | explicit preset | 5 | 3 | Left (2) | Pluck 3:1 ratio, attenuated carrier to sit behind lead |
| `arp_right` | Arpeggio | explicit preset | 5 | 3 | Right (1) | Same patch, opposite pan, for stereo movement |
| `pad_left` | Pad | explicit preset | 3 | 0 | Left (2) | Detuned carriers (DT −1/+2), AMS 2, slow swell |
| `pad_right` | Pad | explicit preset | 3 | 0 | Right (1) | Same patch, opposite pan |
| `pad_center` | Pad | `pad` | 3 | 0 | Center | Fills the fifth of the chord in the bond |
| `bass` | FM bass | `heavy_bass` | 5 | 4 | Center | Two stacks, harmonic pop + detuned chorus body |
| `kick` | Kick | `kick` | 4 | 0 | Center | Pitch-sweep click + sub-octave boom |
| `snare` | Snare / tom | `snare` | 4 | 7 | Center | FB noise + tonal body; C2 = tom, C3 = snare |
| `hihat` | Hi-hat | `hihat` | 4 | 7 | Center | FB noise, fast decay, metallic shimmer |
| `metal` | Metallic accent | `metal` | 4 | 2 | Center | Inharmonic bell (5:1, 3:2 ratios), sustained shimmer |

The complete definitions of `dt`, `mul`, `tl`, `ar`, `d1r`, `d2r`, `sl`, `rr`
and `ssg` are in the `.ymgl` itself and in the generated `.ymas`. All values
were validated against the YM2612 register ranges (`E_RANGE` / `E_PRESET`).

---

## 5. Channel allocation

| Section | ch1 | ch2 | ch3 | ch4 | ch5 | ch6 |
|---|---|---|---|---|---|---|
| Intro | lead (enters at bar 5) | pad L | arpeggio R | pad R | bass | snare (roll) |
| Theme | lead | organ | arpeggio L | pad R | bass | hi-hat |
| Variation | lead | lead (octave below) | arpeggio R | pad L | bass | kick |
| Development | lead | organ (stabs) | arpeggio L (16ths) | pad R | bass | hybrid snare kit |
| Bond | warm_lead | organ | pad L | pad R | bass | pad center |
| Climax | lead | lead (sixths below) | arpeggio R (16ths) | pad R | bass | kick |
| Outro | lead | organ | arpeggio R | pad R | bass | metal |

There is no instrument change within the same channel in the same section:
each track has a fixed function per channel. This keeps the `.ymas` predictable
and makes debugging easier.

---

## 6. Percussion and DAC

The piece **does not use the DAC**: the current `.bym` contract has no sample
opcode, and channel 6 is used as an FM percussion channel. This keeps the
composition reproducible with the six FM channels alone.

In the development, the snare preset plays **C2** (low tom, almost kick) on the
downbeats and **C3** (snare) on the offbeats, creating a hybrid kit on a single
channel. In the climax, the kick takes over channel 6 to add weight without
removing voices from the harmony.

---

## 7. Loop and playback

```sh
# Generate readable .ymas
./build/ymglc examples/the-xenons-ruins.ymgl -o /tmp/xenon.ymas

# Assemble the .bym
./build/ymas /tmp/xenon.ymas -o /tmp/xenon.bym

# Or in one step
./build/ymglc --bym examples/the-xenons-ruins.ymgl -o /tmp/xenon.bym

# Render 95 s with loop to a 16-bit stereo WAV
./build/bymbench --seconds 95 --repeat 1 --loop --wav /tmp/xenon.wav /tmp/xenon.bym
```

The loop point is the `theme` label (bar 9). The intro exists for the first
presentation; in a game, the loop returns straight to the main theme, which
avoids repeating the introduction on every cycle.

---

## 8. Validation

- `ymglc --check examples/the-xenons-ruins.ymgl` → OK.
- `ymas --check` on the generated `.ymas` → OK.
- `.bym`: 4 837 bytes, 6 channels, 13 presets.
- 95 s render at 48 kHz: peak **24 433**, **73.7× real time**, **1.36 %** of
  one core.
- RMS per section (L/R), showing the dynamic arc:

| Section | RMS L | RMS R |
|---|---:|---:|
| Intro | 3 312 | 3 485 |
| Theme | 4 397 | 4 561 |
| Variation | 5 406 | 5 316 |
| Development | 4 438 | 4 534 |
| Bond | 5 033 | 4 965 |
| Climax | 5 335 | 5 859 |
| Outro | 4 068 | 4 688 |

The peak below 25 000 leaves headroom for in-game mixing and for the runtime
resampler.

---

## 9. Constraints respected

- Six FM channels, four operators per channel, no external layers.
- No melody copied from Sonic or any other franchise; the motif is original.
- No 8-bit aesthetic: the instrumentation is FM, with YM2612 envelopes,
  feedback and algorithms.
- No sampled percussion, no steampunk/clockwork aesthetic.
- The piece is optimistic and expansive, but keeps the mystery of the Xenon
  ruins.
- The arrangement does not overload the six voices: each instrument has a
  function.

---

## 10. Next musical steps

- Audit the timbres in the emulator and adjust the TL/pan of the pads and the
  arpeggio if needed.
- Create zone variations (Seaside Domes, Crystal Caves, Old Machines) from the
  same motif.
- The `.bym → .ymas → .bym` round-trip of this piece is already validated by the
  `TestRoundTripCompiledYmgl` test and can be inspected with:
  `./build/bymdump xenon.bym -o back.ymas && ./build/ymas back.ymas -o back.bym`.
