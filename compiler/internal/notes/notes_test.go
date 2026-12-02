package notes

import "testing"

func TestParseTable(t *testing.T) {
	tests := []struct {
		name string
		op   byte
	}{
		{"C0", 0x10},
		{"A4", 0x49},
		{"a4", 0x49},
		{"C#4", 0x41},
		{"Db4", 0x41},
		{"Cb4", 0x3F},
		{"B#3", 0x40},
		{"G6", 0x5F},
		{"E7", 0x68},
		{"G7", 0x6B},
		{"A#7", 0x6E},
	}
	for _, test := range tests {
		op, err := Parse(test.name)
		if err != nil {
			t.Fatalf("Parse(%q): %v", test.name, err)
		}
		if op != test.op {
			t.Errorf("Parse(%q) = 0x%02X, want 0x%02X", test.name, op, test.op)
		}
	}
}

func TestParseInvalid(t *testing.T) {
	for _, name := range []string{"", "C", "C#", "H4", "E9", "C-1", "C##4", "C10"} {
		if _, err := Parse(name); err == nil {
			t.Errorf("Parse(%q) succeeded, want error", name)
		}
	}
}

func TestTableRoundTrip(t *testing.T) {
	for id, info := range Table {
		if want := byte(OpBase + id); info.Op != want {
			t.Errorf("Table[%d].Op = 0x%02X, want 0x%02X", id, info.Op, want)
		}
		if got := Name(info.Op); got != info.Name {
			t.Errorf("Name(0x%02X) = %q, want %q", info.Op, got, info.Name)
		}
		op, err := Parse(info.Name)
		if err != nil {
			t.Fatalf("Parse(%q): %v", info.Name, err)
		}
		if op != info.Op {
			t.Errorf("Parse(%q) = 0x%02X, want 0x%02X", info.Name, op, info.Op)
		}
	}
}

func TestA4(t *testing.T) {
	info, ok := Lookup(0x49)
	if !ok {
		t.Fatal("Lookup(0x49) failed")
	}
	if info.Name != "A4" || info.Block != 4 || info.Fnum != 1082 {
		t.Errorf("A4 = %+v, want name A4 block 4 fnum 1082", info)
	}
}
