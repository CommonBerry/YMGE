package main

import (
	"testing"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want options
	}{
		{"input only", []string{"song.ymgl"}, options{input: "song.ymgl"}},
		{"flags after input", []string{"song.ymgl", "-o", "song.ymas"}, options{input: "song.ymgl", output: "song.ymas"}},
		{"long output", []string{"--output=song.ymas", "song.ymgl"}, options{input: "song.ymgl", output: "song.ymas"}},
		{"check", []string{"--check", "song.ymgl"}, options{input: "song.ymgl", check: true}},
		{"dump", []string{"song.ymgl", "--dump"}, options{input: "song.ymgl", dump: true}},
		{"bym", []string{"song.ymgl", "--bym"}, options{input: "song.ymgl", bym: true}},
		{"bym dump", []string{"--bym", "--dump", "song.ymgl"}, options{input: "song.ymgl", bym: true, dump: true}},
		{"version alone", []string{"--version"}, options{version: true}},
		{"double dash", []string{"--", "-song.ymgl"}, options{input: "-song.ymgl"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseArgs(test.args)
			if err != nil {
				t.Fatalf("parseArgs: %v", err)
			}
			if got != test.want {
				t.Errorf("parseArgs = %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestParseArgsErrors(t *testing.T) {
	tests := [][]string{
		{},
		{"a.ymgl", "b.ymgl"},
		{"--bogus", "a.ymgl"},
		{"-o"},
	}
	for _, args := range tests {
		if _, err := parseArgs(args); err == nil {
			t.Errorf("parseArgs(%q) succeeded, want error", args)
		}
	}
}

const minimalYmas = `.format 1
.bpm 120
.ticks_per_beat 4
.channels 1

.preset lead {
  algo 4
  fb 4
  pan 3
  op1 { dt 0, mul 1, tl 10, ar 31, d1r 5, d2r 2, sl 1, rr 5, ssg 0 }
  op2 { dt 0, mul 1, tl 10, ar 31, d1r 5, d2r 2, sl 1, rr 5, ssg 0 }
  op3 { dt 0, mul 1, tl 10, ar 31, d1r 5, d2r 2, sl 1, rr 5, ssg 0 }
  op4 { dt 0, mul 1, tl 10, ar 31, d1r 5, d2r 2, sl 1, rr 5, ssg 0 }
}

.entry main

main:
  ch 1
  ins lead
  note C4
  wait 1
  rest
end
`

func TestAssemble(t *testing.T) {
	data, err := assemble([]byte(minimalYmas))
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if len(data) < 36 || string(data[:4]) != "BYM1" {
		t.Fatalf("encoded file has no BYM1 header: % x", data)
	}
}

func TestAssembleRejectsInvalidYmas(t *testing.T) {
	if _, err := assemble([]byte(".format 1\n")); err == nil {
		t.Fatal("assemble accepted invalid .ymas")
	}
}
