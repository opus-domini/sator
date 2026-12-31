package cli

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/sator/internal/check"
)

const overviewPath = "docs/architecture/overview.md"

func checkJSON(t *testing.T, exit int, args ...string) (check.Report, string) {
	t.Helper()
	text, stderr := runCLIForDoc(t, exit, args...)
	var report check.Report
	if err := json.Unmarshal([]byte(text), &report); err != nil || stderr != "" || report.Module == "" || len(report.Checks) == 0 {
		t.Fatalf("expected one report on stdout: %q, stderr=%q, error=%v", text, stderr, err)
	}
	return report, text
}

func TestCheckGeneratedProjects(t *testing.T) {
	// Exercise all six switches in both languages and vary the concrete adapter.
	stores := []string{"sqlite", "postgres", "mysql", "mariadb"}
	for _, lang := range []string{"en", "pt-BR"} {
		for mask := range 64 {
			t.Run(fmt.Sprintf("%s/%02d", lang, mask), func(t *testing.T) {
				root := filepath.Join(t.TempDir(), "orders-api")
				args := []string{"new", "orders-api", "--module", "example.org/shop/v2", "--dir", root, "--docs-lang", lang}
				for bit, flag := range []string{"--cli", "--api", "--daemon", "--web", "--omarchy", "--storage=" + stores[mask%len(stores)]} {
					if mask&(1<<bit) != 0 {
						args = append(args, flag)
					}
				}
				runCLIForDoc(t, exitOK, args...)
				page, err := os.ReadFile(filepath.Join(root, overviewPath))
				if err != nil {
					t.Fatal(err)
				}
				t.Setenv("PATH", "")
				want := strings.Count(string(page), " --> ")
				checkStarterSelection(t, root, string(page), want)
				report, _ := checkJSON(t, exitOK, "check", root, "--json")
				if len(report.Checks) != 2 || report.Checks[1].ID != "go.toolchain" ||
					report.Checks[1].Status != check.Clean || report.Checks[1].Checked != 1 {
					t.Fatalf("generated toolchain was not verified: %+v", report)
				}
				r := report.Checks[0]
				if want == 0 || report.Status != check.Clean || report.Module != "example.org/shop/v2" ||
					r.ID != "go.direct-import" || r.Checked != want || len(r.Gaps)+len(r.Findings) != 0 {
					t.Fatalf("expected all %d solid claims in %v, got %+v", want, args, report)
				}
			})
		}
	}
}

// Compare the documented selection with the files on disk, independently of
// the template's list of capabilities and of the nodes drawn in the diagram.
func checkStarterSelection(t *testing.T, root, page string, arrows int) {
	t.Helper()
	_, rest, found := strings.Cut(page, "```bash\nsator check ")
	line, _, closed := strings.Cut(rest, "\n```")
	if !found || !closed {
		t.Fatal("no complete review command")
	}
	line = strings.ReplaceAll(line, "\\\n", "")
	if strings.ContainsAny(line, "\r\n") {
		t.Fatal("unescaped newline in the review command")
	}
	options := strings.Fields(line)
	dirs := map[string]bool{}
	err := fs.WalkDir(os.DirFS(root), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && name != "." && strings.HasPrefix(d.Name(), ".") {
			return fs.SkipDir
		}
		if d.Type().IsRegular() && strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
			dirs[path.Dir(name)] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	args := append([]string{"check", root, "--json"}, options...)
	report, raw := checkJSON(t, exitOK, args...)
	r := report.Checks[0]
	if len(report.Checks) != 1 || r.Status != check.Clean || !slices.Equal(r.Exact, slices.Sorted(maps.Keys(dirs))) ||
		r.Checked != arrows+len(dirs) {
		t.Fatalf("expected %d arrows plus %v, got %s", arrows, dirs, raw)
	}
}

func TestStarterAdapterArrow(t *testing.T) {
	for _, tc := range []struct{ lang, verb string }{{"en", "opens"}, {"pt-BR", "abre"}} {
		t.Run(tc.lang, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "orders")
			runCLIForDoc(t, exitOK, "new", "orders", "--dir", root, "--api", "--storage", "--docs-lang", tc.lang)
			t.Setenv("PATH", "")
			page := string(stackRead(t, root, overviewPath))
			args := []string{"check", root, "--exact", "cmd/orders", "--json"}
			_, clean := checkJSON(t, exitOK, args...)
			edit := func(data string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(root, overviewPath), []byte(data), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			edit(strings.Replace(page, "CMD --> ADAPTER", `CMD -. "`+tc.verb+`" .-> ADAPTER`, 1))
			partial, _ := checkJSON(t, exitOK, "check", root, "--only", "go.direct-import", "--json")
			if partial.Checks[0].Checked != 4 {
				t.Fatalf("unexpected partial coverage: %+v", partial)
			}
			missing, raw := checkJSON(t, exitGeneric, args...)
			r := missing.Checks[0]
			if r.Status != check.Findings || r.Checked != 5 || len(r.Findings) != 1 || r.Findings[0].Path != "cmd/orders/main.go" ||
				r.Findings[0].From != "cmd/orders" || r.Findings[0].To != "internal/storage/sqlite" {
				t.Fatal(raw)
			}
			edit(page)
			if _, restored := checkJSON(t, exitOK, args...); restored != clean {
				t.Fatal("restoring the arrow changed the result")
			}
		})
	}
}

