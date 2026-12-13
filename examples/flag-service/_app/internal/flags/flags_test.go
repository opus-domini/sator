package flags_test

import (
	"testing"
	"time"

	"example.com/flag-service/internal/flags"
)

func TestExpiry(t *testing.T) {
	deadline := time.Date(2030, time.January, 1, 12, 0, 0, 0, time.UTC)
	on := flags.Flag{Enabled: true, ExpiresAt: &deadline}
	for _, tc := range []struct {
		name string
		flag flags.Flag
		at   time.Time
		want bool
	}{
		{"before", on, deadline.Add(-time.Nanosecond), true},
		{"at", on, deadline, false},
		{"after", on, deadline.Add(time.Nanosecond), false},
		{"no deadline", flags.Flag{Enabled: true}, deadline, true},
		{"disabled", flags.Flag{ExpiresAt: &deadline}, deadline.Add(-time.Hour), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.flag.Active(tc.at); got != tc.want {
				t.Fatalf("Active(%v) = %v, want %v", tc.at, got, tc.want)
			}
		})
	}
}
