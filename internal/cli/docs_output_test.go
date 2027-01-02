package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/opus-domini/sator/internal/scaffold"
	"github.com/opus-domini/sator/internal/spec"
)

var (
	docExamplePath = regexp.MustCompile(`/(?:home/you|path/to)/[a-z0-9-]+`)
)

func runCLIForDoc(t *testing.T, wantCode int, args ...string) (stdout, stderr string) {
	t.Helper()
	var out, errBuf bytes.Buffer
	got := execute(t.Context(), strings.NewReader(""), &out, &errBuf, args, defaultDeps())
	if got != wantCode {
		t.Fatalf("sator %v exited %d, want %d\nstdout:\n%s\nstderr:\n%s", args, got, wantCode, out.String(), errBuf.String())
	}
	return out.String(), errBuf.String()
}

func normalizeDocOutput(text, project string) []string {
	text = strings.ReplaceAll(text, project, "<target>")
	text = docExamplePath.ReplaceAllString(text, "<target>")
	return strings.Split(strings.TrimRight(text, "\n"), "\n")
}

// extractFencedAfter returns the text inside the first fenced code block whose
// body contains marker (or begins with marker). When marker starts with "$ ",
// only lines following the command line are returned until the closing fence.
func extractFencedAfter(t *testing.T, repo, page, marker string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repo, page))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	fenced := false
	for i, line := range lines {
		if strings.HasPrefix(line, "```") {
			fenced = !fenced
			continue
		}
		if !fenced || line != marker {
			continue
		}
		start := i
		if strings.HasPrefix(marker, "$ ") {
			start++
		}
		var out []string
		for _, next := range lines[start:] {
			if strings.HasPrefix(next, "```") || strings.HasPrefix(next, "$ ") {
				break
			}
			out = append(out, next)
		}
		return strings.TrimRight(strings.Join(out, "\n"), "\n")
	}
	t.Fatalf("%s has no fenced block matching %q", page, marker)
	return ""
}

// extractJSONBlockAfter returns the first ```json fenced block appearing after
// the given needle string in page.
func extractJSONBlockAfter(t *testing.T, repo, page, needle string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repo, page))
	if err != nil {
		t.Fatal(err)
	}
	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	_, after, ok := strings.Cut(content, needle)
	if !ok {
		t.Fatalf("%s missing marker %q", page, needle)
	}
	_, block, ok := strings.Cut(after, "```json\n")
	if !ok {
		t.Fatalf("%s has no json block after %q", page, needle)
	}
	body, _, ok := strings.Cut(block, "\n```")
	if !ok {
		t.Fatalf("%s has unterminated json block after %q", page, needle)
	}
	return body
}

func assertTextMatchesDoc(t *testing.T, page, marker, got, project string, excerpt bool, repo string) {
	t.Helper()
	wantRaw := extractFencedAfter(t, repo, page, marker)
	wantLines := normalizeDocOutput(wantRaw, project)
	gotLines := normalizeDocOutput(got, project)

	rest := gotLines
	for _, line := range wantLines {
		idx := slices.Index(rest, line)
		if idx < 0 {
			t.Errorf("%s (%s) documents line %q which real output does not print.\nwant:\n%s\ngot:\n%s",
				page, marker, line, strings.Join(wantLines, "\n"), strings.Join(gotLines, "\n"))
			return
		}
		rest = rest[idx+1:]
	}
	if !excerpt && len(wantLines) != len(gotLines) {
		t.Errorf("%s (%s) documents %d of %d lines.\nwant:\n%s\ngot:\n%s",
			page, marker, len(wantLines), len(gotLines), strings.Join(wantLines, "\n"), strings.Join(gotLines, "\n"))
	}
}

func normalizeJSONPaths(v any, project string) any {
	switch val := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(val))
		for k, item := range val {
			out[k] = normalizeJSONPaths(item, project)
		}
		return out
	case []any:
		out := make([]any, len(val))
		for i, item := range val {
			out[i] = normalizeJSONPaths(item, project)
		}
		return out
	case string:
		s := strings.ReplaceAll(val, project, "<target>")
		return docExamplePath.ReplaceAllString(s, "<target>")
	default:
		return val
	}
}

func assertJSONSubset(t *testing.T, label, docJSON, actualJSON, project string) {
	t.Helper()
	var docVal, actualVal map[string]any
	if err := json.Unmarshal([]byte(docJSON), &docVal); err != nil {
		t.Fatalf("%s: invalid documented JSON: %v\n%s", label, err, docJSON)
	}
	if err := json.Unmarshal([]byte(actualJSON), &actualVal); err != nil {
		t.Fatalf("%s: invalid actual JSON: %v\n%s", label, err, actualJSON)
	}
	docNorm := normalizeJSONPaths(docVal, project).(map[string]any)
	actualNorm := normalizeJSONPaths(actualVal, project).(map[string]any)
	compareJSONMaps(t, label, "", docNorm, actualNorm)
}

