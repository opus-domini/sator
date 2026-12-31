package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/opus-domini/sator/internal/check"
	"github.com/opus-domini/sator/pkg/sator"
)

func newMapCmd() *cobra.Command {
	var from, languages, pages []string
	cmd := &cobra.Command{
		Use:   "map [dir] --from <package>",
		Short: "Preview a Go import diagram for selected packages",
		Long: "Print Markdown for docs/architecture/overview.md from a Go module (default .).\n" +
			"Name each source relative to the module root. Use . for a root package.\n" +
			"Inspect the proposed arrows before copying the block and its legend.\n" +
			"The printed sator check command verifies these sources, including leaves.\n" +
			"Use --page to include its path in the diagram title and review command.\n" +
			"Use --json to see where each import first appears in the source.\n" +
			"Inspection is offline and reads no existing diagram. No files are changed.",
		Example: "  sator map ./orders --from internal/api\n" +
			"  sator map --from cmd/orders --from internal/cli --lang pt-BR\n" +
			"  sator map --from internal/api --page docs/architecture/api.md\n" +
			"  sator map --from . --json",
		Args: atMostOneArg,
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := moduleDir(args)
			if err != nil {
				return err
			}
			lang := "en"
			if len(languages) > 1 {
				return fmt.Errorf("%w: pass --lang only once", sator.ErrUsage)
			}
			if len(languages) == 1 {
				lang = languages[0]
			}
			switch lang {
			case "en", "pt", "pt-BR":
			default:
				return fmt.Errorf("%w: --lang expects en, pt or pt-BR", sator.ErrUsage)
			}
			if len(from) == 0 {
				return fmt.Errorf("%w: name at least one source with --from", sator.ErrUsage)
			}
			page, err := selectedPage(pages)
			if err != nil {
				return err
			}
			opts := check.PreviewOptions{From: from, Page: page, Portuguese: lang != "en"}
			preview, err := check.Preview(cmd.Context(), dir, opts)
			if errors.Is(err, check.ErrInvalidPage) {
				return fmt.Errorf("%w: %w", sator.ErrUsage, err)
			}
			if errors.Is(err, check.ErrInvalidPackages) {
				return fmt.Errorf("%w: --from: %w", sator.ErrUsage, err)
			}
			if err != nil {
				return err
			}
			if asJSON(cmd) {
				return writeJSON(cmd.OutOrStdout(), preview)
			}
			_, err = io.WriteString(cmd.OutOrStdout(), preview.Markdown)
			return err
		},
	}
	addPageFlag(cmd, &pages, "Include a module-relative .md `path` in the title and review command")
	cmd.Flags().StringArrayVar(&from, "from", nil, "Source package relative to the module root (required, repeatable)")
	cmd.Flags().Func("lang", "Diagram `language` (en, pt or pt-BR, default en)", func(value string) error {
		languages = append(languages, value)
		return nil
	})
	_ = cmd.RegisterFlagCompletionFunc("lang", cobra.FixedCompletions(
		[]string{"en", "pt", "pt-BR"}, cobra.ShellCompDirectiveNoFileComp))
	return cmd
}

func moduleDir(args []string) (string, error) {
	if len(args) == 0 {
		return ".", nil
	}
	if strings.TrimSpace(args[0]) == "" {
		return "", fmt.Errorf("%w: expected a nonempty module directory", sator.ErrUsage)
	}
	return args[0], nil
}
