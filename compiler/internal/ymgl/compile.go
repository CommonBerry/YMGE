package ymgl

import (
	"fmt"
	"sort"
	"strings"

	"ymge/internal/bym"
	"ymge/internal/notes"
	"ymge/internal/presets"
)

// Compile parses and compiles .ymgl source into .ymas text.
func Compile(src []byte) ([]byte, error) {
	file, err := Parse(src)
	if err != nil {
		return nil, err
	}
	return Emit(file)
}

// Emit validates the AST and returns the generated .ymas document.
func Emit(file *File) ([]byte, error) {
	song, err := buildSong(file)
	if err != nil {
		return nil, err
	}
	return song.emit(), nil
}

func validate(file *File) error {
	pos := Position{Line: 1, Col: 1}
	if file.Metadata == nil {
		return errAt(pos, "E_SYNTAX", "missing metadata block")
	}
	if len(file.Instruments) == 0 {
		return errAt(pos, "E_SYNTAX", "missing or empty instruments block")
	}
	if len(file.Tracks) == 0 {
		return errAt(pos, "E_SYNTAX", "missing tracks")
	}
	if file.Play == nil {
		return errAt(pos, "E_SYNTAX", "missing play block")
	}
	if len(file.Play.Statements) == 0 {
		return errAt(file.Play.Pos, "E_SYNTAX", "play block is empty")
	}
	seen := map[string]bool{}
	for _, track := range file.Tracks {
		if seen[track.Name] {
			return errAt(track.Pos, "E_SYNTAX", "duplicate track %q", track.Name)
		}
		seen[track.Name] = true
		if len(track.Channels) == 0 {
			return errAt(track.Pos, "E_SYNTAX", "track %q has no channels", track.Name)
		}
	}
	return nil
}

type event struct {
	Tick int
	Note byte
	Rest bool
}

type compiledChannel struct {
	Number     int
	Instrument string
	Length     int
	Events     []event
}

type compiledTrack struct {
	Name     string
	Length   int
	Channels []compiledChannel
	Pos      Position
}

type song struct {
	Metadata    *Metadata
	Instruments []Instrument
	Tracks      map[string]*compiledTrack
	Blocks      []*compiledTrack
	Labels      []string
	Loop        bool
	LoopIndex   int
	Channels    int
	Presets     []resolvedPreset
}

type resolvedPreset struct {
	Name   string
	Preset bym.Preset
}