func compareJSONMaps(t *testing.T, label, prefix string, docMap, actualMap map[string]any) {
	t.Helper()
	for k, want := range docMap {
		field := k
		if prefix != "" {
			field = prefix + "." + k
		}
		got, ok := actualMap[k]
		if !ok {
			t.Errorf("%s: documented key %q absent from actual JSON", label, field)
			continue
		}
		switch w := want.(type) {
		case map[string]any:
			g, ok := got.(map[string]any)
			if !ok {
				t.Errorf("%s: key %q = %T, want object", label, field, got)
				continue
			}
			compareJSONMaps(t, label, field, w, g)
		case []any:
			g, ok := got.([]any)
			if !ok {
				t.Errorf("%s: key %q = %T, want array", label, field, got)
				continue
			}
			if k == "files" {
				assertOrderedSubsequence(t, label, field, w, g)
			} else if !reflect.DeepEqual(w, g) {
				t.Errorf("%s: key %q mismatch:\n  doc: %v\n  got: %v", label, field, w, g)
			}
		default:
			if k == "go_version" {
				if want != "X.Y.Z" {
					t.Errorf("%s: key %q must use placeholder \"X.Y.Z\", got %#v", label, field, want)
					continue
				}
				if got != spec.DefaultGoVersion {
					t.Errorf("%s: actual key %q = %#v, want %#v", label, field, got, spec.DefaultGoVersion)
				}
				continue
			}
			if !reflect.DeepEqual(w, got) {
				t.Errorf("%s: key %q mismatch:\n  doc: %#v\n  got: %#v", label, field, w, got)
			}
		}
	}
}

func assertOrderedSubsequence(t *testing.T, label, field string, want, got []any) {
	t.Helper()
	pos := 0
	for _, item := range want {
		found := false
		for pos < len(got) {
			if reflect.DeepEqual(got[pos], item) {
				found = true
				pos++
				break
			}
			pos++
		}
		if !found {
			t.Errorf("%s: documented %s entry %#v not found in order in actual output %v", label, field, item, got)
			return
		}
	}
}

