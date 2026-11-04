package ymgl

import "ymge/internal/bym"

// File is the parsed .ymgl document.
type File struct {
	Metadata    *Metadata
	Instruments []Instrument
	Tracks      []Track
	Play        *Play
}

// Metadata holds the global song settings.
type Metadata struct {
	Title        string
	HasTitle     bool
	BPM          uint16
	TicksPerBeat uint8
	Loop         bool
	Pos          Position
}

// Instrument maps an alias to either a catalogue style or an explicit FM patch.
type Instrument struct {
	Name   string
	Style  string
	Preset *bym.Preset
	Pos    Position
}

// Track is a group of channels played simultaneously.
type Track struct {
	Name     string
	Channels []Channel
	Pos      Position
}

// Channel is one melodic line inside a track.
type Channel struct {
	Number     int
	Instrument string
	Notes      string
	Pos        Position
}

// Play describes the execution order.
type Play struct {
	Statements []PlayStmt
	Pos        Position
}

// PlayStmt is a run or loop statement.
type PlayStmt struct {
	Kind  string
	Track string
	Pos   Position
}
