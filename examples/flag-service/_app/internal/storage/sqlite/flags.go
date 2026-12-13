package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"example.com/flag-service/internal/flags"
)

var _ flags.Reader = (*Store)(nil)

// Find reads a flag with an optional Unix timestamp in seconds.
func (s *Store) Find(ctx context.Context, key string) (flags.Flag, error) {
	var f flags.Flag
	var expiry sql.NullInt64
	row := s.db.QueryRowContext(ctx, "SELECT enabled, expires_at FROM flags WHERE key = ?", key)
	if err := row.Scan(&f.Enabled, &expiry); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return flags.Flag{}, flags.ErrNotFound
		}
		return flags.Flag{}, fmt.Errorf("read flag: %w", err)
	}
	if expiry.Valid {
		at := time.Unix(expiry.Int64, 0).UTC()
		f.ExpiresAt = &at
	}
	return f, nil
}