// TestDocumentedWorkflow verifies that CLI outputs, JSON contracts, and linter
// failures quoted in README.md and docs/ match real sator execution.
func TestDocumentedWorkflow(t *testing.T) {
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	work, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(work)
	ordersDir := filepath.Join(work, "orders")

	// Clear env overrides so documented defaults match deterministically.
	for _, key := range []string{"SATOR_MODULE_PREFIX", "SATOR_AUTHOR", "SATOR_LANG", "SATOR_DOCS_LANG", "SATOR_SPECS_LANG"} {
		t.Setenv(key, "")
	}

	t.Run("dry-run text output", func(t *testing.T) {
		got, stderr := runCLIForDoc(t, exitOK, "new", "orders", "--api", "--storage", "--dry-run")
		if stderr != "" {
			t.Fatalf("unexpected stderr: %q", stderr)
		}
		assertTextMatchesDoc(t, "README.md", "$ sator new orders --api --storage --dry-run", got, ordersDir, true, repo)
		assertTextMatchesDoc(t, "docs/getting-started/quickstart.md", "$ sator new orders --api --storage --dry-run", got, ordersDir, false, repo)
	})

	t.Run("dry-run JSON with Faber ready", func(t *testing.T) {
		got, stderr := runCLIForDoc(t, exitOK, "new", "orders", "--api", "--storage", "--dry-run", "--json")
		if stderr != "" {
			t.Fatalf("unexpected stderr: %q", stderr)
		}
		assertJSONSubset(t, "docs/getting-started/quickstart.md (dry-run JSON)",
			extractJSONBlockAfter(t, repo, "docs/getting-started/quickstart.md", "sator new orders --api --storage --dry-run --json"),
			got, ordersDir)
		assertJSONSubset(t, "docs/reference/cli.md (dry-run ready JSON)",
			extractJSONBlockAfter(t, repo, "docs/reference/cli.md", `When Faber is installed and compatible`),
			got, ordersDir)
	})

	t.Run("dry-run JSON and real write error without Faber", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())

		dryOut, dryErr := runCLIForDoc(t, exitOK, "new", "orders", "--api", "--storage", "--dry-run", "--json")
		if dryErr != "" {
			t.Fatalf("unexpected stderr: %q", dryErr)
		}
		assertJSONSubset(t, "docs/reference/cli.md (dry-run missing Faber JSON)",
			extractJSONBlockAfter(t, repo, "docs/reference/cli.md", `When Faber is missing or older than schema 3`),
			dryOut, ordersDir)

		failOut, failErr := runCLIForDoc(t, exitGeneric, "new", "orders", "--api", "--storage", "--json")
		if failErr != "" {
			t.Fatalf("unexpected stderr on --json failure: %q", failErr)
		}
		assertJSONSubset(t, "docs/reference/cli.md (error envelope JSON)",
			extractJSONBlockAfter(t, repo, "docs/reference/cli.md", "### Error envelope"),
			failOut, ordersDir)
	})

	t.Run("Go module review", func(t *testing.T) {
		runCLIForDoc(t, exitOK, "new", "orders", "--api", "--storage")
		t.Setenv("PATH", "")
		inventory, stderr := runCLIForDoc(t, exitOK, "inspect", "./orders")
		if stderr != "" {
			t.Fatalf("unexpected inspection stderr: %s", stderr)
		}
		assertTextMatchesDoc(t, "docs/guides/day-two.md", "$ sator inspect ./orders", inventory, ordersDir, false, repo)
		out, stderr := runCLIForDoc(t, exitOK, "check", "./orders")
		if stderr != "" {
			t.Fatalf("unexpected check stderr: %s", stderr)
		}
		assertTextMatchesDoc(t, "docs/guides/day-two.md", "$ sator check ./orders", out, ordersDir, false, repo)
		focused, stderr := runCLIForDoc(t, exitOK, "check", "./orders", "--only", "go.direct-import")
		if stderr != "" {
			t.Fatalf("unexpected selected check stderr: %s", stderr)
		}
		assertTextMatchesDoc(t, "docs/guides/day-two.md", "$ sator check ./orders --only go.direct-import", focused, ordersDir, false, repo)
		_, raw := checkJSON(t, exitOK, "check", "./orders", "--json")
		page := "docs/reference/cli.md"
		assertJSONSubset(t, page, extractJSONBlockAfter(t, repo, page, "sator check ./orders --json"), raw, ordersDir)
		exact, _ := runCLIForDoc(t, exitOK, "check", "./orders", "--exact", "internal/api", "--exact", "internal/health")
		assertTextMatchesDoc(t, "docs/guides/day-two.md", "$ sator check ./orders --exact internal/api --exact internal/health", exact, ordersDir, false, repo)
		preview, _ := runCLIForDoc(t, exitOK, "map", "./orders", "--from", "internal/api", "--from", "internal/health", "--json")
		assertJSONSubset(t, page, extractJSONBlockAfter(t, repo, page, "sator map ./orders --from internal/api --from internal/health --json"), preview, ordersDir)
		name := filepath.Join(ordersDir, overviewPath)
		original, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		edit := bytes.Replace(original, []byte("API --> HEALTH"), []byte("API --> ADAPTER"), 1)
		if err := os.WriteFile(name, edit, 0o600); err != nil {
			t.Fatal(err)
		}
		report, _ := checkJSON(t, exitGeneric, "check", "./orders", "--json")
		findings := report.Checks[0].Findings
		if len(findings) != 1 || findings[0].From != "internal/api" || findings[0].To != "internal/storage/sqlite" {
			t.Fatalf("the guide's edit no longer demonstrates a stale arrow: %+v", report)
		}
		if err := os.WriteFile(name, original, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, restored := checkJSON(t, exitOK, "check", "./orders", "--json"); restored != raw {
			t.Fatal("restoring the documented arrow did not restore the original review")
		}
		checkDocumentedUpgrade(t, ordersDir, raw)
		t.Chdir(ordersDir)
		if err := os.Rename(overviewPath, "saved.md"); err != nil {
			t.Fatal(err)
		}
		pinOnly, stderr := runCLIForDoc(t, exitOK, "check")
		if stderr != "" {
			t.Fatalf("unexpected pin-only stderr: %s", stderr)
		}
		assertTextMatchesDoc(t, "docs/guides/day-two.md", "$ sator check", pinOnly, ordersDir, false, repo)
		if err := os.Rename("saved.md", overviewPath); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("Adopt a map in an existing module", func(t *testing.T) {
		overview := extractFencedAfter(t, repo, "docs/guides/day-two.md", "~~~mermaid")
		t.Setenv("PATH", "")
		t.Chdir(t.TempDir())
		help, stderr := runCLIForDoc(t, exitOK, "check", "--help")
		if stderr != "" || !strings.Contains(help, "\n"+overview+"\n") {
			t.Fatalf("check --help must include the Day-2 map verbatim: %s %s", help, stderr)
		}
		for path, content := range map[string]string{
			"go.mod":              "module example.org/orders\n",
			"cmd/orders/main.go":  "package main\nimport \"example.org/orders/internal/cli\"\nfunc main() { cli.Run() }\n",
			"internal/cli/run.go": "package cli\nfunc Run() {}\n",
			overviewPath:          overview,
		} {
			if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		args := []string{"check", "--only", "go.direct-import", "--json"}
		report, original := checkJSON(t, exitOK, args...)
		if len(report.Checks) != 1 || report.Checks[0].Checked != 1 {
			t.Fatalf("expected one verified arrow: %+v", report)
		}
		reversed := strings.Replace(overview, "CMD --> CLI", "CLI --> CMD", 1)
		if err := os.WriteFile(overviewPath, []byte(reversed), 0o600); err != nil {
			t.Fatal(err)
		}
		bad, _ := checkJSON(t, exitGeneric, args...)
		findings := bad.Checks[0].Findings
		if len(findings) != 1 || findings[0].From != "internal/cli" || findings[0].To != "cmd/orders" || findings[0].Line != 7 {
			t.Fatalf("expected the reversed arrow to be reported: %+v", bad)
		}
		if err := os.WriteFile(overviewPath, []byte(overview), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, restored := checkJSON(t, exitOK, args...); restored != original {
			t.Fatal("restoring the help example changed the original report")
		}
	})

	t.Run("version JSON contract", func(t *testing.T) {
		got, stderr := runCLIForDoc(t, exitOK, "version", "--json")
		if stderr != "" {
			t.Fatalf("unexpected stderr: %q", stderr)
		}
		docBlock := extractJSONBlockAfter(t, repo, "docs/reference/cli.md", "`sator version --json` prints build metadata:")
		var docObj, gotObj map[string]any
		if err := json.Unmarshal([]byte(docBlock), &docObj); err != nil {
			t.Fatalf("invalid version JSON in docs/reference/cli.md: %v", err)
		}
		if err := json.Unmarshal([]byte(got), &gotObj); err != nil {
			t.Fatalf("invalid actual version JSON: %v", err)
		}
		for _, required := range []string{"version", "go_version"} {
			if _, ok := docObj[required]; !ok {
				t.Errorf("docs/reference/cli.md version JSON missing key %q", required)
			}
			if _, ok := gotObj[required]; !ok {
				t.Errorf("actual version JSON missing key %q", required)
			}
		}
		for k := range docObj {
			if k != "version" && k != "commit" && k != "go_version" {
				t.Errorf("docs/reference/cli.md version JSON has undocumented/stale key %q", k)
			}
		}
		if docObj["version"] != "X.Y.Z" {
			t.Errorf("docs/reference/cli.md version = %v, want placeholder \"X.Y.Z\"", docObj["version"])
		}
		if docObj["go_version"] != "goX.Y.Z" {
			t.Errorf("docs/reference/cli.md go_version = %v, want placeholder \"goX.Y.Z\"", docObj["go_version"])
		}
		if gotObj["go_version"] != runtime.Version() {
			t.Errorf("actual version JSON go_version = %v, want %v", gotObj["go_version"], runtime.Version())
		}
	})

	t.Run("adopted and cross-stack error envelopes", func(t *testing.T) {
		adopted := filepath.Join(t.TempDir(), "existing")
		if err := os.MkdirAll(adopted, 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(adopted, ".faber.json"), []byte("{}\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		out, errOut := runCLIForDoc(t, exitGeneric, "new", "existing", "--dir", adopted, "--force", "--json")
		if errOut != "" {
			t.Fatalf("unexpected stderr on adopted error: %q", errOut)
		}
		var env cliErrorEnvelope
		if err := json.Unmarshal([]byte(out), &env); err != nil {
			t.Fatalf("invalid adopted JSON error: %v\n%s", err, out)
		}
		if env.OK || env.Error.Code != errCodeOperational || env.Error.ExitCode != exitGeneric ||
			!strings.Contains(env.Error.Message, "already uses Faber") || !strings.Contains(env.Error.Hint, "--dir") {
			t.Fatalf("unexpected ErrTargetAdopted envelope: %+v", env)
		}

		foreignGo := filepath.Join(t.TempDir(), "foreign-go")
		if err := os.MkdirAll(foreignGo, 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(foreignGo, "package.json"), []byte("{}\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		out, errOut = runCLIForDoc(t, exitGeneric, "new", "service", "--dir", foreignGo, "--force", "--json")
		if errOut != "" {
			t.Fatalf("unexpected stderr on cross-stack Go error: %q", errOut)
		}
		env = cliErrorEnvelope{}
		if err := json.Unmarshal([]byte(out), &env); err != nil {
			t.Fatalf("invalid cross-stack Go JSON error: %v\n%s", err, out)
		}
		if env.OK || env.Error.Code != errCodeOperational || env.Error.ExitCode != exitGeneric ||
			!strings.Contains(env.Error.Message, "another stack") || env.Error.Hint == "" {
			t.Fatalf("unexpected ErrCrossStack (go) envelope: %+v", env)
		}

		foreignTS := filepath.Join(t.TempDir(), "foreign-ts")
		if err := os.MkdirAll(foreignTS, 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(foreignTS, "go.mod"), []byte("module example.com/foreign\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		out, errOut = runCLIForDoc(t, exitGeneric, "new", "pulse", "--stack", "typescript", "--dir", foreignTS, "--force", "--json")
		if errOut != "" {
			t.Fatalf("unexpected stderr on cross-stack TS error: %q", errOut)
		}
		env = cliErrorEnvelope{}
		if err := json.Unmarshal([]byte(out), &env); err != nil {
			t.Fatalf("invalid cross-stack TS JSON error: %v\n%s", err, out)
		}
		if env.OK || env.Error.Code != errCodeOperational || env.Error.ExitCode != exitGeneric ||
			!strings.Contains(env.Error.Message, "another stack") || env.Error.Hint == "" {
			t.Fatalf("unexpected ErrCrossStack (ts) envelope: %+v", env)
		}
	})

	t.Run("documented depguard failure output", func(t *testing.T) {
		if testing.Short() {
			t.Skip("skipping generated golangci-lint check in -short mode")
		}
		if _, err := exec.LookPath("golangci-lint"); err != nil {
			t.Skip("golangci-lint not installed")
		}
		dir := filepath.Join(t.TempDir(), "orders")
		cfg := spec.Default("orders")
		cfg.API, cfg.Storage, cfg.GitInit = true, spec.StorageSQLite, false
		if _, err := scaffold.Generate(t.Context(), cfg, scaffold.Options{TargetDir: dir}); err != nil {
			t.Fatal(err)
		}
		leak := "package health\n\nimport \"net/http\"\n\n// Method is a deliberate transport dependency.\nconst Method = http.MethodGet\n"
		if err := os.WriteFile(filepath.Join(dir, "internal", "health", "leak.go"), []byte(leak), 0o600); err != nil {
			t.Fatal(err)
		}
		tidy := exec.CommandContext(t.Context(), "go", "mod", "tidy")
		tidy.Dir = dir
		if out, err := tidy.CombinedOutput(); err != nil {
			t.Fatalf("go mod tidy: %v\n%s", err, out)
		}
		lint := exec.CommandContext(t.Context(), "golangci-lint", "run", "--allow-parallel-runners", "./internal/health/...")
		lint.Dir = dir
		lint.Env = append(os.Environ(), "GOLANGCI_LINT_CACHE="+t.TempDir())
		out, err := lint.CombinedOutput()
		if err == nil {
			t.Fatal("golangci-lint unexpectedly passed on deliberate depguard violation")
		}
		got := string(out)
		assertTextMatchesDoc(t, "README.md", "$ make lint", got, dir, false, repo)
		assertTextMatchesDoc(t, "docs/README.md", "$ make lint", got, dir, false, repo)
	})
}

func checkDocumentedUpgrade(t *testing.T, root, clean string) {
	t.Helper()
	name := filepath.Join(root, "go.mod")
	original, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	pin := spec.DefaultGoVersion
	start := strings.LastIndexByte(pin, '.') + 1
	patch, err := strconv.Atoi(pin[start:])
	if err != nil {
		t.Fatal(err)
	}
	minimum := pin[:start] + strconv.Itoa(patch+1)
	edited := bytes.Replace(original, []byte("go "+pin), []byte("go "+minimum), 1)
	if err := os.WriteFile(name, edited, 0o600); err != nil {
		t.Fatal(err)
	}
	report, _ := checkJSON(t, exitGeneric, "check", root, "--json")
	findings := report.Checks[1].Findings
	if len(findings) != 1 || findings[0].Minimum != minimum || findings[0].Pinned != pin {
		t.Fatalf("the guide's module upgrade no longer reveals a lower pin: %+v", report)
	}
	if err := os.WriteFile(name, original, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, restored := checkJSON(t, exitOK, "check", root, "--json"); restored != clean {
		t.Fatal("restoring the go directive did not restore the original review")
	}
}
