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

var catalogue = map[string]bym.Preset{
	"heavy_bass": {
		Algo: 4,
		FB:   6,
		Pan:  3,
		Ops: [4]bym.Operator{
			op(0, 1, 40, 31, 12, 5, 3, 8, 0),
			op(0, 1, 8, 31, 10, 4, 2, 7, 0),
			op(0, 2, 44, 31, 14, 6, 4, 9, 0),
			op(0, 1, 4, 31, 9, 3, 1, 6, 0),
		},
	},
	"bright_lead": {
		Algo: 0,
		FB:   4,
		Pan:  3,
		Ops: [4]bym.Operator{
			op(0, 2, 20, 31, 10, 4, 2, 8, 0),
			op(0, 1, 28, 31, 12, 6, 3, 9, 0),
			op(0, 3, 16, 31, 9, 3, 2, 7, 0),
			op(0, 1, 0, 31, 8, 2, 1, 6, 0),
		},
	},
	"pad": {
		Algo: 4,
		FB:   2,
		Pan:  3,
		AMS:  1,
		PMS:  1,
		Ops: [4]bym.Operator{
			op(1, 1, 32, 14, 6, 2, 4, 8, 0),
			op(0, 1, 12, 12, 5, 2, 3, 8, 0),
			op(2, 2, 36, 16, 7, 3, 5, 9, 0),
			op(0, 1, 8, 10, 4, 1, 2, 7, 0),
		},
	},
	"pluck": {
		Algo: 0,
		FB:   3,
		Pan:  3,
		Ops: [4]bym.Operator{
			op(0, 2, 24, 31, 18, 9, 4, 12, 0),
			op(0, 1, 30, 31, 16, 8, 3, 11, 0),
			op(0, 3, 20, 31, 20, 10, 5, 13, 0),
			op(0, 1, 0, 31, 14, 6, 2, 10, 0),
		},
	},
	"organ": {
		Algo: 7,
		FB:   0,
		Pan:  3,
		Ops: [4]bym.Operator{
			op(0, 1, 22, 31, 0, 0, 0, 6, 0),
			op(0, 2, 28, 31, 0, 0, 0, 6, 0),
			op(0, 3, 30, 31, 0, 0, 0, 6, 0),
			op(0, 4, 34, 31, 0, 0, 0, 6, 0),
		},
	},
	"kick": {
		Algo: 7,
		FB:   7,
		Pan:  3,
		Ops: [4]bym.Operator{
			op(7, 14, 4, 31, 31, 31, 15, 15, 0),
			op(7, 10, 8, 31, 31, 31, 15, 15, 0),
			op(7, 12, 12, 31, 31, 31, 15, 15, 0),
			op(7, 8, 0, 31, 31, 31, 15, 15, 0),
		},
	},
	"snare": {
		Algo: 7,
		FB:   7,
		Pan:  3,
		Ops: [4]bym.Operator{
			op(6, 15, 10, 31, 24, 18, 12, 14, 0),
			op(5, 13, 16, 31, 22, 16, 10, 13, 0),
			op(7, 15, 20, 31, 26, 20, 13, 14, 0),
			op(4, 11, 6, 31, 20, 14, 9, 12, 0),
		},
	},
	"hihat": {
		Algo: 7,
		FB:   7,
		Pan:  3,
		Ops: [4]bym.Operator{
			op(7, 15, 24, 31, 31, 24, 15, 15, 0),
			op(7, 15, 28, 31, 31, 26, 15, 15, 0),
			op(7, 14, 26, 31, 31, 25, 15, 15, 0),
			op(7, 15, 22, 31, 31, 23, 15, 15, 0),
		},
	},
	"metal": {
		Algo: 7,
		FB:   5,
		Pan:  3,
		Ops: [4]bym.Operator{
			op(1, 3, 38, 31, 18, 8, 4, 10, 0),
			op(0, 2, 24, 31, 16, 7, 3, 9, 0),
			op(2, 5, 32, 31, 20, 9, 5, 11, 0),
			op(0, 1, 12, 31, 14, 5, 2, 8, 0),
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
