// Package flags owns the expiry policy shared by HTTP and the CLI.
package flags

import (
	"context"
	"errors"
	"time"
)

// ErrNotFound distinguishes an unknown key from a disabled flag.
var ErrNotFound = errors.New("flag not found")

// Flag is enabled until its optional, exclusive deadline.
type Flag struct {
	Enabled   bool
	ExpiresAt *time.Time
}

// Active reports whether the flag is enabled at the supplied instant.
func (f Flag) Active(now time.Time) bool {
	return f.Enabled && (f.ExpiresAt == nil || now.Before(*f.ExpiresAt))
}

// Reader is the only storage operation evaluation needs.
type Reader interface {
	Find(ctx context.Context, key string) (Flag, error)
}

// Evaluate looks up a flag and applies the policy at the observation time.
func Evaluate(ctx context.Context, reader Reader, key string, now time.Time) (bool, error) {
	f, err := reader.Find(ctx, key)
	if err != nil {
		return false, err
	}
	return f.Active(now), nil
}