func buildSong(file *File) (*song, error) {
	instruments := make(map[string]Instrument, len(file.Instruments))
	resolved := make([]resolvedPreset, 0, len(file.Instruments))
	canonical := make(map[bym.Preset]string, len(file.Instruments))
	for _, inst := range file.Instruments {
		var patch bym.Preset
		if inst.Preset != nil {
			patch = *inst.Preset
		} else {
			style, ok := presets.Lookup(inst.Style)
			if !ok {
				return nil, errAt(inst.Pos, "E_UNKNOWN_STYLE", "unknown style %q (known: %s)",
					inst.Style, strings.Join(presets.Names(), ", "))
			}
			patch = style.Preset
		}
		// The catalogue is hand-written register images; reject one that would
		// encode out-of-range fields or render silence.
		if err := patch.Validate(); err != nil {
			return nil, errAt(inst.Pos, "E_PRESET", "instrument %q: %v", inst.Name, err)
		}
		name, exists := canonical[patch]
		if !exists {
			name = inst.Name
			canonical[patch] = name
			resolved = append(resolved, resolvedPreset{Name: name, Preset: patch})
		}
		// Keep the source alias available to tracks, but resolve it to the first
		// declared alias for this exact register image in emitted assembly.
		alias := inst.Name
		inst.Name = name
		instruments[alias] = inst
	}

	tracks := make(map[string]*compiledTrack, len(file.Tracks))
	channels := 0
	for _, track := range file.Tracks {
		ct := &compiledTrack{Name: track.Name, Pos: track.Pos, Length: -1}
		for _, channel := range track.Channels {
			if _, ok := instruments[channel.Instrument]; !ok {
				return nil, errAt(channel.Pos, "E_SYNTAX", "track %q uses unknown instrument %q",
					track.Name, channel.Instrument)
			}
			events, length, err := parseTimeline(channel.Notes, channel.Pos)
			if err != nil {
				return nil, err
			}
			if length == 0 {
				return nil, errAt(channel.Pos, "E_TIMELINE_LENGTH",
					"channel ch%d has an empty timeline", channel.Number)
			}
			if ct.Length < 0 {
				ct.Length = length
			} else if length != ct.Length {
				return nil, errAt(channel.Pos, "E_TIMELINE_LENGTH",
					"channel ch%d has %d ticks, track %q expects %d",
					channel.Number, length, track.Name, ct.Length)
			}
			if len(events) > 0 && !events[len(events)-1].Rest {
				events = append(events, event{Tick: length, Rest: true})
			}
			ct.Channels = append(ct.Channels, compiledChannel{
				Number:     channel.Number,
				Instrument: instruments[channel.Instrument].Name,
				Length:     length,
				Events:     events,
			})
			if channel.Number > channels {
				channels = channel.Number
			}
		}
		if ct.Length < 0 {
			ct.Length = 0
		}
		tracks[track.Name] = ct
	}
	if channels == 0 {
		return nil, errAt(Position{Line: 1, Col: 1}, "E_CHANNEL", "no channel is used")
	}

	play := file.Play
	var runs []*compiledTrack
	loopTrack := ""
	for _, stmt := range play.Statements {
		track, ok := tracks[stmt.Track]
		if !ok {
			return nil, errAt(stmt.Pos, "E_UNKNOWN_TRACK", "unknown track %q", stmt.Track)
		}
		if stmt.Kind == "run" {
			runs = append(runs, track)
		} else {
			loopTrack = stmt.Track
		}
	}

	loop := file.Metadata.Loop || loopTrack != ""
	blocks := append([]*compiledTrack(nil), runs...)
	loopIndex := 0
	if loop {
		if loopTrack == "" {
			if len(blocks) == 0 {
				return nil, errAt(play.Pos, "E_SYNTAX", "play has no run statement")
			}
		} else {
			loopIndex = -1
			target := tracks[loopTrack]
			for i, block := range blocks {
				if block == target {
					loopIndex = i
					break
				}
			}
			if loopIndex < 0 {
				blocks = append(blocks, target)
				loopIndex = len(blocks) - 1
			}
		}
	}
	if len(blocks) == 0 {
		return nil, errAt(play.Pos, "E_SYNTAX", "play has no run statement")
	}

	labels := makeLabels(blocks)
	return &song{
		Metadata:    file.Metadata,
		Instruments: file.Instruments,
		Tracks:      tracks,
		Blocks:      blocks,
		Labels:      labels,
		Loop:        loop,
		LoopIndex:   loopIndex,
		Channels:    channels,
		Presets:     resolved,
	}, nil
}

func parseTimeline(text string, pos Position) ([]event, int, error) {
	fields := strings.Fields(strings.ReplaceAll(text, "|", " "))
	var events []event
	tick := 0
	for _, field := range fields {
		switch field {
		case "-":
			tick++
		case ".":
			events = append(events, event{Tick: tick, Rest: true})
			tick++
		default:
			op, err := notes.Parse(field)
			if err != nil {
				return nil, 0, errAt(pos, "E_NOTE_RANGE", "invalid timeline token %q", field)
			}
			events = append(events, event{Tick: tick, Note: op})
			tick++
		}
	}
	return events, tick, nil
}

func makeLabels(blocks []*compiledTrack) []string {
	labels := make([]string, len(blocks))
	used := map[string]bool{}
	for i, block := range blocks {
		name := block.Name
		if used[name] {
			for suffix := 2; ; suffix++ {
				candidate := fmt.Sprintf("%s_%d", block.Name, suffix)
				if !used[candidate] {
					name = candidate
					break
				}
			}
		}
		used[name] = true
		labels[i] = name
	}
	return labels
}

