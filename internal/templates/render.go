// Package templates embeds and deterministically renders project starter files.
package templates

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"
	"text/template"
	"time"

	"github.com/opus-domini/sator/internal/spec"
)

//go:embed all:assets
var assetsFS embed.FS

// File represents a single rendered output file ready to write to disk.
type File struct {
	Path       string
	Content    []byte
	Executable bool
}

type templateData struct {
	spec.ProjectConfig
	PackageName          string
	Title                string
	EnvPrefix            string
	OmarchyPluginID      string
	DocsIsPTBR           bool
	SpecsIsPTBR          bool
	HasStorage           bool
	HasSQLite            bool
	HasPostgres          bool
	HasMySQL             bool
	HasMariaDB           bool
	StoragePackage       string
	StorageDriverModule  string
	StorageDriverVersion string
	StorageDisplayName   string
	StorageDSNFlag       string
	StorageDSNEnvVar     string
	StorageDSNDefault    string
	StorageDSNHelp       string
	HasHTTP              bool
	CobraVersion         string
	NodeVersion          string
	NPMVersion           string
	GolangCILintVersion  string
	GovulncheckVersion   string
	Date                 string
}

var templateFuncs = template.FuncMap{
	"goQuote": strconv.Quote,
	"jsonQuote": func(s string) (string, error) {
		b, err := json.Marshal(s)
		if err != nil {
			return "", err
		}
		return string(b), nil
	},
}

type entry struct {
	src        string
	dst        func(spec.ProjectConfig) string
	when       func(spec.ProjectConfig) bool
	executable bool
	raw        bool
}

func fixed(path string) func(spec.ProjectConfig) string {
	return func(spec.ProjectConfig) string { return path }
}

func always(spec.ProjectConfig) bool { return true }

func forGo(c spec.ProjectConfig) bool { return c.Stack == spec.StackGo }

func forTypeScript(c spec.ProjectConfig) bool { return c.Stack == spec.StackTypeScript }

var checkEntries = []entry{
	{src: "assets/checks/scripts/docs-check.mjs", dst: fixed("scripts/docs-check.mjs"), when: forTypeScript, raw: true},
	{src: "assets/checks/scripts/domain-imports.mjs", dst: fixed("scripts/domain-imports.mjs"), when: forTypeScript, raw: true},
	{src: "assets/checks/scripts/test-nonempty.mjs", dst: fixed("scripts/test-nonempty.mjs"), when: forTypeScript, raw: true},
	{src: "assets/checks/scripts/go-test-nonempty.sh", dst: fixed("scripts/go-test-nonempty.sh"), when: forGo, executable: true, raw: true},
	{src: "assets/checks/contract/docs_test.go.tmpl", dst: fixed("internal/contract/docs_test.go"), when: forGo, raw: true},
}

var sharedEntries = []entry{
	{src: "assets/base/docs/_sidebar.md.tmpl", dst: fixed("docs/_sidebar.md"), when: always},
	{src: "assets/base/editorconfig.tmpl", dst: fixed(".editorconfig"), when: always},
	{src: "assets/base/LICENSE.tmpl", dst: fixed("LICENSE"), when: always},
}

