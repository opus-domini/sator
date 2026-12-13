package scaffold_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opus-domini/sator/internal/scaffold"
	"github.com/opus-domini/sator/internal/spec"
)

func TestGoldenGeneratedProjectsCompileTestAndLint(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping end-to-end golden tests in -short mode")
	}

	profiles := []struct {
		name string
		cfg  spec.ProjectConfig
	}{
		{
			name: "base",
			cfg:  spec.Default("golden-base"),
		},
		{
			name: "api-sqlite-no-cli",
			cfg: spec.ProjectConfig{
				Name:    "golden-api",
				Module:  "github.com/acme/golden-api",
				API:     true,
				Storage: spec.StorageSQLite,
			},
		},
		{
			name: "daemon-only",
			cfg: spec.ProjectConfig{
				Name:   "golden-daemon",
				Module: "github.com/acme/golden-daemon",
				Daemon: true,
			},
		},
		{
			name: "web-only",
			cfg: spec.ProjectConfig{
				Name:   "golden-web",
				Module: "github.com/acme/golden-web",
				Web:    true,
			},
		},
		{
			name: "cli-api-sqlite",
			cfg: spec.ProjectConfig{
				Name:    "golden-svc",
				Module:  "github.com/acme/golden-svc",
				CLI:     true,
				API:     true,
				Storage: spec.StorageSQLite,
			},
		},
		{
			name: "cli-api-postgres-daemon",
			cfg: spec.ProjectConfig{
				Name:    "golden-pg",
				Module:  "github.com/acme/golden-pg",
				CLI:     true,
				API:     true,
				Daemon:  true,
				Storage: spec.StoragePostgres,
			},
		},
		{
			name: "api-mysql",
			cfg: spec.ProjectConfig{
				Name:    "golden-mysql",
				Module:  "github.com/acme/golden-mysql",
				API:     true,
				Storage: spec.StorageMySQL,
			},
		},
		{
			name: "api-mariadb",
			cfg: spec.ProjectConfig{
				Name:    "golden-mariadb",
				Module:  "github.com/acme/golden-mariadb",
				API:     true,
				Storage: spec.StorageMariaDB,
			},
		},
		{
			name: "full-capabilities",
			cfg: spec.ProjectConfig{
				Name:    "golden-full",
				Module:  "github.com/acme/golden-full",
				CLI:     true,
				API:     true,
				Storage: spec.StorageSQLite,
				Web:     true,
				Daemon:  true,
				Omarchy: true,
			},
		},
	}

	_, lintErr := exec.LookPath("golangci-lint")
	if lintErr != nil && isTruthyCI() {
		t.Fatalf("golangci-lint is required in CI: %v", lintErr)
	}

	for _, profile := range profiles {
		t.Run(profile.name, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), profile.cfg.Name)
			cfg := profile.cfg
			cfg.GitInit = false

			if _, err := scaffold.Generate(context.Background(), cfg, scaffold.Options{TargetDir: target}); err != nil {
				t.Fatalf("Generate(%s): %v", profile.name, err)
			}

			// 2. Resolve go.sum using cached modules if external deps are enabled.
			if cfg.CLI || cfg.HasStorage() || cfg.Omarchy {
				runCmd(t, target, "go", "mod", "tidy")
			}

			// 3. Verify gofmt, go vet, go test (including TestDocsSidebar), and golangci-lint.
			out := runCmd(t, target, "gofmt", "-l", "cmd", "internal", "pkg")
			if strings.TrimSpace(out) != "" {
				t.Fatalf("generated Go files are not gofmt-clean:\n%s", out)
			}

			runCmd(t, target, "go", "vet", "./...")
			runCmd(t, target, "go", "test", "-race", "./...")

			if lintErr == nil {
				runCmd(t, target, "golangci-lint", "run", "--allow-parallel-runners", "./...")
			}
		})
	}
}

