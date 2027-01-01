package templates_test

import (
	"go/parser"
	"go/token"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/opus-domini/sator/internal/spec"
	"github.com/opus-domini/sator/internal/templates"
)

func TestRenderProjectModuleCollisions(t *testing.T) {
	for _, tc := range []struct {
		module   string
		api      bool
		storage  spec.StorageKind
		conflict string
	}{
		{"time", false, spec.StorageNone, "time"},
		{"net", true, spec.StorageNone, "net"},
		{"net/http", true, spec.StorageNone, "net/http"},
		{"github.com/jackc", false, spec.StoragePostgres, "github.com/jackc/pgx/v5/pgxpool"},
		{"modernc.org/sqlite", false, spec.StorageSQLite, "modernc.org/sqlite"},
		{"net", false, spec.StorageNone, ""},
		{"netbox", true, spec.StorageNone, ""},
		{"testing", true, spec.StorageSQLite, ""},
		{"github.com/jackc", true, spec.StorageMySQL, ""},
		{"github.com/jackc-tools", false, spec.StoragePostgres, ""},
	} {
		cfg := spec.Default("orders")
		cfg.Module, cfg.API, cfg.Storage = tc.module, tc.api, tc.storage
		files, err := templates.RenderProject(cfg)
		if tc.conflict == "" {
			if err != nil || len(files) == 0 {
				t.Errorf("module %q with %s: files=%d, err=%v", tc.module, tc.storage, len(files), err)
			}
			continue
		}
		if len(files) != 0 || err == nil || !strings.Contains(err.Error(), strconv.Quote(tc.conflict)) {
			t.Errorf("module %q: expected conflict with %q, got %d files and %v", tc.module, tc.conflict, len(files), err)
		}
	}
}

func TestRenderProjectBase(t *testing.T) {
	cfg := spec.Default("acme-core")
	files, err := templates.RenderProject(cfg)
	if err != nil {
		t.Fatalf("RenderProject(base): %v", err)
	}

	byPath := map[string]templates.File{}
	for _, f := range files {
		byPath[f.Path] = f
	}

	required := []string{
		".github/workflows/ci.yml",
		".golangci.yml",
		"AGENTS.md",
		"Makefile",
		"cmd/acme-core/main.go",
		"docs/_sidebar.md",
		"go.mod",
		"internal/contract/docs_test.go",
		"internal/health/health.go",
		"mise.toml",
		"pkg/acmecore/version.go",
		"scripts/go-test-nonempty.sh",
	}
	for _, path := range required {
		if _, ok := byPath[path]; !ok {
			t.Errorf("missing expected file %s", path)
		}
	}
	if _, ok := byPath["CLAUDE.md"]; ok {
		t.Error("CLAUDE.md must not be rendered (AGENTS.md is the single root agent contract)")
	}

	if !byPath["scripts/go-test-nonempty.sh"].Executable {
		t.Error("scripts/go-test-nonempty.sh must be marked executable")
	}

	ciYML := string(byPath[".github/workflows/ci.yml"].Content)
	if !strings.Contains(ciYML, "${{ github.workflow }}") {
		t.Error("ci.yml must preserve GitHub Actions ${{ }} expressions intact")
	}

	makefile := string(byPath["Makefile"].Content)
	if strings.Contains(makefile, "build-web") || strings.Contains(string(byPath[".gitignore"].Content), "internal/ui/dist") {
		t.Error("a project without web must not need web build or ignore rules")
	}
	// golangci-lint itself rejects a build Go older than the targeted Go version,
	// so check-lint only verifies that the binary is on PATH.
	wantCheckLint := []string{
		"\t@command -v $(GOLANGCI_LINT) >/dev/null 2>&1 || { echo \"error: golangci-lint $(GOLANGCI_LINT_VERSION) is not installed (see mise.toml)\"; exit 1; }",
	}
	if got := makeRecipe(t, makefile, "check-lint"); !slices.Equal(got, wantCheckLint) {
		t.Errorf("check-lint must only check that golangci-lint is installed, got:\n%s", strings.Join(got, "\n"))
	}
	// make clean removes exactly the root names that ephemeral-artifacts-in-work rejects.
	wantClean := []string{
		"\t$(GOCMD) clean",
		"\trm -rf \"$(BIN_DIR)\" dist .work/tmp coverage.txt cover.out coverage.out coverage.html test-results",
	}
	if got := makeRecipe(t, makefile, "clean"); !slices.Equal(got, wantClean) {
		t.Errorf("unexpected clean recipe, got:\n%s", strings.Join(got, "\n"))
	}
}