var goEntries = []entry{
	{src: "assets/base/go.mod.tmpl", dst: fixed("go.mod"), when: always},
	{src: "assets/base/mise.toml.tmpl", dst: fixed("mise.toml"), when: always},
	{src: "assets/base/gitignore.tmpl", dst: fixed(".gitignore"), when: always},
	{src: "assets/base/golangci.yml.tmpl", dst: fixed(".golangci.yml"), when: always},
	{src: "assets/base/Makefile.tmpl", dst: fixed("Makefile"), when: always},
	{src: "assets/base/ci.yml.tmpl", dst: fixed(".github/workflows/ci.yml"), when: always},
	{src: "assets/base/AGENTS.md.tmpl", dst: fixed("AGENTS.md"), when: always},
	{src: "assets/base/README.md.tmpl", dst: fixed("README.md"), when: always},
	{src: "assets/base/docs/README.md.tmpl", dst: fixed("docs/README.md"), when: always},
	{src: "assets/base/docs/getting-started/quickstart.md.tmpl", dst: fixed("docs/getting-started/quickstart.md"), when: always},
	{src: "assets/base/docs/architecture/overview.md.tmpl", dst: fixed("docs/architecture/overview.md"), when: always},
	{src: "assets/base/docs/architecture/adr/README.md.tmpl", dst: fixed("docs/architecture/adr/README.md"), when: always},
	{src: "assets/base/docs/architecture/adr/0001-initial-architecture.md.tmpl", dst: fixed("docs/architecture/adr/0001-initial-architecture.md"), when: always},
	{
		src:  "assets/base/pkg/version.go.tmpl",
		dst:  func(c spec.ProjectConfig) string { return "pkg/" + c.PackageName() + "/version.go" },
		when: always,
	},
	{
		src:  "assets/base/pkg/version_test.go.tmpl",
		dst:  func(c spec.ProjectConfig) string { return "pkg/" + c.PackageName() + "/version_test.go" },
		when: always,
	},
	{src: "assets/base/internal/health/health.go.tmpl", dst: fixed("internal/health/health.go"), when: always},
	{src: "assets/base/internal/health/health_test.go.tmpl", dst: fixed("internal/health/health_test.go"), when: always},
	{
		src:  "assets/base/cmd/main.go.tmpl",
		dst:  func(c spec.ProjectConfig) string { return "cmd/" + c.Name + "/main.go" },
		when: always,
	},

	// CLI capability
	{src: "assets/cli/cli.go.tmpl", dst: fixed("internal/cli/cli.go"), when: func(c spec.ProjectConfig) bool { return c.CLI }},
	{src: "assets/cli/help.go.tmpl", dst: fixed("internal/cli/help.go"), when: func(c spec.ProjectConfig) bool { return c.CLI }},
	{src: "assets/cli/version.go.tmpl", dst: fixed("internal/cli/version.go"), when: func(c spec.ProjectConfig) bool { return c.CLI }},
	{src: "assets/cli/doctor.go.tmpl", dst: fixed("internal/cli/doctor.go"), when: func(c spec.ProjectConfig) bool { return c.CLI }},
	{src: "assets/cli/completion.go.tmpl", dst: fixed("internal/cli/completion.go"), when: func(c spec.ProjectConfig) bool { return c.CLI }},
	{src: "assets/cli/cli_test.go.tmpl", dst: fixed("internal/cli/cli_test.go"), when: func(c spec.ProjectConfig) bool { return c.CLI }},

	// HTTP API capability
	{src: "assets/api/dto.go.tmpl", dst: fixed("internal/api/dto.go"), when: func(c spec.ProjectConfig) bool { return c.HasHTTP() }},
	{src: "assets/api/server.go.tmpl", dst: fixed("internal/api/server.go"), when: func(c spec.ProjectConfig) bool { return c.HasHTTP() }},
	{src: "assets/api/server_test.go.tmpl", dst: fixed("internal/api/server_test.go"), when: func(c spec.ProjectConfig) bool { return c.HasHTTP() }},

	// Storage capability (port + engine adapter)
	{src: "assets/base/internal/health/storage.go.tmpl", dst: fixed("internal/health/storage.go"), when: func(c spec.ProjectConfig) bool { return c.HasStorage() }},
	{src: "assets/storage/sqlite/store.go.tmpl", dst: fixed("internal/storage/sqlite/store.go"), when: func(c spec.ProjectConfig) bool { return c.HasSQLite() }},
	{src: "assets/storage/sqlite/store_test.go.tmpl", dst: fixed("internal/storage/sqlite/store_test.go"), when: func(c spec.ProjectConfig) bool { return c.HasSQLite() }},
	{src: "assets/storage/postgres/store.go.tmpl", dst: fixed("internal/storage/postgres/store.go"), when: func(c spec.ProjectConfig) bool { return c.HasPostgres() }},
	{src: "assets/storage/postgres/store_test.go.tmpl", dst: fixed("internal/storage/postgres/store_test.go"), when: func(c spec.ProjectConfig) bool { return c.HasPostgres() }},
	{src: "assets/storage/mysql/store.go.tmpl", dst: fixed("internal/storage/mysql/store.go"), when: func(c spec.ProjectConfig) bool { return c.HasMySQL() }},
	{src: "assets/storage/mysql/store_test.go.tmpl", dst: fixed("internal/storage/mysql/store_test.go"), when: func(c spec.ProjectConfig) bool { return c.HasMySQL() }},
	{src: "assets/storage/mariadb/store.go.tmpl", dst: fixed("internal/storage/mariadb/store.go"), when: func(c spec.ProjectConfig) bool { return c.HasMariaDB() }},
	{src: "assets/storage/mariadb/store_test.go.tmpl", dst: fixed("internal/storage/mariadb/store_test.go"), when: func(c spec.ProjectConfig) bool { return c.HasMariaDB() }},

	// Web SPA capability
	{src: "assets/web/ui/embed.go.tmpl", dst: fixed("internal/ui/embed.go"), when: func(c spec.ProjectConfig) bool { return c.Web }},
	// Vite copies the placeholder back after clearing dist. Go can embed a fresh checkout too.
	{src: "assets/web/gitkeep", dst: fixed("internal/ui/dist/.gitkeep"), when: func(c spec.ProjectConfig) bool { return c.Web }, raw: true},
	{src: "assets/web/gitkeep", dst: fixed("web/public/.gitkeep"), when: func(c spec.ProjectConfig) bool { return c.Web }, raw: true},
	{src: "assets/web/spa/package.json.tmpl", dst: fixed("web/package.json"), when: func(c spec.ProjectConfig) bool { return c.Web }},
	{src: "assets/web/spa/tsconfig.json.tmpl", dst: fixed("web/tsconfig.json"), when: func(c spec.ProjectConfig) bool { return c.Web }},
	{src: "assets/web/spa/vite.config.ts.tmpl", dst: fixed("web/vite.config.ts"), when: func(c spec.ProjectConfig) bool { return c.Web }},
	{src: "assets/web/spa/vitest.config.ts.tmpl", dst: fixed("web/vitest.config.ts"), when: func(c spec.ProjectConfig) bool { return c.Web }},
	{src: "assets/web/spa/index.html.tmpl", dst: fixed("web/index.html"), when: func(c spec.ProjectConfig) bool { return c.Web }},
	{src: "assets/web/spa/gitignore.tmpl", dst: fixed("web/.gitignore"), when: func(c spec.ProjectConfig) bool { return c.Web }},
	{src: "assets/web/spa/src/main.tsx.tmpl", dst: fixed("web/src/main.tsx"), when: func(c spec.ProjectConfig) bool { return c.Web }},
	{src: "assets/web/spa/src/App.tsx.tmpl", dst: fixed("web/src/App.tsx"), when: func(c spec.ProjectConfig) bool { return c.Web }},
	{src: "assets/web/spa/src/App.test.tsx.tmpl", dst: fixed("web/src/App.test.tsx"), when: func(c spec.ProjectConfig) bool { return c.Web }},

	// Daemon capability
	{src: "assets/daemon/daemon.go.tmpl", dst: fixed("internal/daemon/daemon.go"), when: func(c spec.ProjectConfig) bool { return c.Daemon }},
	{src: "assets/daemon/daemon_test.go.tmpl", dst: fixed("internal/daemon/daemon_test.go"), when: func(c spec.ProjectConfig) bool { return c.Daemon }},
	{
		src:  "assets/daemon/systemd.service.tmpl",
		dst:  func(c spec.ProjectConfig) string { return "packaging/systemd/" + c.Name + ".service" },
		when: func(c spec.ProjectConfig) bool { return c.Daemon },
	},

	// Omarchy plugin capability (not linked into the binary; make install-omarchy copies plugin/ from the source tree)
	{src: "assets/omarchy/embed.go.tmpl", dst: fixed("internal/omarchy/embed.go"), when: func(c spec.ProjectConfig) bool { return c.Omarchy }},
	{src: "assets/omarchy/embed_test.go.tmpl", dst: fixed("internal/omarchy/embed_test.go"), when: func(c spec.ProjectConfig) bool { return c.Omarchy }},
	{src: "assets/omarchy/manifest.json.tmpl", dst: fixed("internal/omarchy/plugin/manifest.json"), when: func(c spec.ProjectConfig) bool { return c.Omarchy }},
	{src: "assets/omarchy/Service.qml.tmpl", dst: fixed("internal/omarchy/plugin/Service.qml"), when: func(c spec.ProjectConfig) bool { return c.Omarchy }},
	{src: "assets/omarchy/BarWidget.qml.tmpl", dst: fixed("internal/omarchy/plugin/BarWidget.qml"), when: func(c spec.ProjectConfig) bool { return c.Omarchy }},
}