func (s *song) emit() []byte {
	var b strings.Builder
	b.WriteString("; Generated by ymglc\n")
	if s.Metadata.HasTitle {
		fmt.Fprintf(&b, "; Title: %s\n", cleanComment(s.Metadata.Title))
	}
	b.WriteString(".format 1\n")
	fmt.Fprintf(&b, ".bpm %d\n", s.Metadata.BPM)
	fmt.Fprintf(&b, ".ticks_per_beat %d\n", s.Metadata.TicksPerBeat)
	if s.Loop {
		b.WriteString(".loop on\n")
	} else {
		b.WriteString(".loop off\n")
	}
	if s.Loop && s.LoopIndex != 0 {
		fmt.Fprintf(&b, ".loop_point %s\n", s.Labels[s.LoopIndex])
	}
	fmt.Fprintf(&b, ".channels %d\n\n", s.Channels)

	for _, preset := range s.Presets {
		emitPreset(&b, preset)
	}

	fmt.Fprintf(&b, ".entry %s\n\n", s.Labels[0])

	em := &emitter{b: &b}
	for i, block := range s.Blocks {
		if i > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "; track %s\n%s:\n", cleanComment(block.Name), s.Labels[i])
		em.track(block)
	}
	b.WriteString("end\n")
	return []byte(b.String())
}

type emitter struct {
	b             *strings.Builder
	activeChannel int
	preset        [6]string
}

func (e *emitter) line(format string, args ...any) {
	e.b.WriteString("  ")
	fmt.Fprintf(e.b, format, args...)
	e.b.WriteByte('\n')
}

func (e *emitter) track(track *compiledTrack) {
	type mergedEvent struct {
		channel int
		event   event
	}
	byTick := map[int][]mergedEvent{}
	for _, channel := range track.Channels {
		for _, ev := range channel.Events {
			byTick[ev.Tick] = append(byTick[ev.Tick], mergedEvent{channel: channel.Number, event: ev})
		}
	}

	ticks := make([]int, 0, len(byTick))
	for tick := range byTick {
		ticks = append(ticks, tick)
	}
	sort.Ints(ticks)

	last := 0
	for _, tick := range ticks {
		if tick > last {
			e.wait(tick - last)
		}
		events := byTick[tick]
		sort.Slice(events, func(i, j int) bool { return events[i].channel < events[j].channel })
		for _, item := range events {
			e.channelEvent(track, item.channel, item.event)
		}
		last = tick
	}
	if track.Length > last {
		e.wait(track.Length - last)
	}
}

func (e *emitter) channelEvent(track *compiledTrack, number int, ev event) {
	if e.activeChannel != number {
		e.line("ch %d", number)
		e.activeChannel = number
	}
	instrument := ""
	for _, channel := range track.Channels {
		if channel.Number == number {
			instrument = channel.Instrument
			break
		}
	}
	if e.preset[number-1] != instrument {
		e.line("ins %s", instrument)
		e.preset[number-1] = instrument
	}
	if ev.Rest {
		e.line("rest")
	} else {
		e.line("note %s", notes.Name(ev.Note))
	}
}

func (e *emitter) wait(ticks int) {
	for ticks > 126 {
		e.line("wait 126")
		ticks -= 126
	}
	if ticks > 0 {
		e.line("wait %d", ticks)
	}
}

func emitPreset(b *strings.Builder, resolved resolvedPreset) {
	p := resolved.Preset
	fmt.Fprintf(b, ".preset %s {\n", resolved.Name)
	fmt.Fprintf(b, "  algo %d\n", p.Algo)
	fmt.Fprintf(b, "  fb %d\n", p.FB)
	fmt.Fprintf(b, "  pan %d\n", p.Pan)
	fmt.Fprintf(b, "  ams %d\n", p.AMS)
	fmt.Fprintf(b, "  pms %d\n", p.PMS)
	for i, op := range p.Ops {
		fmt.Fprintf(b, "  op%d { dt %d, mul %d, tl %d, ar %d, d1r %d, d2r %d, sl %d, rr %d, ssg %d }\n",
			i+1, op.DT, op.MUL, op.TL, op.AR, op.D1R, op.D2R, op.SL, op.RR, op.SSG)
	}
	b.WriteString("}\n\n")
}

func cleanComment(text string) string {
	return strings.NewReplacer("\n", " ", "\r", " ", ";", ":").Replace(text)
}