func TestRenderProjectFullCapabilities(t *testing.T) {
	cfg := spec.ProjectConfig{
		Name:    "pulse-hub",
		Module:  "github.com/acme/pulse-hub",
		CLI:     true,
		API:     true,
		Storage: spec.StorageSQLite,
		Web:     true,
		Daemon:  true,
		Omarchy: true,
	}

	files, err := templates.RenderProject(cfg)
	if err != nil {
		t.Fatalf("RenderProject(full): %v", err)
	}

	byPath := map[string]templates.File{}
	for _, f := range files {
		byPath[f.Path] = f
	}

	expected := []string{
		"internal/cli/cli.go",
		"internal/api/server.go",
		"internal/health/storage.go",
		"internal/storage/sqlite/store.go",
		"internal/ui/embed.go",
		"internal/ui/dist/.gitkeep",
		"web/public/.gitkeep",
		"web/package.json",
		"web/vite.config.ts",
		"web/.gitignore",
		"internal/daemon/daemon.go",
		"packaging/systemd/pulse-hub.service",
		"internal/omarchy/embed.go",
		"internal/omarchy/embed_test.go",
		"internal/omarchy/plugin/manifest.json",
		"internal/omarchy/plugin/Service.qml",
		"internal/omarchy/plugin/BarWidget.qml",
	}
	for _, path := range expected {
		if _, ok := byPath[path]; !ok {
			t.Errorf("missing capability file %s", path)
		}
	}

	for _, f := range files {
		if strings.HasPrefix(f.Path, "frontend/") {
			t.Errorf("unexpected legacy frontend/ path %s (expected web/)", f.Path)
		}
		if strings.Contains(string(f.Content), "/healthz") {
			t.Errorf("retired health route in %s", f.Path)
		}
	}
	if _, ok := byPath["internal/ui/dist/index.html"]; ok {
		t.Error("the built page must come from Vite")
	}
	proxy := string(byPath["web/vite.config.ts"].Content)
	for _, prefix := range []string{"/api", "/livez", "/readyz"} {
		if !strings.Contains(proxy, strconv.Quote(prefix)+`: "http://127.0.0.1:8080"`) {
			t.Errorf("Vite does not forward %s to the Go server", prefix)
		}
	}

	lintCfg := string(byPath[".golangci.yml"].Content)
	if !strings.Contains(lintCfg, "sqlite-adapter-boundary") || !strings.Contains(lintCfg, "modernc.org/sqlite") {
		t.Error("expected sqlite depguard rule in .golangci.yml")
	}
	if !strings.Contains(lintCfg, "github.com/acme/pulse-hub/internal/omarchy") {
		t.Error("expected health-boundary in .golangci.yml to deny internal/omarchy")
	}

	makefile := string(byPath["Makefile"].Content)
	if !strings.Contains(makefile, "WEB_DIR       := web") || !strings.Contains(makefile, "build-web:") {
		t.Error("expected web Makefile targets (WEB_DIR := web, build-web) when Web=true")
	}
	if !strings.Contains(makefile, "build: check-go build-web") {
		t.Error("expected Makefile build target to depend on build-web when Web=true")
	}
	if !strings.Contains(makefile, "run: check-go build-web") {
		t.Error("make run must build the web application before starting Go")
	}
	if !strings.Contains(makefile, "test-web build-web") {
		t.Error("expected Makefile ci-fast target to run test-web build-web when Web=true")
	}
	// A fresh scaffold ships no web/package-lock.json, where `npm ci` fails with EUSAGE;
	// dev-web must install through web-install, which selects npm ci or npm install cleanly.
	_, devWeb, _ := strings.Cut(makefile, "\ndev-web:")
	devWeb, _, _ = strings.Cut(devWeb, "\n.PHONY:")
	if !strings.Contains(devWeb, `|| $(MAKE) web-install`) || strings.Contains(devWeb, "npm ci") || strings.Contains(devWeb, "$(NPM) ci") {
		t.Errorf("expected dev-web to install dependencies via web-install, got:\n%s", devWeb)
	}
	_, webInstall, _ := strings.Cut(makefile, "\nweb-install:")
	webInstall, _, _ = strings.Cut(webInstall, "\n.PHONY:")
	if !strings.Contains(webInstall, `if [ -f "$(WEB_DIR)/package-lock.json" ]`) || strings.Contains(webInstall, "|| $(NPM) install") {
		t.Errorf("expected web-install to branch with if/else instead of falling back on npm ci failure, got:\n%s", webInstall)
	}
	if !strings.Contains(makefile, "COVERAGE_MIN     ?= 65") || !strings.Contains(makefile, ".work/tmp/coverage.out") {
		t.Error("expected Makefile to include COVERAGE_MIN ?= 65, and .work/tmp/coverage.out")
	}
	gitignore := string(byPath[".gitignore"].Content)
	if !strings.Contains(gitignore, "web/node_modules/") || !strings.Contains(gitignore, ".work/") || !strings.Contains(gitignore, "test-results/") {
		t.Error("expected web/node_modules/, .work/, and test-results/ in .gitignore when Web=true")
	}
	for _, legacy := range []string{"\n.refs/\n", "\n.tmp/\n", "\n.notes/\n"} {
		if strings.Contains(gitignore, legacy) {
			t.Errorf("generated .gitignore must consolidate local dirs under .work/, found legacy entry %q", strings.TrimSpace(legacy))
		}
	}

	miseCfg := string(byPath["mise.toml"].Content)
	if !strings.Contains(miseCfg, "node =") {
		t.Error("expected node version pinned in mise.toml when Web=true")
	}

	ciYML := string(byPath[".github/workflows/ci.yml"].Content)
	for _, action := range []string{
		"actions/checkout",
		"actions/setup-go",
		"actions/setup-node",
		"actions/upload-artifact",
	} {
		re := regexp.MustCompile(regexp.QuoteMeta(action) + `@[0-9a-f]{40} # v\d+\.\d+\.\d+`)
		if !re.MatchString(ciYML) {
			t.Errorf("expected SHA-pinned %s with exact version comment in ci.yml", action)
		}
	}
	if strings.Contains(ciYML, "make test-web build-web") {
		t.Error("ci.yml must not duplicate `make test-web build-web` now that ci-fast runs them")
	}
	if !strings.Contains(ciYML, "GITHUB_STEP_SUMMARY") || !strings.Contains(ciYML, ".work/tmp/coverage.out") {
		t.Error("expected ci.yml to publish coverage summary and upload .work/tmp/coverage.out artifact")
	}
}

// makeRecipe returns the tab-indented recipe lines of target in a rendered Makefile.
func makeRecipe(t *testing.T, makefile, target string) []string {
	t.Helper()
	_, rest, ok := strings.Cut(makefile, "\n"+target+":")
	if !ok {
		t.Fatalf("Makefile has no %s target", target)
	}
	var recipe []string
	for _, line := range strings.Split(rest, "\n")[1:] {
		if !strings.HasPrefix(line, "\t") {
			break
		}
		recipe = append(recipe, line)
	}
	return recipe
}

func TestRenderProjectDeterministicOrder(t *testing.T) {
	cfg := spec.Default("order-check")
	cfg.CLI = true
	cfg.API = true

	a, err := templates.RenderProject(cfg)
	if err != nil {
		t.Fatalf("first render: %v", err)
	}
	b, err := templates.RenderProject(cfg)
	if err != nil {
		t.Fatalf("second render: %v", err)
	}
	if len(a) != len(b) {
		t.Fatalf("file counts differ: %d vs %d", len(a), len(b))
	}
	for i := range a {
		if a[i].Path != b[i].Path || string(a[i].Content) != string(b[i].Content) {
			t.Fatalf("mismatch at index %d (%s vs %s)", i, a[i].Path, b[i].Path)
		}
	}
}

