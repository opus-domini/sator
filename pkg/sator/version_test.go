package sator_test

import (
	"testing"

	"github.com/opus-domini/sator/pkg/sator"
)

func TestVersionDefaults(t *testing.T) {
	if got := sator.Version(); got != "dev" {
		t.Fatalf("Version() = %q, want %q", got, "dev")
	}
	if got := sator.Commit(); got != "" {
		t.Fatalf("Commit() = %q, want empty string for unstamped build", got)
	}
}
