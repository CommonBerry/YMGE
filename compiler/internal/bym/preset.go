package bym

import "fmt"

// PresetError explains why a patch cannot be encoded as a YM2612 register
// image. Code is one of the diagnostic codes used by the CLIs (E_RANGE for a
// field outside its hardware range, E_PRESET for a semantically unusable
// patch).
type PresetError struct {
	Code    string
	Message string
}

func (e *PresetError) Error() string {
	return e.Message
}

// CarrierMasks maps each YM2612 algorithm to the operators that reach the
// output, with bit 0 = OP1 and bit 3 = OP4. It mirrors the connection table
// used by ymfm (ymfm_fm.ipp, s_algorithm_ops).
var CarrierMasks = [8]uint8{
	0x8, // 0: OP1 -> OP2 -> OP3 -> OP4
	0x8, // 1: (OP1 + OP2) -> OP3 -> OP4
	0x8, // 2: (OP1 + (OP2 -> OP3)) -> OP4
	0x8, // 3: ((OP1 -> OP2) + OP3) -> OP4
	0xA, // 4: (OP1 -> OP2) + (OP3 -> OP4)
	0xE, // 5: (OP1 -> OP2) + (OP1 -> OP3) + (OP1 -> OP4)
	0xE, // 6: (OP1 -> OP2) + OP3 + OP4
	0xF, // 7: OP1 + OP2 + OP3 + OP4
}

type presetField struct {
	name  string
	value uint8
	max   uint8
}

func checkRange(field string, value, max uint8) error {
	if value > max {
		return &PresetError{
			Code:    "E_RANGE",
			Message: fmt.Sprintf("%s is %d, out of range 0..%d", field, value, max),
		}
	}
	return nil
}

// Validate checks every field of a patch against the YM2612 register ranges
// and rejects patches whose carrier operators are all fully attenuated.
//
// The packed image uses raw register values, so a single out-of-range field
// would silently set unrelated register bits at runtime. Call this for the
// style catalogue and for hand-written presets before encoding.
func (p Preset) Validate() error {
	global := []presetField{
		{"algo", p.Algo, 7},
		{"fb", p.FB, 7},
		{"pan", p.Pan, 3},
		{"ams", p.AMS, 3},
		{"pms", p.PMS, 7},
	}
	for _, f := range global {
		if err := checkRange(f.name, f.value, f.max); err != nil {
			return err
		}
	}

	for i, op := range p.Ops {
		prefix := fmt.Sprintf("op%d", i+1)
		fields := []presetField{
			{"dt", op.DT, 7},
			{"mul", op.MUL, 15},
			{"tl", op.TL, 127},
			{"ar", op.AR, 31},
			{"d1r", op.D1R, 31},
			{"d2r", op.D2R, 31},
			{"sl", op.SL, 15},
			{"rr", op.RR, 15},
			{"ssg", op.SSG, 15},
		}
		for _, f := range fields {
			if err := checkRange(prefix+"."+f.name, f.value, f.max); err != nil {
				return err
			}
		}
	}

	// TL is attenuation: 127 is full silence. At least one carrier (which
	// depends on the algorithm) must be audible or the patch cannot sound.
	audible := uint8(0)
	for i, op := range p.Ops {
		if op.TL < 127 {
			audible |= 1 << i
		}
	}
	if audible&CarrierMasks[p.Algo] == 0 {
		return &PresetError{
			Code:    "E_PRESET",
			Message: "all carrier operators are silent (TL 127)",
		}
	}

	return nil
}