func TestRenderProjectEscapesSpecialDescription(t *testing.T) {
	cfg := spec.ProjectConfig{
		Name:        "escape-app",
		Module:      "github.com/acme/escape-app",
		Description: `Service "alpha" <beta> & {gamma}`,
		CLI:         true,
		API:         true,
		Web:         true,
		Omarchy:     true,
	}

	files, err := templates.RenderProject(cfg)
	if err != nil {
		t.Fatalf("RenderProject with special chars: %v", err)
	}
	byPath := map[string]string{}
	for _, f := range files {
		byPath[f.Path] = string(f.Content)
	}

	if !strings.Contains(byPath["internal/cli/cli.go"], `"Service \"alpha\" <beta> & {gamma}"`) {
		t.Errorf("expected Go-escaped Short in cli.go, got:\n%s", byPath["internal/cli/cli.go"])
	}
	if !strings.Contains(byPath["internal/omarchy/plugin/manifest.json"], `"description": "Service \"alpha\"`) {
		t.Errorf("expected JSON-escaped description in manifest.json")
	}
}

func TestRenderProjectStorageEngines(t *testing.T) {
	cases := []struct {
		kind        spec.StorageKind
		adapterFile string
		driverMod   string
		depguardID  string
	}{
		{spec.StoragePostgres, "internal/storage/postgres/store.go", "github.com/jackc/pgx/v5", "postgres-adapter-boundary"},
		{spec.StorageMySQL, "internal/storage/mysql/store.go", "github.com/go-sql-driver/mysql", "mysql-adapter-boundary"},
		{spec.StorageMariaDB, "internal/storage/mariadb/store.go", "github.com/go-sql-driver/mysql", "mariadb-adapter-boundary"},
	}

	for _, tc := range cases {
		t.Run(string(tc.kind), func(t *testing.T) {
			cfg := spec.ProjectConfig{
				Name:    "db-svc",
				Module:  "github.com/acme/db-svc",
				CLI:     true,
				API:     true,
				Daemon:  true,
				Storage: tc.kind,
			}
			files, err := templates.RenderProject(cfg)
			if err != nil {
				t.Fatalf("RenderProject(%s): %v", tc.kind, err)
			}
			byPath := map[string]templates.File{}
			for _, f := range files {
				byPath[f.Path] = f
			}
			if _, ok := byPath[tc.adapterFile]; !ok {
				t.Fatalf("missing expected adapter file %s", tc.adapterFile)
			}
			if !strings.Contains(string(byPath["go.mod"].Content), tc.driverMod) {
				t.Errorf("go.mod missing driver %s", tc.driverMod)
			}
			lintCfg := string(byPath[".golangci.yml"].Content)
			if !strings.Contains(lintCfg, tc.depguardID) || !strings.Contains(lintCfg, tc.driverMod) {
				t.Errorf(".golangci.yml missing %s / %s", tc.depguardID, tc.driverMod)
			}
		})
	}
}

func TestRenderProjectStorageGuidance(t *testing.T) {
	for _, tc := range []struct {
		name             string
		storage          spec.StorageKind
		cli, api, daemon bool
		want, forbid     string
	}{
		{"standalone", spec.StorageSQLite, false, false, false, ":memory:", "LEDGER_DB"},
		{"cli-only", spec.StorageSQLite, true, false, false, "internal/storage/sqlite", "--db"},
		{"cli-api", spec.StorageSQLite, true, true, false, "--db", "LEDGER_DB"},
		{"api", spec.StorageSQLite, false, true, false, "LEDGER_DB", "--db"},
		{"daemon", spec.StorageSQLite, false, true, true, "DefaultConfig", "LEDGER_DB"},
		{"postgres", spec.StoragePostgres, false, false, true, "LEDGER_DSN", "--dsn"},
		{"mysql-cli", spec.StorageMySQL, true, true, false, "--dsn", "--db"},
	} {
		for _, lang := range []string{"en", "pt-BR"} {
			t.Run(tc.name+"/"+lang, func(t *testing.T) {
				cfg := spec.Default("ledger")
				cfg.CLI, cfg.API, cfg.Daemon = tc.cli, tc.api, tc.daemon
				cfg.Storage, cfg.DocsLang = tc.storage, lang
				files, err := templates.RenderProject(cfg)
				if err != nil {
					t.Fatal(err)
				}
				var guide string
				for _, file := range files {
					if file.Path == "docs/getting-started/quickstart.md" {
						guide = string(file.Content)
					}
				}
				for _, route := range []string{"/livez", "/readyz", "/api/v1/status"} {
					if strings.Contains(guide, "curl -i http://127.0.0.1:8080"+route) != tc.api {
						t.Errorf("unexpected quickstart for %s with API=%t", route, tc.api)
					}
				}
				if !strings.Contains(guide, tc.want) || strings.Contains(guide, tc.forbid) {
					t.Fatalf("quickstart must mention %q and omit %q:\n%s", tc.want, tc.forbid, guide)
				}
			})
		}
	}
}