// TypeScript template paths match their destinations, including dotfiles.
func typeScriptEntries() ([]entry, error) {
	const base = "assets/typescript"
	var entries []entry
	err := fs.WalkDir(assetsFS, base, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel := strings.TrimPrefix(name, base+"/")
		dst, isTemplate := strings.CutSuffix(rel, ".tmpl")
		entries = append(entries, entry{src: name, dst: fixed(dst), when: always, raw: !isTemplate})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk TypeScript starter: %w", err)
	}
	return entries, nil
}

// RenderProject renders the complete, deterministically ordered set of files for cfg.
func RenderProject(cfg spec.ProjectConfig) ([]File, error) {
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	data := buildTemplateData(cfg)

	var err error
	entries := goEntries
	if cfg.Stack == spec.StackTypeScript {
		entries, err = typeScriptEntries()
		if err != nil {
			return nil, err
		}
	}
	projectEntries := slices.Concat(sharedEntries, checkEntries, entries)
	files := make([]File, 0, len(projectEntries))
	for _, e := range projectEntries {
		if !e.when(cfg) {
			continue
		}
		rendered, renderErr := renderEntry(e, cfg, data)
		if renderErr != nil {
			return nil, renderErr
		}
		files = append(files, rendered)
	}

	if cfg.Stack == spec.StackGo {
		if err := validateGoImports(cfg, files); err != nil {
			return nil, err
		}
	}
	sortFiles(files)
	return files, nil
}

