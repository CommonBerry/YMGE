// Package presets holds the style catalogue used by ymglc to expand
// instruments into explicit .ymas presets. Values are valid YM2612 register
// images; the musical quality of the catalogue is refined in F6.
package presets

import (
	"fmt"
	"sort"

	"ymge/internal/bym"
)

// Style is one named FM patch.
type Style struct {
	Name   string
	Preset bym.Preset
}

func op(dt, mul, tl, ar, d1r, d2r, sl, rr, ssg uint8) bym.Operator {
	return bym.Operator{DT: dt, MUL: mul, TL: tl, AR: ar, D1R: d1r, D2R: d2r, SL: sl, RR: rr, SSG: ssg}
}

// Catalogue entries are grounded in documented YM2612 patch archetypes
// (Yamaha algorithm suggestions, DefleMask tutorials, Streets of Rage
// deconstructions). Operator order is OP1..OP4; TL is attenuation (0 = max).
//
// Design principles:
//   - Melodic instruments use algorithm-appropriate MUL ratios and per-operator
//     envelope differentiation (modulator decays faster than carrier).
//   - Bass uses Algo 5 (two independent stacks) with detune for chorus width.
//   - Percussion uses Algo 4 with fast modulator envelopes for pitch-sweep
//     click (kick) or FB 7 noise (snare/hihat), never Algo 7 parallel sines.
//   - Pads/strings use Algo 3 with detuned carriers for natural chorus.
var catalogue = map[string]bym.Preset{
	// Algo 5: OP1->OP2 + OP3->OP4 (two independent stacks).
	// OP1 MUL 2 + fast D1R = harmonic "pop" at attack; OP3/OP4 DT +3 = chorus.
	"heavy_bass": {
		Algo: 5,
		FB:   4,
		Pan:  3,
		Ops: [4]bym.Operator{
			op(0, 2, 28, 31, 22, 8, 4, 10, 0),  // mod: pop
			op(0, 1, 0, 31, 14, 6, 3, 10, 0),   // carrier: body
			op(3, 1, 20, 31, 18, 6, 3, 8, 0),   // mod: chorus
			op(0, 1, 4, 31, 12, 5, 2, 8, 0),    // carrier: sub body
		},
	},
	// Algo 0 cascade with descending MUL ratios (4->2->1->1).
	// Modulators decay faster than carrier = bright attack, mellow sustain.
	"bright_lead": {
		Algo: 0,
		FB:   5,
		Pan:  3,
		Ops: [4]bym.Operator{
			op(0, 4, 22, 31, 18, 6, 2, 10, 0),
			op(0, 2, 28, 31, 14, 5, 2, 10, 0),
			op(0, 1, 32, 31, 12, 4, 1, 10, 0),
			op(0, 1, 0, 31, 10, 4, 1, 10, 0),
		},
	},
	// Algo 3: (OP1->OP2) + OP3 + OP4 as independent carriers.
	// DT -1/0/+2 on carriers = natural chorus. Slow AR = swell.
	"pad": {
		Algo: 3,
		FB:   0,
		Pan:  3,
		AMS:  2,
		PMS:  1,
		Ops: [4]bym.Operator{
			op(0, 1, 30, 12, 4, 2, 4, 10, 0),   // mod
			op(5, 1, 6, 14, 3, 1, 3, 10, 0),    // carrier, DT -1
			op(0, 1, 34, 10, 5, 2, 5, 12, 0),   // mod
			op(2, 1, 4, 16, 3, 1, 3, 12, 0),    // carrier, DT +2
		},
	},
	// Algo 5 with ratio 3:1 on the main stack = plucked string harmonics.
	// Fast D1R on all operators = percussive decay.
	"pluck": {
		Algo: 5,
		FB:   3,
		Pan:  3,
		Ops: [4]bym.Operator{
			op(0, 3, 24, 31, 28, 12, 6, 12, 0),
			op(0, 1, 0, 31, 20, 10, 4, 12, 0),
			op(1, 2, 16, 31, 24, 14, 8, 14, 0),
			op(0, 1, 8, 31, 18, 8, 3, 10, 0),
		},
	},
	// Algo 7: four independent sines = additive organ (Hammond drawbars).
	// Harmonics 1,2,3,4 with decreasing TL = 16', 8', 5 1/3', 4'.
	"organ": {
		Algo: 7,
		FB:   0,
		Pan:  3,
		Ops: [4]bym.Operator{
			op(0, 1, 16, 31, 0, 0, 0, 8, 0),
			op(0, 2, 22, 31, 0, 0, 0, 8, 0),
			op(0, 3, 26, 31, 0, 0, 0, 8, 0),
			op(0, 4, 30, 31, 0, 0, 0, 8, 0),
		},
	},
	// Algo 4: two stacks. OP1 MUL 5 + instant envelope = click/pitch sweep.
	// OP4 MUL 0 (0.5x) = sub-octave boom.
	"kick": {
		Algo: 4,
		FB:   0,
		Pan:  3,
		Ops: [4]bym.Operator{
			op(0, 5, 20, 31, 31, 31, 15, 15, 0),  // mod: click
			op(0, 1, 0, 31, 16, 10, 8, 12, 0),    // carrier: body
			op(0, 1, 40, 31, 20, 14, 10, 12, 0),  // mod: texture
			op(0, 0, 6, 31, 12, 8, 6, 10, 0),     // carrier: sub boom
		},
	},
	// Algo 4 with FB 7: OP1 generates noise, modulates OP2 for tonal body.
	// OP3 MUL 7 adds high-frequency crack.
	"snare": {
		Algo: 4,
		FB:   7,
		Pan:  3,
		Ops: [4]bym.Operator{
			op(0, 3, 16, 31, 28, 20, 12, 14, 0),  // mod: noise
			op(0, 1, 4, 31, 18, 12, 8, 12, 0),    // carrier: body
			op(0, 7, 24, 31, 31, 24, 15, 15, 0),  // mod: crack
			op(0, 2, 8, 31, 22, 16, 10, 14, 0),   // carrier: snap
		},
	},
	// Algo 4 with FB 7 + high MULs on modulators = metallic noise.
	// Very fast D1R = short "tsss". High SL = no sustain.
	"hihat": {
		Algo: 4,
		FB:   7,
		Pan:  3,
		Ops: [4]bym.Operator{
			op(0, 7, 18, 31, 31, 28, 15, 15, 0),  // mod: noise
			op(0, 3, 6, 31, 26, 22, 14, 15, 0),   // carrier: shimmer
			op(0, 5, 28, 31, 31, 31, 15, 15, 0),  // mod: sizzle
			op(0, 4, 10, 31, 30, 26, 15, 15, 0),  // carrier: ring
		},
	},
	// Algo 4 with non-integer ratios (5:1, 3:2) = inharmonic bell spectrum.
	// Moderate D1R = bell sustain. DT +1 on OP3 = shimmer.
	"metal": {
		Algo: 4,
		FB:   2,
		Pan:  3,
		Ops: [4]bym.Operator{
			op(0, 5, 22, 31, 14, 6, 4, 12, 0),
			op(0, 1, 0, 31, 8, 4, 2, 12, 0),
			op(1, 3, 30, 31, 16, 8, 6, 14, 0),
			op(0, 2, 4, 31, 10, 5, 3, 14, 0),
		},
	},
}

// Lookup returns the preset for a style name.
func Lookup(name string) (Style, bool) {
	preset, ok := catalogue[name]
	if !ok {
		return Style{}, false
	}
	return Style{Name: name, Preset: preset}, true
}

// Names returns the known style names in sorted order.
func Names() []string {
	names := make([]string, 0, len(catalogue))
	for name := range catalogue {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Validate checks every catalogue entry against the YM2612 register ranges.
// The catalogue is hand-written, so this catches a bad patch before it reaches
// a song. It returns the first offending style, in sorted name order.
func Validate() error {
	for _, name := range Names() {
		if err := catalogue[name].Validate(); err != nil {
			return fmt.Errorf("style %q: %w", name, err)
		}
	}
	return nil
}