func TestRenderProjectGitignoreSQLiteFiles(t *testing.T) {
	sqliteLines := func(name string) []string {
		return []string{"/" + name + ".db", "/" + name + ".db-journal", "/" + name + ".db-wal", "/" + name + ".db-shm"}
	}

	cases := []struct {
		name       string
		cli        bool
		api        bool
		daemon     bool
		storage    spec.StorageKind
		wantIgnore bool
		// Composition roots whose default SQLite path must equal the ignored file.
		defaultDSNFiles []string
	}{
		{name: "sqlite-api", api: true, storage: spec.StorageSQLite, wantIgnore: true, defaultDSNFiles: []string{"cmd/ledger-api/main.go"}},
		{name: "sqlite-daemon", daemon: true, storage: spec.StorageSQLite, wantIgnore: true, defaultDSNFiles: []string{"internal/daemon/daemon.go"}},
		{name: "sqlite-cli-daemon", cli: true, api: true, daemon: true, storage: spec.StorageSQLite, wantIgnore: true, defaultDSNFiles: []string{"internal/cli/cli.go", "internal/daemon/daemon.go"}},
		// Without HTTP or a daemon there is no make run target and nothing opens <name>.db.
		{name: "sqlite-library", storage: spec.StorageSQLite},
		{name: "sqlite-cli-only", cli: true, storage: spec.StorageSQLite},
		{name: "postgres", api: true, storage: spec.StoragePostgres},
		{name: "no-storage", api: true, storage: spec.StorageNone},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := spec.ProjectConfig{
				Name:    "ledger-api",
				Module:  "github.com/acme/ledger-api",
				CLI:     tc.cli,
				API:     tc.api,
				Daemon:  tc.daemon,
				Storage: tc.storage,
			}
			files, err := templates.RenderProject(cfg)
			if err != nil {
				t.Fatalf("RenderProject(%s): %v", tc.name, err)
			}
			byPath := map[string]string{}
			for _, f := range files {
				byPath[f.Path] = string(f.Content)
			}
			gitignore := strings.Split(byPath[".gitignore"], "\n")

			for _, line := range sqliteLines(cfg.Name) {
				if got := slices.Contains(gitignore, line); got != tc.wantIgnore {
					t.Errorf(".gitignore contains %q = %v, want %v:\n%s", line, got, tc.wantIgnore, byPath[".gitignore"])
				}
			}
			for _, file := range tc.defaultDSNFiles {
				if want := strconv.Quote(cfg.Name + ".db"); !strings.Contains(byPath[file], want) {
					t.Errorf("%s no longer defaults the SQLite path to %s; update gitignore.tmpl", file, want)
				}
			}
		})
	}
}

func TestStatusContractGuidance(t *testing.T) {
	const command = "scripts/go-test-nonempty.sh TestServerHealthEndpoints -count=1 -run '^TestServerHealthEndpoints$' ./internal/api"
	for _, tc := range []struct {
		lang, apiText, webText string
	}{
		{"en", "HTTP contract test", "The UI tests"},
		{"pt-BR", "teste de contrato HTTP", "Os testes da interface"},
		{"pt", "teste de contrato HTTP", "Os testes da interface"},
	} {
		for _, mode := range []string{"base", "api", "web"} {
			t.Run(tc.lang+"/"+mode, func(t *testing.T) {
				cfg := spec.Default("orders")
				cfg.DocsLang = tc.lang
				cfg.API, cfg.Web = mode == "api", mode == "web"
				files, err := templates.RenderProject(cfg)
				if err != nil {
					t.Fatal(err)
				}
				var guide string
				for _, file := range files {
					if file.Path == "docs/getting-started/quickstart.md" {
						guide = string(file.Content)
					}
				}
				if guide == "" || strings.Contains(guide, command) != cfg.HasHTTP() ||
					strings.Contains(guide, tc.apiText) != cfg.HasHTTP() || strings.Contains(guide, tc.webText) != cfg.Web {
					t.Fatalf("contract guidance does not match the selected language and features:\n%s", guide)
				}
			})
		}
	}
}