func TestCheckToolchainCoverage(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	if err := os.WriteFile("go.mod", []byte("module example.org/orders\n\ngo 1.25.5\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	review := func(config string, exit int, status string) (check.Result, string, string) {
		t.Helper()
		if err := os.WriteFile("mise.toml", []byte(config), 0o600); err != nil {
			t.Fatal(err)
		}
		report, raw := checkJSON(t, exit, "check", "--json")
		out, stderr := runCLIForDoc(t, exit, "check")
		heading := "example.org/orders · " + strings.ReplaceAll(status, "_", " ")
		if status == check.Clean {
			heading += " · go.toolchain only"
		}
		if !strings.HasPrefix(out, heading+"\n") || !strings.Contains(out, "sator check --help") || strings.Contains(raw, "sator check --help") {
			t.Fatalf("unexpected coverage summary: %s, %s", out, raw)
		}
		if report.Status != status || len(report.Checks) != 2 || report.Checks[0].Status != check.NoCoverage ||
			report.Checks[1].Status != status || stderr != "" || !strings.Contains(out, "go.direct-import · no coverage") ||
			!strings.Contains(out, "go.toolchain · "+strings.ReplaceAll(status, "_", " ")) {
			t.Fatalf("unexpected report: %s, text=%q, stderr=%q", raw, out, stderr)
		}
		return report.Checks[1], out, raw
	}
	review("tools.go = '1.26.0'", exitOK, check.Clean)
	selected, stderr := runCLIForDoc(t, exitOK, "check", "--only", "go.toolchain")
	if stderr != "" || !strings.HasPrefix(selected, "example.org/orders · clean\n") || strings.Contains(selected, "sator check --help") {
		t.Fatalf("wrong focused summary: %s, %s", selected, stderr)
	}
	review("tools.go = 'latest'", exitGeneric, check.NoCoverage)
	r, out, raw := review("tools.go = '1.25.4'", exitGeneric, check.Findings)
	if len(r.Findings) != 1 || r.Findings[0].Pinned != "1.25.4" || r.Findings[0].Minimum != "1.25.5" ||
		!strings.Contains(out, "go.mod:3") || !strings.Contains(out, r.Findings[0].Message) ||
		!strings.Contains(out, r.Findings[0].Hint) || strings.Contains(raw, `"from"`) || strings.Contains(raw, `"to"`) {
		t.Fatalf("wrong toolchain evidence: %s, text=%q", raw, out)
	}
	_, out, raw = review("tools.go = '1.25.4'\nenv.SECRET = privateValue", exitGeneric, check.Incomplete)
	if strings.Contains(out+raw, "privateValue") {
		t.Fatal("revealed malformed TOML data")
	}
}

func TestCheckMixedResults(t *testing.T) {
	root := filepath.Join(t.TempDir(), "orders")
	runCLIForDoc(t, exitOK, "new", "orders", "--api", "--dir", root)
	t.Chdir(root)
	t.Setenv("PATH", "")
	original, err := os.ReadFile(overviewPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ arrow, toml, status, imports, pin string }{
		{"HEALTH", "tools.go='1.99.0'", check.Clean, check.Clean, check.Clean},
		{"UNKNOWN", "tools.go='1.99.0'", check.Incomplete, check.Incomplete, check.Clean},
		{"CMD", "tools.go='1.21.0'", check.Findings, check.Findings, check.Findings},
		{"UNKNOWN", "tools.go='1.21.0'", check.Incomplete, check.Incomplete, check.Findings},
		{"CMD", "tools.go=", check.Incomplete, check.Findings, check.Incomplete},
		{"HEALTH", "tools.go='latest'", check.Clean, check.Clean, check.NoCoverage},
		{"CMD", "tools.go='latest'", check.Findings, check.Findings, check.NoCoverage},
	} {
		changed := strings.Replace(string(original), "API --> HEALTH", "API --> "+tc.arrow, 1)
		if err := os.WriteFile(overviewPath, []byte(changed), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile("mise.toml", []byte(tc.toml), 0o600); err != nil {
			t.Fatal(err)
		}
		exit := exitGeneric
		if tc.status == check.Clean {
			exit = exitOK
		}
		got, _ := checkJSON(t, exit, "check", "--json")
		if got.Status != tc.status || len(got.Checks) != 2 || got.Checks[0].Status != tc.imports || got.Checks[1].Status != tc.pin {
			t.Fatalf("wrong scope for %+v: %+v", tc, got)
		}
		text, stderr := runCLIForDoc(t, exit, "check")
		heading := got.Module + " · " + tc.status
		if tc.status == check.Clean && tc.pin == check.NoCoverage {
			heading += " · go.direct-import only"
		}
		if stderr != "" || !strings.HasPrefix(text, heading+"\n") || strings.Contains(text, "sator check --help") {
			t.Fatalf("wrong headline or guidance for %+v: %q, %q", tc, text, stderr)
		}
		for _, r := range got.Checks {
			if (r.Status == check.Findings) != (len(r.Findings) == 1) || (r.Status == check.Incomplete && len(r.Gaps) != 1) {
				t.Fatalf("lost evidence: %+v", got)
			}
		}
	}
}

func TestCheckAfterHandoff(t *testing.T) {
	root := filepath.Join(t.TempDir(), "project with spaces")
	runCLIForDoc(t, exitOK, "new", "orders", "--api", "--dir", root, "--module", "example.org/orders", "--lang", "en")
	// Remove generator-adjacent evidence and force a stale claim in a real overview.
	if err := os.Remove(filepath.Join(root, ".faber.json")); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	t.Setenv("PATH", "")
	t.Setenv("SATOR_MODULE_PREFIX", "invalid value")
	report, first := checkJSON(t, exitOK, "--json", "check")
	if report.Status != check.Clean || report.Checks[0].Checked != 3 {
		t.Fatalf("initial review: %+v", report)
	}
	_, second := checkJSON(t, exitOK, "check", root, "--json")
	if first != second || strings.Contains(first, root) {
		t.Fatalf("working directory changed the report: %s / %s", first, second)
	}
	original, err := os.ReadFile(overviewPath)
	if err != nil {
		t.Fatal(err)
	}
	changed := strings.Replace(string(original), "API --> HEALTH", "API --> CMD", 1)
	if err := os.WriteFile(overviewPath, []byte(changed), 0o600); err != nil {
		t.Fatal(err)
	}
	bad, raw := checkJSON(t, exitGeneric, "check", "--json")
	if bad.Status != check.Findings || len(bad.Checks[0].Findings) != 1 || strings.Contains(raw, "\"error\"") {
		t.Fatalf("unexpected findings report: %s", raw)
	}
	f := bad.Checks[0].Findings[0]
	if f.From != "internal/api" || f.To != "cmd/orders" || f.Path != overviewPath || f.Line <= 0 || f.Hint == "" {
		t.Fatalf("incomplete evidence: %+v", f)
	}
	out, stderr := runCLIForDoc(t, exitGeneric, "check")
	if stderr != "" || !strings.Contains(out, fmt.Sprintf("%s:%d", overviewPath, f.Line)) || !strings.Contains(out, f.Hint) || !strings.Contains(out, f.Message) {
		t.Fatalf("human evidence diverges from JSON: %q, stderr=%q", out, stderr)
	}
	after, err := os.ReadFile(overviewPath)
	if err != nil || string(after) != changed {
		t.Fatalf("review changed the page: %v", err)
	}
	if _, err := os.Lstat(".faber.json"); !os.IsNotExist(err) {
		t.Fatal("review wrote a manifest")
	}

	if err := os.WriteFile(overviewPath, []byte(strings.Replace(changed, "API --> CMD", "API --> UNKNOWN", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	partial, _ := checkJSON(t, exitGeneric, "check", "--json")
	if partial.Status != check.Incomplete || len(partial.Checks[0].Gaps) != 1 || len(partial.Checks[0].Findings) != 0 {
		t.Fatalf("unexpected partial result: %+v", partial)
	}
	out, stderr = runCLIForDoc(t, exitGeneric, "check")
	if stderr != "" || !strings.Contains(out, partial.Checks[0].Gaps[0].Message) {
		t.Fatalf("missing gap: %q %q", out, stderr)
	}
}

func TestCheckUsageAndCoverage(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, tc := range []struct {
		args []string
		exit int
		code string
	}{
		{[]string{"check", "--json"}, 1, "operational_error"},
		{[]string{"check", "--force", "--json"}, 64, "usage_error"},
		{[]string{"check", "--dir", "--json"}, 64, "usage_error"},
		{[]string{"--json", "check", ".", "other"}, 64, "usage_error"},
		{[]string{"check", "--json", "  "}, 64, "usage_error"},
	} {
		out, stderr := runCLIForDoc(t, tc.exit, tc.args...)
		var envelope cliErrorEnvelope
		if err := json.Unmarshal([]byte(out), &envelope); err != nil || stderr != "" || envelope.OK || envelope.Error.Code != tc.code || envelope.Error.ExitCode != tc.exit {
			t.Fatalf("bad error envelope for %v: %q %q", tc.args, out, stderr)
		}
	}
	if err := os.WriteFile("go.mod", []byte("module local\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	empty, _ := checkJSON(t, exitGeneric, "check", "--json")
	if empty.Status != check.NoCoverage || empty.Checks[0].Checked != 0 || len(empty.Checks[0].Gaps) != 1 || empty.Checks[0].Gaps[0].Code != "no_overview" {
		t.Fatalf("no evidence must not pass: %+v", empty)
	}
	if err := os.WriteFile("go.mod", []byte("invalid privateValue\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, stderr := runCLIForDoc(t, exitGeneric, "check", "--json")
	if stderr != "" || strings.Contains(out, "privateValue") || !strings.Contains(out, "operational_error") {
		t.Fatalf("unsafe parse error: %q", out)
	}
}

func TestCheckOnly(t *testing.T) {
	root := filepath.Join(t.TempDir(), "orders")
	runCLIForDoc(t, exitOK, "new", "orders", "--api", "--storage", "--dir", root)
	t.Chdir(root)
	t.Setenv("PATH", "")
	page, err := os.ReadFile(overviewPath)
	if err != nil {
		t.Fatal(err)
	}
	imports := func(exit int, status string, checked int) string {
		t.Helper()
		report, raw := checkJSON(t, exit, "check", "--only", "go.direct-import", "--json")
		if report.Status != status || len(report.Checks) != 1 || strings.Contains(raw, "go.toolchain") {
			t.Fatalf("wrong selection: %s", raw)
		}
		r := report.Checks[0]
		if r.Status != status || r.ID != "go.direct-import" || r.Checked != checked {
			t.Fatalf("bad import result: %+v", r)
		}
		body, stderr := runCLIForDoc(t, exit, "check", root, "--only=go.direct-import")
		if strings.Contains(body, "sator check --help") != (status == check.NoCoverage) ||
			strings.Contains(raw, "sator check --help") || !strings.HasPrefix(body, report.Module+" · "+strings.ReplaceAll(status, "_", " ")+"\n") {
			t.Fatalf("wrong import coverage guidance: %q, %q", body, raw)
		}
		if stderr != "" || strings.Contains(body, "go.toolchain") ||
			!strings.Contains(body, "go.direct-import · "+strings.ReplaceAll(status, "_", " ")) {
			t.Fatalf("wrong text selection: %q, %q", body, stderr)
		}
		return raw
	}
	initial := imports(exitOK, check.Clean, 5)
	for _, tc := range []struct {
		before, after, status, evidence string
		checked                         int
	}{
		{"API --> HEALTH", "API --> ADAPTER", check.Findings, "internal/storage/sqlite", 5},
		{"API --> HEALTH", "API --> UNKNOWN", check.Incomplete, "unknown_node", 4},
		{"accTitle: Go imports", "accTitle: Service parts", check.NoCoverage, "no_diagram", 0},
	} {
		if err := os.WriteFile(overviewPath, []byte(strings.Replace(string(page), tc.before, tc.after, 1)), 0o600); err != nil {
			t.Fatal(err)
		}
		if raw := imports(exitGeneric, tc.status, tc.checked); !strings.Contains(raw, tc.evidence) {
			t.Fatalf("missing evidence %q: %s", tc.evidence, raw)
		}
	}
	if err := os.Remove(overviewPath); err != nil {
		t.Fatal(err)
	}
	if raw := imports(exitGeneric, check.NoCoverage, 0); !strings.Contains(raw, "no_overview") {
		t.Fatalf("missing overview not identified: %s", raw)
	}
	all, _ := checkJSON(t, exitOK, "check", "--json")
	if len(all.Checks) != 2 || all.Checks[0].Status != check.NoCoverage || all.Checks[1].Checked != 1 {
		t.Fatalf("default changed: %+v", all)
	}

	// A directory in place of the document would make a combined review incomplete.
	if err := os.Mkdir(overviewPath, 0o700); err != nil {
		t.Fatal(err)
	}
	pin, raw := checkJSON(t, exitOK, "--json", "check", "--only=go.toolchain", root)
	if len(pin.Checks) != 1 || pin.Checks[0].ID != "go.toolchain" || pin.Checks[0].Checked != 1 || strings.Contains(raw, "go.direct-import") {
		t.Fatalf("wrong toolchain scope: %s", raw)
	}
	if err := os.Remove(overviewPath); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(overviewPath, page, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("mise.toml", []byte("tools.go ="), 0o600); err != nil {
		t.Fatal(err)
	}
	if restored := imports(exitOK, check.Clean, 5); restored != initial {
		t.Fatal("restored review differs with an unrelated broken pin")
	}
}

func TestCheckOnlyUsage(t *testing.T) {
	t.Chdir(t.TempDir()) // Bad selectors must fail before looking for go.mod.
	for _, flags := range [][]string{
		{"--only"}, {"--only="}, {"--only", "go"}, {"--only=Go.Toolchain"},
		{"--only", "go.direct-import,go.toolchain"},
		{"--only", "go.toolchain", "--only", "go.direct-import"},
		{"--only=go.toolchain", "--only=go.toolchain"},
	} {
		out, stderr := runCLIForDoc(t, exitUsage, append([]string{"check", "--json"}, flags...)...)
		var envelope cliErrorEnvelope
		if err := json.Unmarshal([]byte(out), &envelope); err != nil || stderr != "" || envelope.OK ||
			envelope.Error.Code != "usage_error" || envelope.Error.ExitCode != 64 || !strings.Contains(envelope.Error.Message, "--only") {
			t.Fatalf("wrong usage error for %v: %s, stderr=%q", flags, out, stderr)
		}
	}
	out, stderr := runCLIForDoc(t, exitUsage, "check", "--only", "--json")
	var envelope cliErrorEnvelope
	if err := json.Unmarshal([]byte(out), &envelope); err != nil || stderr != "" || envelope.Error.ExitCode != 64 {
		t.Fatalf("missing ID swallowed --json: %q, stderr=%q", out, stderr)
	}
}

func TestCheckOnlyCompletion(t *testing.T) {
	out, _ := runCLIForDoc(t, exitOK, "__complete", "check", "--only", "")
	if out != "go.direct-import\ngo.toolchain\n:4\n" {
		t.Fatalf("expected both IDs and no file completion, got %q", out)
	}
	out, _ = runCLIForDoc(t, exitOK, "__complete", "check", "--o")
	if !strings.Contains(out, "--only") {
		t.Fatal("missing initial --only option")
	}
	for _, used := range [][]string{{"--only", "go.toolchain"}, {"--only=go.direct-import"}} {
		args := append([]string{"__complete", "check"}, used...)
		out, stderr := runCLIForDoc(t, exitOK, append(args, "--o")...)
		if out != ":4\n" || strings.Contains(stderr, "[Error]") {
			t.Fatalf("unexpected completion after %v: %q, stderr=%q", used, out, stderr)
		}
	}
}
