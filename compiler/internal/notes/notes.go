// Package notes maps musical note names to YM2612 note opcodes and exposes
// the canonical (block, fnum) look-up table used by the runtime.
package notes

import (
	"fmt"
	"math"
	"strconv"
)

const (
	// OpBase is the bytecode opcode of C0 (note ID 0).
	OpBase = 0x10
	// Count is the number of notes in the range C0..D#9.
	Count = 112
	// Clock is the YM2612 master clock used to build the table.
	Clock = 7670453
)

var pitchNames = [12]string{
	"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B",
}

var letterPitch = map[byte]int{
	'C': 0, 'D': 2, 'E': 4, 'F': 5, 'G': 7, 'A': 9, 'B': 11,
}

// Info describes one note entry.
type Info struct {
	Op    byte   // bytecode opcode, 0x10..0x7F
	Name  string // canonical name, e.g. "A4"
	Block uint8  // YM2612 block (octave), 0..7
	Fnum  uint16 // YM2612 F-Number, 1..2047
}

// Table is indexed by note ID (0..79), not by opcode.
var Table [Count]Info

func init() {
	for id := 0; id < Count; id++ {
		// Semitone distance from A4 (ID 57, 440 Hz).
		freq := 440.0 * math.Pow(2.0, float64(id-57)/12.0)
		block, fnum := bestBlockFnum(freq)
		Table[id] = Info{
			Op:    byte(OpBase + id),
			Name:  Name(byte(OpBase + id)),
			Block: block,
			Fnum:  fnum,
		}
	}
}

// bestBlockFnum picks the smallest block whose fnum fits in 11 bits, which
// maximises frequency resolution. The value is truncated to match the
// canonical YM2612 tables.
func bestBlockFnum(freq float64) (uint8, uint16) {
	for block := 0; block <= 7; block++ {
		fnum := int(freq * 144.0 * (1 << 20) /
			(float64(Clock) * math.Pow(2.0, float64(block-1))))
		if fnum <= 2047 {
			return uint8(block), uint16(fnum)
		}
	}
	return 7, 2047
}

// Parse converts a note name such as "C#4" or "Db4" into its bytecode opcode.
// Names are case-insensitive and must stay in the C0..D#9 range.
func Parse(name string) (byte, error) {
	if len(name) < 2 || len(name) > 3 {
		return 0, errNote(name)
	}

	letter := name[0]
	if letter >= 'a' && letter <= 'z' {
		letter -= 'a' - 'A'
	}
	pitch, ok := letterPitch[letter]
	if !ok {
		return 0, errNote(name)
	}

	accidental := 0
	octIndex := 1
	if len(name) == 3 {
		octIndex = 2
		switch name[1] {
		case '#':
			accidental = 1
		case 'b', 'B':
			accidental = -1
		default:
			return 0, errNote(name)
		}
	}

	if name[octIndex] < '0' || name[octIndex] > '9' {
		return 0, errNote(name)
	}
	octave := int(name[octIndex] - '0')

	pitch += accidental
	if pitch < 0 {
		pitch += 12
		octave--
	} else if pitch >= 12 {
		pitch -= 12
		octave++
	}

	if octave < 0 || octave > 9 || (octave == 9 && pitch > 3) {
		return 0, errNote(name)
	}

	return byte(OpBase + octave*12 + pitch), nil
}

// Name returns the canonical name of a note opcode.
func Name(op byte) string {
	id := int(op) - OpBase
	if id < 0 || id >= Count {
		return fmt.Sprintf("?%02X", op)
	}
	return pitchNames[id%12] + strconv.Itoa(id/12)
}

// Lookup returns the table entry for a note opcode.
func Lookup(op byte) (Info, bool) {
	id := int(op) - OpBase
	if id < 0 || id >= Count {
		return Info{}, false
	}
	return Table[id], true
}

func errNote(name string) error {
	return fmt.Errorf("note %q is outside C0..D#9", name)
}