func TestRenderProjectLocalesDefaultPTBRAndHybrid(t *testing.T) {
	cases := []struct {
		name           string
		docsLang       string
		specsLang      string
		wantDocsLang   string
		wantSpecsLang  string
		wantAgentsSub  string
		wantWebGuide   string
		wantSPALang    string
		wantQMLTooltip string
	}{
		{
			name:           "default en",
			docsLang:       "",
			specsLang:      "",
			wantDocsLang:   "en",
			wantSpecsLang:  "en",
			wantAgentsSub:  "# Repository Guidelines: locale-demo",
			wantWebGuide:   "Commit `web/package-lock.json`",
			wantSPALang:    `<html lang="en">`,
			wantQMLTooltip: `tooltipText: root.available ? "Locale Demo active" : "Locale Demo unavailable"`,
		},
		{
			name:           "pt-BR full",
			docsLang:       "pt-br",
			specsLang:      "pt-BR",
			wantDocsLang:   "pt-BR",
			wantSpecsLang:  "pt-BR",
			wantAgentsSub:  "# Diretrizes do Repositório: locale-demo",
			wantWebGuide:   "Versione `web/package-lock.json`",
			wantSPALang:    `<html lang="pt-BR">`,
			wantQMLTooltip: `tooltipText: root.available ? "Locale Demo ativo" : "Locale Demo indisponível"`,
		},
		{
			name:           "hybrid en docs and pt-BR specs",
			docsLang:       "en",
			specsLang:      "pt-br",
			wantDocsLang:   "en",
			wantSpecsLang:  "pt-BR",
			wantAgentsSub:  "# Repository Guidelines: locale-demo",
			wantWebGuide:   "Commit `web/package-lock.json`",
			wantSPALang:    `<html lang="en">`,
			wantQMLTooltip: `tooltipText: root.available ? "Locale Demo active" : "Locale Demo unavailable"`,
		},
		{
			name:           "other bcp47 es",
			docsLang:       "es",
			specsLang:      "es",
			wantDocsLang:   "es",
			wantSpecsLang:  "es",
			wantAgentsSub:  "# Repository Guidelines: locale-demo",
			wantWebGuide:   "Commit `web/package-lock.json`",
			wantSPALang:    `<html lang="es">`,
			wantQMLTooltip: `tooltipText: root.available ? "Locale Demo active" : "Locale Demo unavailable"`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := spec.ProjectConfig{
				Name:      "locale-demo",
				Module:    "github.com/acme/locale-demo",
				DocsLang:  tc.docsLang,
				SpecsLang: tc.specsLang,
				Web:       true,
				Omarchy:   true,
			}
			files, err := templates.RenderProject(cfg)
			if err != nil {
				t.Fatalf("RenderProject(%s): %v", tc.name, err)
			}
			byPath := map[string]templates.File{}
			for _, f := range files {
				byPath[f.Path] = f
			}

			agents := string(byPath["AGENTS.md"].Content)
			if !strings.Contains(agents, tc.wantAgentsSub) {
				t.Errorf("AGENTS.md missing %q:\n%s", tc.wantAgentsSub, agents)
			}
			for _, required := range []string{
				"Code, comments, CLI, Makefile, commits:** `en`",
				"Living documentation (`docs/`):** `" + tc.wantDocsLang + "`",
				"Specs (`specs/`):** `" + tc.wantSpecsLang + "`",
			} {
				if !strings.Contains(agents, required) {
					t.Errorf("AGENTS.md missing explicit language rule %q:\n%s", required, agents)
				}
			}

			if _, hasClaude := byPath["CLAUDE.md"]; hasClaude {
				t.Errorf("CLAUDE.md must not be rendered for locale %s", tc.name)
			}

			guide := string(byPath["docs/getting-started/quickstart.md"].Content)
			if !strings.Contains(guide, tc.wantWebGuide) || !strings.Contains(guide, "internal/ui/dist/.gitkeep") {
				t.Errorf("missing localized web build guidance:\n%s", guide)
			}
			spaHTML := string(byPath["web/index.html"].Content)
			if !strings.Contains(spaHTML, tc.wantSPALang) {
				t.Errorf("web/index.html missing %q:\n%s", tc.wantSPALang, spaHTML)
			}
			sidebar := string(byPath["docs/_sidebar.md"].Content)
			if strings.Count(sidebar, "](/architecture/adr/) <!-- adr -->") != 1 || strings.Contains(sidebar, "0001-initial-architecture.md") {
				t.Errorf("docs/_sidebar.md must keep O(1) /architecture/adr/ entry without individual ADRs:\n%s", sidebar)
			}
			if !strings.Contains(string(byPath["docs/README.md"].Content), "](architecture/adr/)") ||
				!strings.Contains(agents, "docs/architecture/adr/") {
				t.Error("home and agent guidance must point to the generated architecture decisions")
			}
			for path := range byPath {
				if strings.HasPrefix(path, "docs/adr/") {
					t.Errorf("unexpected root ADR file %q", path)
				}
			}
			adrIndex := string(byPath["docs/architecture/adr/README.md"].Content)
			if !strings.Contains(adrIndex, "(0001-initial-architecture.md)") || !strings.Contains(adrIndex, "| 0001 |") {
				t.Errorf("docs/architecture/adr/README.md must render 5-column GFM table with relative ADR link:\n%s", adrIndex)
			}
			// ADRs are amended in place (dated Status line), so neither the ADR index nor the docs home
			// page may call them immutable.
			for _, path := range []string{"docs/architecture/adr/README.md", "docs/README.md"} {
				content := string(byPath[path].Content)
				if strings.Contains(content, "immutable") || strings.Contains(content, "imutáve") {
					t.Errorf("%s must not call ADRs immutable:\n%s", path, content)
				}
			}
			adr0001 := string(byPath["docs/architecture/adr/0001-initial-architecture.md"].Content)
			if !strings.Contains(adr0001, "](./)") {
				t.Errorf("docs/architecture/adr/0001-initial-architecture.md must include relative ./ back-link:\n%s", adr0001)
			}
			qml := string(byPath["internal/omarchy/plugin/BarWidget.qml"].Content)
			if !strings.Contains(qml, tc.wantQMLTooltip) {
				t.Errorf("internal/omarchy/plugin/BarWidget.qml missing %q:\n%s", tc.wantQMLTooltip, qml)
			}
		})
	}
}

var mermaidEdgeRe = regexp.MustCompile(`^\s*([A-Z]+)\s+-->\s+([A-Z]+)\s*$`)

