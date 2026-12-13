// Package sator exposes build metadata and sentinel errors for the sator CLI.
// It stays dependency-free and never imports internal packages.
package sator

import "errors"

var (
	version = "dev"
	commit  = ""
)

// ErrUsage marks invalid user input, arguments, or flags (mapped to exit code 64).
var ErrUsage = errors.New("usage error")

// Version returns the build version stamped via ldflags, defaulting to "dev".
func Version() string {
	if version == "" {
		return "dev"
	}
	return version
}

// Commit returns the short VCS commit stamped via ldflags, if any.
func Commit() string {
	return commit
}
