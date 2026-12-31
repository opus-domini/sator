package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/sator/internal/scaffold"
	"github.com/opus-domini/sator/internal/spec"
)

func stackCLI(t *testing.T, want int, report any, args ...string) {
	t.Helper()
	var out, diagnostics bytes.Buffer
	got := execute(context.Background(), strings.NewReader(""), &out, &diagnostics, append(args, "--json"), defaultDeps())
	if got != want || diagnostics.Len() != 0 || !json.Valid(out.Bytes()) {
		t.Fatalf("%v exit %d, want %d. stdout=%s stderr=%s", args, got, want, &out, &diagnostics)
	}
	if report != nil {
		if err := json.Unmarshal(out.Bytes(), report); err != nil {
			t.Fatal(err)
		}
	}
}

func stackRead(t *testing.T, root, file string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, file))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func expectAbsent(t *testing.T, file string) {
	t.Helper()
	if _, err := os.Lstat(file); !os.IsNotExist(err) {
		t.Fatalf("expected %s to be absent, got %v", file, err)
	}
}

func TestStackSelection(t *testing.T) {
	t.Setenv("SATOR_MODULE_PREFIX", "example.com/go-only")
	dir := filepath.Join(t.TempDir(), "service")
	create := []string{"new", "main", "--dir", dir, "--stack", "typescript", "--git-init=false", "--docs-lang", "pt-BR", "--specs-lang", "en"}
	for _, flag := range []string{"--web", "--api", "--module=example.com/x", "--go-version=1.27.5", "--cli", "--daemon", "--omarchy", "--storage=sqlite", "--stack=other", "--stack="} {
		stackCLI(t, exitUsage, nil, append(create, flag)...)
		expectAbsent(t, dir)
	}
	var plan, actual scaffold.Result
	stackCLI(t, exitOK, &plan, append(create, "--dry-run")...)
	expectAbsent(t, dir)
	stackCLI(t, exitOK, &actual, create...)
	if plan.Workflow != "faber" || plan.Workflow != actual.Workflow || !slices.Equal(plan.Files, actual.Files) {
		t.Fatalf("generation diverged from plan: plan=%+v actual=%+v", plan, actual)
	}
	if actual.Project.Module != "" || actual.Project.GoVersion != "" || actual.Project.Stack != spec.StackTypeScript {
		t.Fatalf("unexpected TypeScript metadata: %+v", actual.Project)
	}
	for _, file := range []string{"go.mod", "internal/contract/docs_test.go", "scripts/go-test-nonempty.sh", ".golangci.yml", "wrangler.jsonc", "node_modules"} {
		expectAbsent(t, filepath.Join(dir, file))
	}
	for _, file := range []string{"package.json", "package-lock.json", "tsconfig.json", "src/main.ts", "docs/_sidebar.md", "scripts/docs-check.mjs", "scripts/test-nonempty.mjs", ".oxlintrc.json", "scripts/domain-imports.mjs"} {
		if !slices.Contains(plan.Files, file) || len(stackRead(t, dir, file)) == 0 {
			t.Errorf("missing %s", file)
		}
	}
	for _, file := range actual.Files {
		data := strings.ToLower(string(stackRead(t, dir, file)))
		if strings.Contains(data, "wrangler") || strings.Contains(data, "cloudflare") {
			t.Errorf("provider dependency in %s", file)
		}
	}
	if !strings.Contains(string(stackRead(t, dir, "docs/README.md")), "Executar o serviço") || !strings.Contains(string(stackRead(t, dir, "AGENTS.md")), "`pt-BR`") {
		t.Fatal("missing localized portal or agent contract")
	}
	var again cliErrorEnvelope
	stackCLI(t, exitGeneric, &again, "new", "service", "--dir", dir, "--force")
	if !strings.Contains(again.Error.Message, "already uses Faber") || !strings.Contains(again.Error.Hint, "--dir") {
		t.Fatalf("second generation over a project: %+v", again)
	}
	expectAbsent(t, filepath.Join(dir, "go.mod"))
	foreign := t.TempDir()
	if err := os.WriteFile(filepath.Join(foreign, "package.json"), []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var cross cliErrorEnvelope
	stackCLI(t, exitGeneric, &cross, "new", "service", "--dir", foreign, "--force")
	if !strings.Contains(cross.Error.Message, "another stack") {
		t.Fatalf("Go over another stack: %+v", cross)
	}
	expectAbsent(t, filepath.Join(foreign, "go.mod"))
	var goWeb scaffold.Result
	stackCLI(t, exitOK, &goWeb, "new", "portal", "--web", "--dir", dir+"-go", "--dry-run")
	if goWeb.Project.Stack != spec.StackGo || !goWeb.Project.API || !slices.Contains(goWeb.Files, "web/package.json") || !slices.Contains(goWeb.Files, "go.mod") {
		t.Fatal("embedded SPA stopped being Go")
	}
	if slices.Contains(goWeb.Files, "scripts/domain-imports.mjs") {
		t.Fatal("standalone TypeScript lint rule leaked into Go with embedded web")
	}
}

func TestStackWizard(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "wizard")
	var out, diagnostics bytes.Buffer
	args := []string{"new", "--interactive", "--git-init=false", "--dir", dir}
	code := execute(t.Context(), strings.NewReader("typescript\npulse\n\n\ny\n"), &out, &diagnostics, args, defaultDeps())
	if code != exitOK || strings.Contains(diagnostics.String(), "Go module") || !strings.Contains(out.String(), "npm ci") {
		t.Fatalf("wizard exit=%d: %s %s", code, &out, &diagnostics)
	}
	if !strings.Contains(diagnostics.String(), "faber init") || !strings.Contains(out.String(), "faber init") {
		t.Fatalf("workflow missing from confirmation or summary: %s %s", &diagnostics, &out)
	}
	stackRead(t, dir, ".faber.json")
}

func TestRequiredWorkflowCLI(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "orders")
	stackCLI(t, exitUsage, nil, "new", "orders", "--dir", dir, "--with-faber")
	expectAbsent(t, dir)

	t.Setenv("PATH", t.TempDir())
	for _, stack := range []string{"go", "typescript"} {
		var failure cliErrorEnvelope
		stackCLI(t, exitGeneric, &failure, "new", "orders", "--stack", stack, "--dir", dir)
		if failure.OK || failure.Error.ExitCode != exitGeneric || !strings.Contains(failure.Error.Message, "faber on PATH") {
			t.Fatalf("missing dependency error: %+v", failure)
		}
		expectAbsent(t, dir)
	}
}
