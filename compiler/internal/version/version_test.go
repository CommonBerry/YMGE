package version

import (
	"regexp"
	"strings"
	"testing"
)

func TestVersionIsSemver(t *testing.T) {
	if !regexp.MustCompile(`^\d+\.\d+\.\d+([-+][0-9A-Za-z.-]+)?$`).MatchString(Version) {
		t.Fatalf("Version = %q, want semantic version", Version)
	}
	if strings.TrimSpace(raw) != Version {
		t.Fatalf("embedded VERSION = %q, Version = %q", raw, Version)
	}
}
