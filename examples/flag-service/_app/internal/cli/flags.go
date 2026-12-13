package cli

import (
	"errors"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"example.com/flag-service/internal/flags"
	"example.com/flag-service/internal/storage/sqlite"
)

func newFlagCmd(now func() time.Time) *cobra.Command {
	var db string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "flag KEY",
		Short: "Check whether a flag is active",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			store, err := sqlite.Open(ctx, db)
			if err != nil {
				return errors.New("could not open flag database")
			}
			defer func() { _ = store.Close() }()
			active, err := flags.Evaluate(ctx, store, args[0], now())
			if errors.Is(err, flags.ErrNotFound) {
				return flags.ErrNotFound
			}
			if err != nil {
				return errors.New("lookup failed")
			}
			if asJSON {
				return writeJSON(cmd.OutOrStdout(), map[string]bool{"active": active})
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), active)
			return err
		},
	}
	cmd.Flags().StringVar(&db, "db", "flag-service.db", "SQLite database path")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print the decision as JSON")
	return cmd
}
