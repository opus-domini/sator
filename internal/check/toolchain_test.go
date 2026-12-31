package check

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func inspectToolchain(t *testing.T, root, status string) Result {
	t.Helper()
	report, err := Run(t.Context(), root, Options{})
	if err != nil || report.Status != status || len(report.Checks) != 2 {
		t.Fatalf("want %s with two checks, got %+v, err=%v", status, report, err)
	}
	got := report.Checks[1]
	if report.Checks[0].Status != NoCoverage || got.ID != "go.toolchain" || got.Status != status || got.Findings == nil || got.Gaps == nil {
		t.Fatalf("unexpected checks: %+v", report.Checks)
	}
	return got
}

func TestGoToolchain(t *testing.T) {
	for _, tc := range []struct {
		minimum, pin, status string
	}{
		{"1.26.5", "1.26.4", Findings},
		{"1.26.5", "1.26.5", Clean},
		{"1.26.5", "1.26.6", Clean},
		{"1.26.10", "1.26.9", Findings},
		{"1.26.9", "1.26.10", Clean},
		{"1.25", "1.24.99", Findings},
		{"1.25", "1.25.0", Clean},
		{"1.21", "1.20.9", Findings},
		{"1.25.5", "1.26.0", Clean},
	} {
		t.Run(tc.minimum+"/"+tc.pin, func(t *testing.T) {
			root := newModule(t)
			write(t, root, "go.mod", "// comment\nmodule example.org/orders\n\n go "+tc.minimum+" // minimum\n\ntoolchain go1.28.1\n")
			write(t, root, "mise.toml", "[tools]\n'go' = '"+tc.pin+"' # pin\n[env]\ngo = '1.10.1'\n")
			got := inspectToolchain(t, root, tc.status)
			if got.Checked != 1 || len(got.Gaps) != 0 {
				t.Fatalf("expected one completed check, got %+v", got)
			}
			if tc.status == Clean {
				if len(got.Findings) != 0 {
					t.Fatalf("compliant release flagged: %+v", got)
				}
				return
			}
			if len(got.Findings) != 1 {
				t.Fatalf("expected one mismatch: %+v", got)
			}
			f := got.Findings[0]
			if f.Path != "go.mod" || f.Line != 4 || f.Pinned != tc.pin || f.Minimum != tc.minimum || !strings.Contains(f.Message, tc.pin) ||
				!strings.Contains(f.Message, tc.minimum) || !strings.Contains(f.Hint, "mise.toml") {
				t.Fatalf("missing evidence: %+v", f)
			}
		})
	}
}

func TestToolchainInputs(t *testing.T) {
	for _, tc := range []struct{ name, file, status, code string }{
		{"absent", "", NoCoverage, "no_mise"},
		{"unrelated", "[env]\ngo='1.22.1'", NoCoverage, "no_pin"},
		{"wrong case", "[Tools]\ngo='1.22.1'\n[tools]\nGo='1.22.1'", NoCoverage, "no_pin"},
		{"decoy", "text='''\n[tools]\ngo='1.22.1'\n'''", NoCoverage, "no_pin"},
		{"selector", "[tools]\ngo='latest'", NoCoverage, "no_pin"},
		{"two parts", "[tools]\ngo='1.24'", NoCoverage, "no_pin"},
		{"leading zero", "tools.go='1.024.0'", NoCoverage, "no_pin"},
		{"custom", "tools.go='1.24.0-privateValue'", NoCoverage, "no_pin"},
		{"array", "tools.go=['1.24.0','1.25.1']", NoCoverage, "no_pin"},
		{"inline", "tools.go={version='1.24.0'}", NoCoverage, "no_pin"},
		{"dotted", "tools.go = '1.24.9'", Findings, ""},
		{"table", "tools = { go = '1.25.0' }", Clean, ""},
		{"duplicate", "tools.go='1.22.1'\ntools.go='1.27.1'", Incomplete, "invalid_mise"},
		{"broken", "tools.go='1.22.1'\nenv.TOKEN = privateValue", Incomplete, "invalid_mise"},
		{"oversized", "#" + strings.Repeat("x", maxFileBytes), Incomplete, "limit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newModule(t)
			if tc.file != "" {
				write(t, root, "mise.toml", tc.file)
			}
			got := inspectToolchain(t, root, tc.status)
			if tc.code != "" && (got.Checked != 0 || len(got.Findings) != 0 || len(got.Gaps) != 1 ||
				got.Gaps[0].Code != tc.code || got.Gaps[0].Path != "mise.toml") {
				t.Fatalf("unexpected gap: %+v", got)
			}
			raw, err := json.Marshal(got)
			if err != nil || strings.Contains(string(raw), "privateValue") {
				t.Fatalf("unsafe report: %s, %v", raw, err)
			}
		})
	}
}

func TestToolchainMinimum(t *testing.T) {
	for _, directive := range []string{"", "go 1.20.5", "go 1.25rc1"} {
		root := newModule(t)
		write(t, root, "go.mod", "module example.org/orders\n"+directive+"\n")
		write(t, root, "mise.toml", "tools.go='1.19.0'")
		got := inspectToolchain(t, root, NoCoverage)
		if got.Checked != 0 || len(got.Findings) != 0 || len(got.Gaps) != 1 || got.Gaps[0].Code != "no_minimum" || got.Gaps[0].Path != "go.mod" {
			t.Fatalf("unsupported minimum %q: %+v", directive, got)
		}
	}
}

func TestToolchainSymlink(t *testing.T) {
	root := newModule(t)
	write(t, root, "elsewhere.toml", "tools.go='1.20.0'")
	if err := os.Symlink("elsewhere.toml", filepath.Join(root, "mise.toml")); err != nil {
		t.Skipf("cannot create symlink: %v", err)
	}
	got := inspectToolchain(t, root, Incomplete)
	if len(got.Gaps) != 1 || got.Gaps[0].Code != "unreadable" || got.Checked != 0 {
		t.Fatalf("followed symlink: %+v", got)
	}
}