// Only the generator knows the complete set of packages it is about to write.
// A path under the module that does not belong to that set would make an
// external import appear local in the starter's exact review.
func validateGoImports(cfg spec.ProjectConfig, files []File) error {
	local := make(map[string]bool)
	var sources []File
	for _, f := range files {
		if strings.HasSuffix(f.Path, ".go") && !strings.HasSuffix(f.Path, "_test.go") {
			local[path.Join(cfg.Module, path.Dir(f.Path))] = true
			sources = append(sources, f)
		}
	}

	for _, f := range sources {
		src, err := parser.ParseFile(token.NewFileSet(), f.Path, f.Content, parser.ImportsOnly)
		if err != nil {
			return fmt.Errorf("parse imports in %s: %w", f.Path, err)
		}
		for _, imp := range src.Imports {
			name, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return fmt.Errorf("decode import in %s: %w", f.Path, err)
			}
			if local[name] {
				continue
			}
			if err := cfg.ValidateExternalImport(name); err != nil {
				return err
			}
		}
	}
	return nil
}

func renderEntry(e entry, cfg spec.ProjectConfig, data templateData) (File, error) {
	rawBytes, err := fs.ReadFile(assetsFS, e.src)
	if err != nil {
		return File{}, fmt.Errorf("read template %s: %w", e.src, err)
	}

	dstPath := e.dst(cfg)
	if e.raw {
		return File{Path: dstPath, Content: rawBytes, Executable: e.executable}, nil
	}

	tmpl, err := template.New(e.src).Delims("[[", "]]").Funcs(templateFuncs).Option("missingkey=error").Parse(string(rawBytes))
	if err != nil {
		return File{}, fmt.Errorf("parse template %s: %w", e.src, err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return File{}, fmt.Errorf("execute template %s: %w", e.src, err)
	}

	out := buf.Bytes()
	if strings.HasSuffix(dstPath, ".go") {
		formatted, fmtErr := format.Source(out)
		if fmtErr != nil {
			return File{}, fmt.Errorf("gofmt rendered %s: %w", dstPath, fmtErr)
		}
		out = formatted
	}

	return File{Path: dstPath, Content: out, Executable: e.executable}, nil
}

func buildTemplateData(cfg spec.ProjectConfig) templateData {
	envPrefix := cfg.EnvPrefix()
	dsnFlag := "dsn"
	dsnEnvVar := envPrefix + "_DSN"
	dsnDefault := ""
	dsnHelp := ""
	switch cfg.Storage {
	case spec.StorageSQLite:
		dsnFlag = "db"
		dsnEnvVar = envPrefix + "_DB"
		dsnDefault = cfg.Name + ".db"
		dsnHelp = "SQLite database path or :memory:"
	case spec.StoragePostgres:
		dsnHelp = fmt.Sprintf("PostgreSQL connection string (or $%s)", dsnEnvVar)
	case spec.StorageMySQL:
		dsnHelp = fmt.Sprintf("MySQL DSN (or $%s)", dsnEnvVar)
	case spec.StorageMariaDB:
		dsnHelp = fmt.Sprintf("MariaDB DSN (or $%s)", dsnEnvVar)
	case spec.StorageNone:
	}

	return templateData{
		ProjectConfig:        cfg,
		PackageName:          cfg.PackageName(),
		Title:                cfg.Title(),
		EnvPrefix:            envPrefix,
		OmarchyPluginID:      cfg.OmarchyPluginID(),
		DocsIsPTBR:           cfg.DocsIsPTBR(),
		SpecsIsPTBR:          cfg.SpecsIsPTBR(),
		HasStorage:           cfg.HasStorage(),
		HasSQLite:            cfg.HasSQLite(),
		HasPostgres:          cfg.HasPostgres(),
		HasMySQL:             cfg.HasMySQL(),
		HasMariaDB:           cfg.HasMariaDB(),
		StoragePackage:       string(cfg.Storage),
		StorageDriverModule:  cfg.StorageDriverModule(),
		StorageDriverVersion: cfg.StorageDriverVersion(),
		StorageDisplayName:   cfg.StorageDisplayName(),
		StorageDSNFlag:       dsnFlag,
		StorageDSNEnvVar:     dsnEnvVar,
		StorageDSNDefault:    dsnDefault,
		StorageDSNHelp:       dsnHelp,
		HasHTTP:              cfg.HasHTTP(),
		CobraVersion:         spec.DefaultCobraVersion,
		NodeVersion:          spec.DefaultNodeVersion,
		NPMVersion:           spec.DefaultNPMVersion,
		GolangCILintVersion:  spec.DefaultGolangCILintVersion,
		GovulncheckVersion:   spec.DefaultGovulncheckVersion,
		Date:                 time.Now().UTC().Format("2006-01-02"),
	}
}

func sortFiles(files []File) {
	slices.SortFunc(files, func(a, b File) int {
		return strings.Compare(a.Path, b.Path)
	})
}
