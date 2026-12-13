package cli

import (
	"fmt"
	"strings"
	"sync"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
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
  {{rpad .Name (commandNamePadding .) }} {{.Short}}{{end}}{{end}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}{{localFlagSections .}}{{end}}{{if .HasAvailableInheritedFlags}}

GLOBAL FLAGS
{{flagUsages .InheritedFlags}}{{end}}{{if .HasAvailableSubCommands}}

Run "{{.CommandPath}} [command] --help" for details on a command.{{end}}
`

type flagGroup struct {
	title string
	names []string
}

var newFlagGroups = []flagGroup{
	{
		title: "PROJECT FLAGS",
		names: []string{"stack", "dir", "module", "author", "description", "go-version", "git-init"},
	},
	{
		title: "GO CAPABILITY FLAGS",
		names: []string{"cli", "api", "storage", "web", "daemon", "omarchy"},
	},
	{
		title: "LANGUAGE FLAGS",
		names: []string{"lang", "docs-lang", "specs-lang"},
	},
	{
		title: "MODE AND SAFETY FLAGS",
		names: []string{"dry-run", "force", "interactive", "non-interactive", "help"},
	},
}

func applyHelpStyle(root *cobra.Command) {
	helpTemplateOnce.Do(func() {
		cobra.AddTemplateFunc("commandNamePadding", commandNamePadding)
		cobra.AddTemplateFunc("flagUsages", flagUsages)
		cobra.AddTemplateFunc("localFlagSections", localFlagSections)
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

func localFlagSections(cmd *cobra.Command) string {
	flags := cmd.LocalFlags()
	if cmd.Name() != "new" {
		return "\n\nFLAGS\n" + flagUsages(flags)
	}
	width := maxFlagNameWidth(flags)
	seen := map[string]bool{}
	var b strings.Builder
	for _, group := range newFlagGroups {
		var rows []string
		for _, name := range group.names {
			f := flags.Lookup(name)
			if f == nil || f.Hidden {
				continue
			}
			seen[name] = true
			rows = append(rows, formatFlagLine(f, width))
		}
		if len(rows) == 0 {
			continue
		}
		b.WriteString("\n\n")
		b.WriteString(group.title)
		b.WriteByte('\n')
		b.WriteString(strings.Join(rows, "\n"))
	}
	var extra []string
	flags.VisitAll(func(f *pflag.Flag) {
		if f.Hidden || seen[f.Name] {
			return
		}
		extra = append(extra, formatFlagLine(f, width))
	})
	if len(extra) > 0 {
		b.WriteString("\n\nOTHER FLAGS\n")
		b.WriteString(strings.Join(extra, "\n"))
	}
	return b.String()
}

// flagUsages lists the visible flags of a set, one aligned line each. Sator formats
// the lines itself so help does not change across flag library versions (for example
// pflag 1.1.0 appending "[=true|false]" to every boolean flag).
func flagUsages(flags *pflag.FlagSet) string {
	width := maxFlagNameWidth(flags)
	var lines []string
	flags.VisitAll(func(flag *pflag.Flag) {
		if flag.Hidden {
			return
		}
		lines = append(lines, formatFlagLine(flag, width))
	})
	return strings.Join(lines, "\n")
}

func maxFlagNameWidth(flags *pflag.FlagSet) int {
	width := 0
	flags.VisitAll(func(flag *pflag.Flag) {
		if flag.Hidden {
			return
		}
		name, _ := flagNameAndUsage(flag)
		width = max(width, len(name))
	})
	return width
}

func formatFlagLine(flag *pflag.Flag, width int) string {
	name, usage := flagNameAndUsage(flag)
	return strings.TrimRight(fmt.Sprintf("%-*s   %s", width, name, usage), " ")
}

func flagNameAndUsage(flag *pflag.Flag) (name, usage string) {
	name = "      --" + flag.Name
	if flag.Shorthand != "" {
		name = "  -" + flag.Shorthand + ", --" + flag.Name
	}
	valueName, usage := pflag.UnquoteUsage(flag)
	if valueName != "" {
		name += " " + valueName
	}
	switch flag.DefValue {
	case "", "false", "0", "[]":
	default:
		format := " (default %s)"
		if flag.Value.Type() == "string" {
			format = " (default %q)"
		}
		usage += fmt.Sprintf(format, flag.DefValue)
	}
	return name, usage
}
