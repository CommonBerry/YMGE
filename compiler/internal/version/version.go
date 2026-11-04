// Package version holds the toolchain version shared by the Go CLIs.
package version

import (
	_ "embed"
	"strings"
)

// The VERSION file is the single source of truth for the release version.
// CMake reads the same file for the C++ library, so the toolchain and libbym
// can never drift apart.
//
//go:embed VERSION
var raw string

// Version is the human-readable version of the compiler tools and libbym.
var Version = strings.TrimSpace(raw)