func TestRenderProjectArchitectureOverview(t *testing.T) {
	cases := []struct {
		name           string
		cfg            spec.ProjectConfig
		wantSubstrings []string
		forbidStrings  []string
	}{
		{
			name: "base-en",
			cfg:  spec.Default("acme-core"),
			wantSubstrings: []string{
				"## Layer Diagram",
				"  CMD --> HEALTH\n",
				"  CMD --> PKG\n",
				"## Lint-Enforced Boundaries (`depguard`)",
				"dotless module",
				"`internal/omarchy`",
				"## Where New Code Goes",
				"`internal/contract/`",
				"`TestDocsSidebar`",
			},
			forbidStrings: []string{
				"DAEMON",
				"CLI",
				"API",
				"OMARCHY",
				"packaging/systemd/",
				"-. \"opens\" .->",
				"Onde Colocar Código Novo",
			},
		},
		{
			name: "base-pt-BR",
			cfg: func() spec.ProjectConfig {
				cfg := spec.Default("acme-core")
				cfg.DocsLang = "pt-BR"
				return cfg
			}(),
			wantSubstrings: []string{
				"## Diagrama de Camadas",
				"  CMD --> HEALTH\n",
				"  CMD --> PKG\n",
				"## Fronteiras Verificadas em Lint (`depguard`)",
				"módulo sem ponto",
				"`internal/omarchy`",
				"## Onde Colocar Código Novo",
				"`internal/contract/`",
				"`TestDocsSidebar`",
			},
			forbidStrings: []string{
				"Where New Code Goes",
				"-. \"abre\" .->",
				"OMARCHY",
			},
		},
		{
			name: "base-storage-en",
			cfg: spec.ProjectConfig{
				Name:    "store-only",
				Module:  "github.com/acme/store-only",
				Storage: spec.StorageSQLite,
			},
			wantSubstrings: []string{
				"  CMD --> HEALTH\n",
				"  CMD --> PKG\n",
				"  CMD --> ADAPTER\n",
				"  ADAPTER --> HEALTH\n",
				"Packages pointing to `storage/sqlite` close the SQLite connections they open.",
			},
			forbidStrings: []string{
				"CLI",
				"DAEMON",
			},
		},
		{
			name: "daemon-only-en",
			cfg: spec.ProjectConfig{
				Name:   "worker-svc",
				Module: "github.com/acme/worker-svc",
				Daemon: true,
			},
			wantSubstrings: []string{
				"  CMD --> DAEMON\n",
				"`packaging/systemd/worker-svc.service`",
			},
			forbidStrings: []string{
				"CMD --> PKG",
				"DAEMON --> HEALTH",
				"API",
			},
		},
		{
			name: "cli-storage-no-api-en",
			cfg: spec.ProjectConfig{
				Name:    "tool-db",
				Module:  "github.com/acme/tool-db",
				CLI:     true,
				Storage: spec.StorageSQLite,
			},
			wantSubstrings: []string{
				"  CMD --> CLI\n",
				"  CLI --> HEALTH\n",
				"  CLI --> PKG\n",
				"  ADAPTER --> HEALTH\n",
			},
			forbidStrings: []string{
				"CMD --> PKG",
				"CLI --> ADAPTER",
				"CMD --> ADAPTER",
				"Packages pointing to `storage/",
			},
		},
		{
			name: "cli-api-storage-en",
			cfg: spec.ProjectConfig{
				Name:    "order-svc",
				Module:  "github.com/acme/order-svc",
				CLI:     true,
				API:     true,
				Storage: spec.StorageSQLite,
			},
			wantSubstrings: []string{
				"## Layer Diagram",
				"  CMD --> CLI\n",
				"  CLI --> API\n",
				"  CLI --> HEALTH\n",
				"  CLI --> PKG\n",
				"  CLI --> ADAPTER\n",
				"  API --> HEALTH\n",
				"  API --> PKG\n",
				"  ADAPTER --> HEALTH\n",
				"## Where New Code Goes",
				"`internal/contract/`",
			},
			forbidStrings: []string{
				"CMD --> PKG",
				"DAEMON",
				"OMARCHY",
				"packaging/systemd/",
			},
		},
		{
			name: "cli-api-storage-pt-BR",
			cfg: spec.ProjectConfig{
				Name:     "order-svc",
				Module:   "github.com/acme/order-svc",
				DocsLang: "pt-BR",
				CLI:      true,
				API:      true,
				Storage:  spec.StoragePostgres,
			},
			wantSubstrings: []string{
				"## Diagrama de Camadas",
				"  CMD --> CLI\n",
				"  CLI --> API\n",
				"  CLI --> ADAPTER\n",
				"  API --> HEALTH\n",
				"## Onde Colocar Código Novo",
				"`postgres-adapter-boundary`",
			},
			forbidStrings: []string{
				"CMD --> PKG",
				"Where New Code Goes",
				"OMARCHY",
			},
		},
		{
			name: "full-all-6-en",
			cfg: spec.ProjectConfig{
				Name:    "pulse-hub",
				Module:  "github.com/acme/pulse-hub",
				CLI:     true,
				API:     true,
				Storage: spec.StorageSQLite,
				Web:     true,
				Daemon:  true,
				Omarchy: true,
			},
			wantSubstrings: []string{
				"## Layer Diagram",
				"OMARCHY[\"internal/omarchy<br/>Omarchy Plugin (plugin/)\"]",
				"  CMD --> CLI\n",
				"  CLI --> DAEMON\n",
				"  CLI --> API\n",
				"  CLI --> HEALTH\n",
				"  CLI --> PKG\n",
				"  CLI --> ADAPTER\n",
				"  DAEMON --> API\n",
				"  DAEMON --> HEALTH\n",
				"  DAEMON --> ADAPTER\n",
				"  API --> UI\n",
				"  API --> HEALTH\n",
				"  API --> PKG\n",
				"  ADAPTER --> HEALTH\n",
				"## Where New Code Goes",
				"`packaging/systemd/pulse-hub.service`",
				"`internal/omarchy/plugin/`",
				"## Omarchy Bar Plugin (`internal/omarchy/`)",
				"`internal/contract/`",
				"`TestDocsSidebar`",
			},
			forbidStrings: []string{
				"CMD --> PKG",
				// Only embed_test.go imports internal/omarchy, so the binary does not carry the plugin.
				"embedded into the binary",
			},
		},
		{
			name: "full-all-6-pt-BR",
			cfg: spec.ProjectConfig{
				Name:     "pulse-hub",
				Module:   "github.com/acme/pulse-hub",
				DocsLang: "pt-BR",
				CLI:      true,
				API:      true,
				Storage:  spec.StorageSQLite,
				Web:      true,
				Daemon:   true,
				Omarchy:  true,
			},
			wantSubstrings: []string{
				"## Diagrama de Camadas",
				"OMARCHY[\"internal/omarchy<br/>Plugin Omarchy (plugin/)\"]",
				"  CMD --> CLI\n",
				"  CLI --> DAEMON\n",
				"  CLI --> API\n",
				"  CLI --> ADAPTER\n",
				"  DAEMON --> API\n",
				"  DAEMON --> HEALTH\n",
				"  DAEMON --> ADAPTER\n",
				"  API --> UI\n",
				"  API --> HEALTH\n",
				"## Onde Colocar Código Novo",
				"`packaging/systemd/pulse-hub.service`",
				"`internal/omarchy/plugin/`",
				"## Plugin de Barra Omarchy (`internal/omarchy/`)",
				"`internal/contract/`",
				"`TestDocsSidebar`",
			},
			forbidStrings: []string{
				"CMD --> PKG",
				"Where New Code Goes",
				"embutidos no binário",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := tc.cfg
			cfg.Normalize()

			files, err := templates.RenderProject(cfg)
			if err != nil {
				t.Fatalf("RenderProject(%s): %v", tc.name, err)
			}
			byPath := map[string]templates.File{}
			for _, f := range files {
				byPath[f.Path] = f
			}

			overview := string(byPath["docs/architecture/overview.md"].Content)

			for _, retired := range []string{"internal/domain/health.go", "internal/storage/store.go"} {
				if _, ok := byPath[retired]; ok {
					t.Errorf("starter still generates %q", retired)
				}
			}
			_, hasProbe := byPath["internal/health/storage.go"]
			if hasProbe != (cfg.Storage != spec.StorageNone) {
				t.Errorf("health probe presence = %t with storage %q", hasProbe, cfg.Storage)
			}
			for _, banned := range []string{"theme: dark", "—", "Day 0", "Day 2", "Dia 0", "Dia 2", "storage.Store", "internal/domain"} {
				if strings.Contains(overview, banned) {
					t.Errorf("docs/architecture/overview.md must not contain %q", banned)
				}
			}
			for _, want := range tc.wantSubstrings {
				if !strings.Contains(overview, want) {
					t.Errorf("docs/architecture/overview.md missing %q\n--- rendered ---\n%s", want, overview)
				}
			}
			for _, forbid := range tc.forbidStrings {
				if strings.Contains(overview, forbid) {
					t.Errorf("docs/architecture/overview.md must not contain %q\n--- rendered ---\n%s", forbid, overview)
				}
			}

			gotEdges := extractMermaidEdges(t, overview)
			wantEdges := extractGoImportEdges(t, cfg, files)
			// The overview states that only embed_test.go imports internal/omarchy.
			for edge := range wantEdges {
				if strings.HasSuffix(edge, "->OMARCHY") {
					t.Errorf("non-test import edge %s contradicts the overview's Omarchy plugin section", edge)
				}
			}
			if !maps.Equal(gotEdges, wantEdges) {
				t.Errorf("Mermaid edges do not match real Go imports:\n  got:  %v\n  want: %v\n--- overview ---\n%s",
					sortedKeys(gotEdges), sortedKeys(wantEdges), overview)
			}

			lintCfg := string(byPath[".golangci.yml"].Content)
			for _, suffix := range []string{"$", "/"} {
				wantDeny := "pkg: " + cfg.Module + "/internal/omarchy" + suffix + "\n"
				if !strings.Contains(lintCfg, wantDeny) {
					t.Errorf(".golangci.yml health-boundary missing %q:\n%s", wantDeny, lintCfg)
				}
			}
			for _, path := range []string{"AGENTS.md", "docs/architecture/overview.md"} {
				for _, scope := range []string{"`public-metadata`", "DO NOT EDIT"} {
					if !strings.Contains(string(byPath[path].Content), scope) {
						t.Errorf("%s omits the lint scope for %q", path, scope)
					}
				}
			}
		})
	}
}

