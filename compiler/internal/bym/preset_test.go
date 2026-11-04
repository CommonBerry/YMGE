package bym

import (
	"strings"
	"testing"
)

func TestPresetValidateAcceptsValidPatch(t *testing.T) {
	if err := testPreset().Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}
}

func TestPresetValidateRanges(t *testing.T) {
	tests := []struct {
		name   string
		field  string
		mutate func(*Preset)
	}{
		{"algo", "algo", func(p *Preset) { p.Algo = 8 }},
		{"fb", "fb", func(p *Preset) { p.FB = 8 }},
		{"pan", "pan", func(p *Preset) { p.Pan = 4 }},
		{"ams", "ams", func(p *Preset) { p.AMS = 4 }},
		{"pms", "pms", func(p *Preset) { p.PMS = 8 }},
		{"dt", "op1.dt", func(p *Preset) { p.Ops[0].DT = 8 }},
		{"mul", "op1.mul", func(p *Preset) { p.Ops[0].MUL = 16 }},
		{"tl", "op2.tl", func(p *Preset) { p.Ops[1].TL = 128 }},
		{"ar", "op2.ar", func(p *Preset) { p.Ops[1].AR = 32 }},
		{"d1r", "op3.d1r", func(p *Preset) { p.Ops[2].D1R = 32 }},
		{"d2r", "op3.d2r", func(p *Preset) { p.Ops[2].D2R = 32 }},
		{"sl", "op4.sl", func(p *Preset) { p.Ops[3].SL = 16 }},
		{"rr", "op4.rr", func(p *Preset) { p.Ops[3].RR = 16 }},
		{"ssg", "op4.ssg", func(p *Preset) { p.Ops[3].SSG = 16 }},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			p := testPreset()
			test.mutate(&p)

			err := p.Validate()
			if err == nil {
				t.Fatalf("Validate() = nil, want an error")
			}
			presetErr, ok := err.(*PresetError)
			if !ok {
				t.Fatalf("error type = %T, want *PresetError", err)
			}
			if presetErr.Code != "E_RANGE" {
				t.Errorf("code = %s, want E_RANGE", presetErr.Code)
			}
			if !strings.Contains(presetErr.Message, test.field) {
				t.Errorf("message %q does not mention %q", presetErr.Message, test.field)
			}
		})
	}
}

func TestPresetValidateCarrierAlgorithm(t *testing.T) {
	// Algorithm 0 only outputs OP4, so OP1-OP3 may be fully attenuated.
	p := testPreset()
	p.Algo = 0
	p.Ops[0].TL = 127
	p.Ops[1].TL = 127
	p.Ops[2].TL = 127
	p.Ops[3].TL = 0
	if err := p.Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}

	// Silencing the only carrier makes the patch unusable.
	p.Ops[3].TL = 127
	err := p.Validate()
	if err == nil {
		t.Fatal("Validate() = nil, want E_PRESET")
	}
	presetErr, ok := err.(*PresetError)
	if !ok || presetErr.Code != "E_PRESET" {
		t.Fatalf("error = %v, want code E_PRESET", err)
	}
}

func TestCarrierMasksCoverEveryAlgorithm(t *testing.T) {
	// Every algorithm must expose at least one carrier.
	for algo, mask := range CarrierMasks {
		if mask == 0 {
			t.Errorf("algorithm %d has no carrier", algo)
		}
		if mask&^uint8(0x0F) != 0 {
			t.Errorf("algorithm %d mask %#x has bits outside OP1..OP4", algo, mask)
		}
	}
}
