package cli

import (
	"runtime"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestInspectionDirectoryErrors(t *testing.T) {
	t.Chdir(t.TempDir())
	putModuleFile(t, "go.mod", "module example.org/orders\n")
	putModuleFile(t, "main.go", "package main\n")
	for _, control := range []string{"", "\n", "\r", "\t", "\x1b", "\u2028", "\xff"} {
		name := "invalid" + control + "Root"
		paths := []string{name + "-missing"}
		if runtime.GOOS == "linux" || (runtime.GOOS != "windows" && utf8.ValidString(name)) {
			putModuleFile(t, name, "regular file")
			paths = append(paths, name, name+"/child")
		}
		for _, bad := range paths {
			for _, tc := range []struct {
				side string
				args []string
			}{
				{"", []string{"check", bad}},
				{"", []string{"inspect", bad}},
				{"", []string{"map", "--from", ".", bad}},
				{"", []string{"impact", ".", bad}},
				{"", []string{"why", ".", "api", bad}},
				{"base: ", []string{"why", ".", "api", "--base", bad}},
				{"head: ", []string{"why", ".", "api", "--base", ".", bad}},
				{"base: ", []string{"review", "--base", bad}},
				{"head: ", []string{"review", "--base", ".", bad}},
				{"base: ", []string{"affected", "--base", bad}},
				{"head: ", []string{"affected", "--base", ".", bad}},
			} {
				out, stderr := runCLIForDoc(t, exitGeneric, tc.args...)
				var env cliErrorEnvelope
				stackCLI(t, exitGeneric, &env, tc.args...)
				msg := env.Error.Message
				prefix := tc.side + "open module directory " + strconv.Quote(bad) + ": "
				if out != "" || env.OK || env.Error.Code != errCodeOperational || env.Error.ExitCode != exitGeneric ||
					stderr != "Error: "+msg+"\n" || !strings.HasPrefix(msg, prefix) || len(msg) == len(prefix) ||
					!utf8.ValidString(msg) || strings.ContainsAny(msg, "\n\r\t\x1b\u2028") || strings.Count(msg, "Root") != 1 {
					t.Errorf("bad directory diagnostic for %q: stdout %q, stderr %q, JSON %+v", tc.args, out, stderr, env)
				}
			}
		}
	}
}
