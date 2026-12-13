package cli

import (
	"sync"

	"github.com/spf13/cobra"
)

var helpTemplateOnce sync.Once

const satorUsageTemplate = `USAGE{{if .Runnable}}
  {{.UseLine}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [command]{{end}}{{if gt (len .Aliases) 0}}

ALIASES
  {{.NameAndAliases}}{{end}}{{if .HasExample}}

EXAMPLES
{{.Example}}{{end}}{{if .HasAvailableSubCommands}}{{$cmds := .Commands}}{{if eq (len .Groups) 0}}

COMMANDS{{range $cmds}}{{if (or .IsAvailableCommand (eq .Name "help"))}}
  {{rpad .Name (commandNamePadding .) }} {{.Short}}{{end}}{{end}}{{else}}{{range $group := .Groups}}

{{.Title}}{{range $cmds}}{{if (and (eq .GroupID $group.ID) (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name (commandNamePadding .) }} {{.Short}}{{end}}{{end}}{{end}}{{if not .AllChildCommandsHaveGroup}}

ADDITIONAL COMMANDS{{range $cmds}}{{if (and (eq .GroupID "") (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name (commandNamePadding .) }} {{.Short}}{{end}}{{end}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

FLAGS
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}

GLOBAL FLAGS
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableSubCommands}}

Run "{{.CommandPath}} [command] --help" for details on a command.{{end}}
`

func applyHelpStyle(root *cobra.Command) {
	helpTemplateOnce.Do(func() {
		cobra.AddTemplateFunc("commandNamePadding", commandNamePadding)
	})
	root.SetUsageTemplate(satorUsageTemplate)
}

func commandNamePadding(cmd *cobra.Command) int {
	const minimum = 14
	padding := minimum
	if cmd == nil || cmd.Parent() == nil {
		return padding
	}
	for _, child := range cmd.Parent().Commands() {
		if !child.IsAvailableCommand() && child.Name() != "help" {
			continue
		}
		if width := len(child.Name()); width > padding {
			padding = width
		}
	}
	return padding
}
