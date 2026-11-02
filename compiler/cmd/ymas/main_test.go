package main

import "testing"

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want options
	}{
		{"input only", []string{"song.ymas"}, options{input: "song.ymas"}},
		{"flags after input", []string{"song.ymas", "-o", "song.bym"}, options{input: "song.ymas", output: "song.bym"}},
		{"long output", []string{"--output=song.bym", "song.ymas"}, options{input: "song.ymas", output: "song.bym"}},
		{"check", []string{"--check", "song.ymas"}, options{input: "song.ymas", check: true}},
		{"dump", []string{"song.ymas", "--dump"}, options{input: "song.ymas", dump: true}},
		{"version alone", []string{"--version"}, options{version: true}},
		{"double dash", []string{"--", "-song.ymas"}, options{input: "-song.ymas"}},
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
		{"a.ymas", "b.ymas"},
		{"--bogus", "a.ymas"},
		{"-o"},
	}
	for _, args := range tests {
		if _, err := parseArgs(args); err == nil {
			t.Errorf("parseArgs(%q) succeeded, want error", args)
		}
	}
}