func TestRenderProjectArchitectureOverviewAllCombinations(t *testing.T) {
	bools := []bool{false, true}
	storages := []spec.StorageKind{spec.StorageNone, spec.StorageSQLite}

	for _, cli := range bools {
		for _, api := range bools {
			for _, web := range bools {
				for _, daemon := range bools {
					for _, storage := range storages {
						for _, omarchy := range bools {
							cfg := spec.ProjectConfig{
								Name:    "matrix-app",
								Module:  "github.com/acme/matrix-app",
								CLI:     cli,
								API:     api,
								Web:     web,
								Daemon:  daemon,
								Storage: storage,
								Omarchy: omarchy,
							}
							cfg.Normalize()

							files, err := templates.RenderProject(cfg)
							if err != nil {
								t.Fatalf("RenderProject(%+v): %v", cfg, err)
							}
							var overview string
							for _, f := range files {
								if f.Path == "docs/architecture/overview.md" {
									overview = string(f.Content)
									break
								}
							}
							if overview == "" {
								t.Fatalf("missing docs/architecture/overview.md for %+v", cfg)
							}
							if strings.Contains(overview, "\n\n\n") || strings.Contains(overview, "end  ") {
								t.Errorf("malformed whitespace in overview.md for caps %v:\n%s", cfg.Capabilities(), overview)
							}
							gotEdges := extractMermaidEdges(t, overview)
							wantEdges := extractGoImportEdges(t, cfg, files)
							if !maps.Equal(gotEdges, wantEdges) {
								t.Errorf("caps %v Mermaid edges mismatch:\n  got:  %v\n  want: %v",
									cfg.Capabilities(), sortedKeys(gotEdges), sortedKeys(wantEdges))
							}
						}
					}
				}
			}
		}
	}
}

func extractMermaidEdges(t *testing.T, markdown string) map[string]bool {
	t.Helper()
	_, after, ok := strings.Cut(markdown, "```mermaid\n")
	if !ok {
		t.Fatalf("missing mermaid code fence in overview.md")
	}
	block, _, ok := strings.Cut(after, "\n```")
	if !ok {
		t.Fatalf("unterminated mermaid code fence in overview.md")
	}
	edges := map[string]bool{}
	for _, line := range strings.Split(block, "\n") {
		if m := mermaidEdgeRe.FindStringSubmatch(line); m != nil {
			key := m[1] + "->" + m[2]
			if edges[key] {
				t.Errorf("duplicate direct import arrow %q", line)
			}
			edges[key] = true
			continue
		}
		if strings.Contains(line, "-->") || strings.Contains(line, ".->") {
			t.Errorf("unparsed Mermaid arrow line: %q", line)
		}
	}
	return edges
}

func extractGoImportEdges(t *testing.T, cfg spec.ProjectConfig, files []templates.File) map[string]bool {
	t.Helper()
	fset := token.NewFileSet()
	edges := map[string]bool{}
	modPrefix := cfg.Module + "/"

	for _, f := range files {
		if !strings.HasSuffix(f.Path, ".go") || strings.HasSuffix(f.Path, "_test.go") {
			continue
		}
		srcNode, ok := goDirToMermaidNode(cfg, path.Dir(f.Path))
		if !ok {
			continue
		}
		parsed, err := parser.ParseFile(fset, f.Path, f.Content, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse imports of %s: %v", f.Path, err)
		}
		for _, imp := range parsed.Imports {
			impPath, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				t.Fatalf("unquote import %s in %s: %v", imp.Path.Value, f.Path, err)
			}
			rel, ok := strings.CutPrefix(impPath, modPrefix)
			if !ok {
				continue
			}
			dstNode, ok := goDirToMermaidNode(cfg, rel)
			if !ok {
				t.Fatalf("unmapped internal import %q in %s", impPath, f.Path)
			}
			edges[srcNode+"->"+dstNode] = true
		}
	}
	return edges
}

func goDirToMermaidNode(cfg spec.ProjectConfig, relDir string) (string, bool) {
	switch relDir {
	case "cmd/" + cfg.Name:
		return "CMD", true
	case "internal/cli":
		return "CLI", true
	case "internal/daemon":
		return "DAEMON", true
	case "internal/api":
		return "API", true
	case "internal/ui":
		return "UI", true
	case "internal/omarchy":
		return "OMARCHY", true
	case "internal/health":
		return "HEALTH", true
	case "pkg/" + cfg.PackageName():
		return "PKG", true
	case "internal/storage/" + string(cfg.Storage):
		if cfg.HasStorage() {
			return "ADAPTER", true
		}
		return "", false
	default:
		return "", false
	}
}

func sortedKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func TestStarterWorkflowOwnership(t *testing.T) {
	for _, stack := range []string{spec.StackGo, spec.StackTypeScript} {
		for _, lang := range []string{"en", "pt-BR"} {
			files, err := templates.RenderProject(spec.ProjectConfig{Name: "sample", Stack: stack, DocsLang: lang, SpecsLang: lang})
			if err != nil {
				t.Fatal(err)
			}
			for _, file := range files {
				if file.Path == ".faber.json" || strings.HasPrefix(file.Path, ".agents/") ||
					strings.HasPrefix(file.Path, "specs/") || strings.HasPrefix(file.Path, ".claude/") {
					t.Errorf("Sator template owns workflow file %s", file.Path)
				}
				text := string(file.Content)
				mentionsReview := strings.Contains(strings.ToLower(text), "sator check") || strings.Contains(strings.ToLower(text), "sator map")
				if (stack != spec.StackGo || !strings.HasSuffix(file.Path, ".md")) && mentionsReview {
					t.Errorf("%s/%s %s uses the Go review outside Go guides", stack, lang, file.Path)
				}
				if stack == spec.StackGo && file.Path == "docs/architecture/overview.md" {
					limit := "omitted imports"
					if lang == "pt-BR" {
						limit = "imports omitidos"
					}
					if !strings.Contains(text, "sator check --only go.direct-import") || !strings.Contains(text, limit) ||
						!strings.Contains(text, "sator check --exact cmd/sample") || !strings.Contains(text, "sator map --from internal/health") {
						t.Errorf("%s overview omits the optional review or its scope", lang)
					}
				}
				if file.Path == "AGENTS.md" || file.Path == "README.md" {
					if stack == spec.StackGo && !strings.Contains(text, "sator check") {
						t.Errorf("%s/%s %s omits the optional review", stack, lang, file.Path)
					}
					if !strings.Contains(text, "faber check") || !strings.Contains(text, "specs/README.md") {
						t.Errorf("%s/%s %s omits the installed workflow", stack, lang, file.Path)
					}
				} else if !strings.HasSuffix(file.Path, ".md") && strings.Contains(strings.ToLower(text), "faber") {
					t.Errorf("%s/%s %s depends on Faber outside the workflow guides", stack, lang, file.Path)
				}
				if stack == spec.StackTypeScript && file.Path == "docs/README.md" && !strings.Contains(text, "requirements.md") {
					t.Errorf("%s/%s %s omits the requirements record", stack, lang, file.Path)
				}
				for _, phrase := range []string{"sator update", "sator init", ".claude/skills/", "Golden Path", "Agent-First", "faber-implement", "faber-specify", "spec.md"} {
					if strings.Contains(text, phrase) {
						t.Errorf("%s/%s %s contains retired phrase %q", stack, lang, file.Path, phrase)
					}
				}
			}
		}
	}
}

func TestStarterADRFormatAndTypeScriptHardening(t *testing.T) {
	for _, stack := range []string{spec.StackGo, spec.StackTypeScript} {
		for _, tc := range []struct {
			lang      string
			wantTitle string
		}{
			{"en", map[string]string{spec.StackGo: "Initial Architecture and Enforced Guardrails", spec.StackTypeScript: "Standalone HTTP service"}[stack]},
			{"pt-BR", map[string]string{spec.StackGo: "Arquitetura Inicial e Guardrails Verificados", spec.StackTypeScript: "Serviço HTTP independente"}[stack]}, //nolint:misspell // Portuguese ADR title.
		} {
			t.Run(stack+"/"+tc.lang, func(t *testing.T) {
				files, err := templates.RenderProject(spec.ProjectConfig{Name: "sample", Stack: stack, DocsLang: tc.lang, SpecsLang: tc.lang})
				if err != nil {
					t.Fatal(err)
				}
				byPath := map[string]string{}
				for _, f := range files {
					byPath[f.Path] = string(f.Content)
				}
				adrIndex := byPath["docs/architecture/adr/README.md"]
				adr0001 := byPath["docs/architecture/adr/0001-initial-architecture.md"]
				wantRow := "[" + tc.wantTitle + "](0001-initial-architecture.md)"
				wantH1 := "# ADR 0001 — " + tc.wantTitle
				if !strings.Contains(adrIndex, wantRow) {
					t.Errorf("catalog missing %q:\n%s", wantRow, adrIndex)
				}
				if !strings.Contains(adr0001, wantH1) {
					t.Errorf("ADR 0001 missing %q:\n%s", wantH1, adr0001)
				}
				if !strings.Contains(byPath["docs/README.md"], "faber docs init") || !strings.Contains(byPath["docs/README.md"], "faber docs check") {
					t.Errorf("%s/%s docs/README.md missing portal setup tip:\n%s", stack, tc.lang, byPath["docs/README.md"])
				}
				if stack == spec.StackTypeScript {
					if !strings.Contains(byPath["docs/README.md"], "execution.md") {
						t.Errorf("TypeScript docs/README.md missing execution.md workflow step:\n%s", byPath["docs/README.md"])
					}
					if tc.lang == "pt-BR" && !strings.Contains(byPath["AGENTS.md"], "# Diretrizes do Repositório: sample") {
						t.Errorf("TypeScript AGENTS.md not localized for pt-BR:\n%s", byPath["AGENTS.md"])
					}
					ciYML := byPath[".github/workflows/ci.yml"]
					if !strings.Contains(ciYML, "concurrency:") || !strings.Contains(ciYML, "timeout-minutes:") {
						t.Errorf("TypeScript ci.yml missing concurrency or timeout-minutes:\n%s", ciYML)
					}
					if strings.Contains(byPath["docs/README.md"], `class="learning-paths"`) {
						t.Errorf("TypeScript docs/README.md should not rely on unstyled Docsify HTML:\n%s", byPath["docs/README.md"])
					}
				}
			})
		}
	}
}
