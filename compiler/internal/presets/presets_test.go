package presets

import "testing"

func TestCatalogueValid(t *testing.T) {
	if err := Validate(); err != nil {
		t.Fatalf("catalogue is invalid: %v", err)
	}
}

func TestNamesAreSortedAndComplete(t *testing.T) {
	want := []string{
		"bright_lead", "heavy_bass", "hihat", "kick", "metal",
		"organ", "pad", "pluck", "snare",
	}
	got := Names()
	if len(got) != len(want) {
		t.Fatalf("Names() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Names() = %v, want %v", got, want)
		}
	}
}

func TestEveryStyleIsLookupable(t *testing.T) {
	for _, name := range Names() {
		style, ok := Lookup(name)
		if !ok {
			t.Errorf("Lookup(%q) failed", name)
			continue
		}
		if style.Name != name {
			t.Errorf("Lookup(%q).Name = %q", name, style.Name)
		}
		if err := style.Preset.Validate(); err != nil {
			t.Errorf("style %q: %v", name, err)
		}
	}
}
