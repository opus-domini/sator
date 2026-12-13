package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/opus-domini/sator/pkg/sator"
)

func newCompletionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "completion [bash|zsh|fish]",
		Short: "Generate shell completion scripts",
		Long: "Emit shell completion scripts to stdout for bash, zsh, or fish.\n" +
			"The release installer writes XDG completion files automatically, or you can\n" +
			"redirect stdout to your shell's completion directory.\n\n" +
			"EXIT CODES:\n" +
			"  0   Completion script emitted to stdout\n" +
			"  64  Missing or unsupported shell argument (or --json)",
		Example:   "  sator completion bash\n  sator completion zsh\n  sator completion fish",
		ValidArgs: []string{"bash", "zsh", "fish"},
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return fmt.Errorf("%w: %s requires exactly 1 shell argument (bash, zsh, or fish)", sator.ErrUsage, cmd.CommandPath())
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			root := cmd.Root()
			out := cmd.OutOrStdout()
			switch args[0] {
			case "bash":
				return root.GenBashCompletionV2(out, true)
			case "zsh":
				return root.GenZshCompletion(out)
			case "fish":
				return root.GenFishCompletion(out, true)
			default:
				return fmt.Errorf("%w: unsupported shell %q (expected bash, zsh, or fish)", sator.ErrUsage, args[0])
			}
		},
	}
}