func TestGoldenImportBoundaries(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping generated lint in -short mode")
	}
	if _, err := exec.LookPath("golangci-lint"); err != nil {
		if isTruthyCI() {
			t.Fatal(err)
		}
		t.Skip("golangci-lint not installed")
	}
	dir := t.TempDir()
	cfg := spec.Default("guard-demo")
	cfg.CLI, cfg.API, cfg.Storage, cfg.GitInit = true, true, spec.StorageSQLite, false
	if _, err := scaffold.Generate(t.Context(), cfg, scaffold.Options{TargetDir: dir}); err != nil {
		t.Fatal(err)
	}
	runCmd(t, dir, "go", "mod", "tidy")
	runCmd(t, dir, "make", "lint")
	// A compiler error (for example an import cycle) would not prove the rules.
	probes := []struct{ path, pkg, dependency, rule, symbol string }{
		{"internal/health/http.go", "health", "net/http", "health-boundary", "http.Client"},
		{"internal/health/command.go", "health", "github.com/spf13/cobra", "health-boundary", "cobra.Command"},
		{"internal/api/sql.go", "api", "database/sql", "sqlite-adapter-boundary", "sql.DB"},
		{"internal/api/driver.go", "api", "modernc.org/sqlite", "sqlite-adapter-boundary", "sqlite.Driver"},
		{"pkg/guarddemo/leak.go", "guarddemo", cfg.Module + "/internal/health", "pkg-no-internal", "health.Report"},
	}
	for _, probe := range probes {
		src := "package " + probe.pkg + "\n\nimport \"" + probe.dependency + "\"\n\nvar _ *" + probe.symbol + "\n"
		if err := os.WriteFile(filepath.Join(dir, probe.path), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	runCmd(t, dir, "go", "build", "./...")
	cmd := exec.CommandContext(t.Context(), "golangci-lint", "run", "--allow-parallel-runners", "--max-same-issues=0", "./...")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("lint accepted all deliberate violations")
	}
	for _, probe := range probes {
		want := "import '" + probe.dependency + "' is not allowed from list '" + probe.rule + "'"
		found := false
		for line := range strings.Lines(string(out)) {
			if strings.Contains(line, probe.path+":") && strings.Contains(line, want) && strings.Contains(line, "(depguard)") {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("missing %s for %s:\n%s", want, probe.path, out)
		}
	}
}

func TestGoldenHealthContract(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping generated health mutations in -short mode")
	}
	dir := t.TempDir()
	cfg := spec.Default("private-connection-marker")
	cfg.API, cfg.Storage, cfg.GitInit = true, spec.StorageSQLite, false
	if _, err := scaffold.Generate(t.Context(), cfg, scaffold.Options{TargetDir: dir}); err != nil {
		t.Fatal(err)
	}
	runCmd(t, dir, "go", "mod", "tidy")
	const script = "./scripts/go-test-nonempty.sh"
	args := []string{"TestServerHealthDegradedOnStorageError", "-count=1", "-run", "^TestServerHealthDegradedOnStorageError$", "./internal/api"}
	runCmd(t, dir, script, args...)
	const call = "payload := toHealthResponse(report)"
	const wrongBody = "unexpected degraded response"
	for _, tc := range []struct{ name, file, from, to, message string }{
		{"LivePing", "server.go", `"GET /livez", handleLiveness`, `"GET /livez", func(w http.ResponseWriter, r *http.Request) {
			s.checkHealth(r.Context())
			handleLiveness(w, r)
		}`, "liveness called storage"},
		{"AlwaysReady", "server.go", `"GET /readyz", s.handleReadiness`, `"GET /readyz", handleLiveness`, "readiness = 200"},
		{"ProbeBody", "server.go", `"GET /readyz", s.handleReadiness`, `"GET /readyz", s.handleStatus`, "want empty 503"},
		{"Status", "server.go", call, call + "\n\tpayload.Status = \"ok\"", wrongBody},
		{"Storage", "server.go", call, call + "\n\tpayload.Storage = \"ok\"", wrongBody},
		{"Service", "server.go", call, call + "\n\tpayload.Service = \"db-error=private-connection-marker\"", "response leaked connection details"},
		{"WireKey", "dto.go", `json:"storage"`, `json:"db"`, wrongBody},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file := filepath.Join(dir, "internal/api", tc.file)
			src, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := os.WriteFile(file, src, 0o600); err != nil {
					t.Error(err)
				}
			})
			mutated := strings.Replace(string(src), tc.from, tc.to, 1)
			if err := os.WriteFile(file, []byte(mutated), 0o600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(t.Context(), script, args...)
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			if err == nil || !strings.Contains(string(out), tc.message) {
				t.Fatalf("expected health test to catch %s corruption:\n%s", tc.name, out)
			}
		})
	}
}

func runCmd(t *testing.T, dir, name string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(context.Background(), name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("command %s %s failed in %s: %v\n%s", name, strings.Join(args, " "), dir, err, string(out))
	}
	return string(out)
}

func isTruthyCI() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("CI"))) {
	case "", "0", "false", "no", "off":
		return false
	default:
		return true
	}
}

// TestGoldenDocsGate exercises the generated Makefile and native script
// together. Each failure must come from the intended check, not a build error.
func TestGoldenDocsGate(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping generated Make integration in -short mode")
	}
	dir := t.TempDir()
	cfg := spec.Default("health")
	cfg.GitInit = false
	if _, err := scaffold.Generate(t.Context(), cfg, scaffold.Options{TargetDir: dir}); err != nil {
		t.Fatal(err)
	}
	runCmd(t, dir, "make", "build", "docs-check")
	testFile := filepath.Join(dir, "internal", "contract", "docs_test.go")
	original, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, replacement, failure string }{
		{"renamed", "func TestNavigation(t *testing.T) {", "no TestDocsSidebar* tests passed"},
		{"skipped", "func TestDocsSidebar(t *testing.T) { t.Skip(\"fixture\")", "no TestDocsSidebar* tests passed"},
		{"failed", "func TestDocsSidebar(t *testing.T) { t.Fatal(\"fixture failed\")", "fixture failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			altered := strings.Replace(string(original), "func TestDocsSidebar(t *testing.T) {", tc.replacement, 1)
			if err := os.WriteFile(testFile, []byte(altered), 0o600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(t.Context(), "make", "docs-check")
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			if err == nil || !strings.Contains(string(out), tc.failure) {
				t.Fatalf("expected failure containing %q, got %v:\n%s", tc.failure, err, out)
			}
		})
	}
}
