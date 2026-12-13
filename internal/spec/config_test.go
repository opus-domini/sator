package spec_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/sator/internal/spec"
	"github.com/opus-domini/sator/pkg/sator"
)

func TestTypeScriptTitle(t *testing.T) {
	cfg := spec.ProjectConfig{Stack: spec.StackTypeScript, Name: "demo-typescript-service"}
	cfg.Normalize()
	if cfg.Title() != "Demo TypeScript Service" || cfg.Module != "" || cfg.GoVersion != "" {
		t.Fatalf("incorrect TypeScript project defaults: %+v (%s)", cfg, cfg.Title())
	}
}

func TestProjectConfigDefaultAndHelpers(t *testing.T) {
	cfg := spec.Default("flag-service")
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid default config, got %v", err)
	}
	if cfg.Module != "example.com/flag-service" {
		t.Errorf("unexpected module: %q", cfg.Module)
	}
	if cfg.Author != spec.DefaultAuthor {
		t.Errorf("unexpected author: %q", cfg.Author)
	}
	if cfg.DocsLang != spec.DefaultLang || cfg.SpecsLang != spec.DefaultLang {
		t.Errorf("unexpected default langs: docs=%q specs=%q", cfg.DocsLang, cfg.SpecsLang)
	}
	if cfg.DocsIsPTBR() || cfg.SpecsIsPTBR() {
		t.Error("expected default en config not to report PT-BR")
	}
	if cfg.PackageName() != "flagservice" {
		t.Errorf("unexpected package name: %q", cfg.PackageName())
	}
	if cfg.Title() != "Flag Service" {
		t.Errorf("unexpected title: %q", cfg.Title())
	}
	if cfg.EnvPrefix() != "FLAG_SERVICE" {
		t.Errorf("unexpected env prefix: %q", cfg.EnvPrefix())
	}
	if cfg.OmarchyPluginID() != "local.flag-service" {
		t.Errorf("unexpected omarchy plugin id: %q", cfg.OmarchyPluginID())
	}
}

func TestProjectConfigNormalizeWebEnablesAPI(t *testing.T) {
	cfg := spec.ProjectConfig{
		Name:    "portal",
		Module:  "github.com/acme/portal",
		Web:     true,
		Storage: "SQLITE",
		CLI:     true,
		Daemon:  true,
		Omarchy: true,
	}
	cfg.Normalize()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid config, got %v", err)
	}
	if !cfg.API || !cfg.HasHTTP() {
		t.Fatal("expected Web=true to automatically enable API")
	}
	if !cfg.HasSQLite() {
		t.Fatal("expected normalized StorageSQLite")
	}
	if cfg.OmarchyPluginID() != "acme.portal" {
		t.Errorf("unexpected plugin id: %q", cfg.OmarchyPluginID())
	}
	wantCaps := []string{"cli", "api", "storage:sqlite", "web", "daemon", "omarchy"}
	if !slices.Equal(cfg.Capabilities(), wantCaps) {
		t.Errorf("capabilities = %v, want %v", cfg.Capabilities(), wantCaps)
	}
}

func TestProjectConfigValidationErrors(t *testing.T) {
	cases := []struct {
		name string
		cfg  spec.ProjectConfig
	}{
		{name: "empty name", cfg: spec.ProjectConfig{Module: "github.com/acme/a", GoVersion: "1.27.4", Storage: spec.StorageNone}},
		{name: "traversal name", cfg: spec.ProjectConfig{Name: "../evil", Module: "github.com/acme/evil", GoVersion: "1.27.4", Storage: spec.StorageNone}},
		{name: "slash name", cfg: spec.ProjectConfig{Name: "a/b", Module: "github.com/acme/ab", GoVersion: "1.27.4", Storage: spec.StorageNone}},
		{name: "uppercase name", cfg: spec.ProjectConfig{Name: "MyApp", Module: "github.com/acme/myapp", GoVersion: "1.27.4", Storage: spec.StorageNone}},
		{name: "double dash name", cfg: spec.ProjectConfig{Name: "my--app", Module: "github.com/acme/myapp", GoVersion: "1.27.4", Storage: spec.StorageNone}},
		{name: "single char name", cfg: spec.ProjectConfig{Name: "a", Module: "github.com/acme/a", GoVersion: "1.27.4", Storage: spec.StorageNone}},
		{name: "go keyword name", cfg: spec.ProjectConfig{Name: "switch", Module: "github.com/acme/switch", GoVersion: "1.27.4", Storage: spec.StorageNone}},
		{name: "reserved Go import path", cfg: spec.Default("aux")},
		{name: "reserved normalized path", cfg: spec.Default("au-x")},
		{name: "reserved module path", cfg: spec.ProjectConfig{Name: "valid", Module: "example.com/CON/app", GoVersion: "1.27.4", Storage: spec.StorageNone}},
		{name: "main package", cfg: spec.Default("main")},
		{name: "normalized main package", cfg: spec.Default("ma-in")},
		{name: "reserved internal dir", cfg: spec.ProjectConfig{Name: "internal", Module: "github.com/acme/internal", GoVersion: "1.27.4", Storage: spec.StorageNone}},
		{name: "reserved vendor dir", cfg: spec.ProjectConfig{Name: "vendor", Module: "github.com/acme/vendor", GoVersion: "1.27.4", Storage: spec.StorageNone}},
		{name: "reserved testdata dir", cfg: spec.ProjectConfig{Name: "testdata", Module: "github.com/acme/testdata", GoVersion: "1.27.4", Storage: spec.StorageNone}},
		{name: "empty module", cfg: spec.ProjectConfig{Name: "demo", GoVersion: "1.27.4", Storage: spec.StorageNone}},
		{name: "bad module traversal", cfg: spec.ProjectConfig{Name: "demo", Module: "github.com/../demo", GoVersion: "1.27.4", Storage: spec.StorageNone}},
		{name: "bad module dot segment", cfg: spec.ProjectConfig{Name: "demo", Module: "github.com/./demo", GoVersion: "1.27.4", Storage: spec.StorageNone}},
		{name: "bad module leading dot", cfg: spec.ProjectConfig{Name: "demo", Module: "github.com/.acme/demo", GoVersion: "1.27.4", Storage: spec.StorageNone}},
		{name: "bad module spaces", cfg: spec.ProjectConfig{Name: "demo", Module: "github.com/acme/my app", GoVersion: "1.27.4", Storage: spec.StorageNone}},
		{name: "control char author", cfg: spec.ProjectConfig{Name: "demo", Module: "github.com/acme/demo", Author: "a\nb", GoVersion: "1.27.4", Storage: spec.StorageNone}},
		{name: "control char description", cfg: spec.ProjectConfig{Name: "demo", Module: "github.com/acme/demo", Description: "line1\nline2", GoVersion: "1.27.4", Storage: spec.StorageNone}},
		{name: "bad go version", cfg: spec.ProjectConfig{Name: "demo", Module: "github.com/acme/demo", GoVersion: "go1.27", DocsLang: "en", SpecsLang: "en", Storage: spec.StorageNone}},
		{name: "unsupported storage", cfg: spec.ProjectConfig{Name: "demo", Module: "github.com/acme/demo", GoVersion: "1.27.4", DocsLang: "en", SpecsLang: "en", Storage: "mongodb"}},
		{name: "empty docs lang", cfg: spec.ProjectConfig{Name: "demo", Module: "github.com/acme/demo", GoVersion: "1.27.4", DocsLang: "", SpecsLang: "en", Storage: spec.StorageNone}},
		{name: "invalid docs lang", cfg: spec.ProjectConfig{Name: "demo", Module: "github.com/acme/demo", GoVersion: "1.27.4", DocsLang: "en_US", SpecsLang: "en", Storage: spec.StorageNone}},
		{name: "empty specs lang", cfg: spec.ProjectConfig{Name: "demo", Module: "github.com/acme/demo", GoVersion: "1.27.4", DocsLang: "en", SpecsLang: "", Storage: spec.StorageNone}},
		{name: "invalid specs lang", cfg: spec.ProjectConfig{Name: "demo", Module: "github.com/acme/demo", GoVersion: "1.27.4", DocsLang: "en", SpecsLang: "english", Storage: spec.StorageNone}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cfg.Validate()
			if err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
			if !errors.Is(err, sator.ErrUsage) {
				t.Fatalf("expected error wrapping ErrUsage, got %v", err)
			}
		})
	}
}

func TestProjectConfigStorageEngines(t *testing.T) {
	cases := []struct {
		kind        spec.StorageKind
		wantDriver  string
		wantVersion string
		wantDisplay string
		wantCap     string
	}{
		{spec.StorageSQLite, "modernc.org/sqlite", spec.DefaultSQLiteVersion, "SQLite", "storage:sqlite"},
		{spec.StoragePostgres, "github.com/jackc/pgx/v5", spec.DefaultPGXVersion, "PostgreSQL", "storage:postgres"},
		{spec.StorageMySQL, "github.com/go-sql-driver/mysql", spec.DefaultMySQLVersion, "MySQL", "storage:mysql"},
		{spec.StorageMariaDB, "github.com/go-sql-driver/mysql", spec.DefaultMySQLVersion, "MariaDB", "storage:mariadb"},
	}
	for _, tc := range cases {
		t.Run(string(tc.kind), func(t *testing.T) {
			cfg := spec.Default("db-app")
			cfg.Storage = tc.kind
			cfg.Normalize()
			if err := cfg.Validate(); err != nil {
				t.Fatalf("Validate(%s): %v", tc.kind, err)
			}
			if !cfg.HasStorage() {
				t.Fatal("expected HasStorage()=true")
			}
			if cfg.StorageDriverModule() != tc.wantDriver {
				t.Errorf("driver = %q, want %q", cfg.StorageDriverModule(), tc.wantDriver)
			}
			if cfg.StorageDriverVersion() != tc.wantVersion {
				t.Errorf("version = %q, want %q", cfg.StorageDriverVersion(), tc.wantVersion)
			}
			if cfg.StorageDisplayName() != tc.wantDisplay {
				t.Errorf("display = %q, want %q", cfg.StorageDisplayName(), tc.wantDisplay)
			}
			if !slices.Equal(cfg.Capabilities(), []string{tc.wantCap}) {
				t.Errorf("capabilities = %v, want [%s]", cfg.Capabilities(), tc.wantCap)
			}
		})
	}
}

func TestExportedValidators(t *testing.T) {
	if err := spec.ValidateName("flag-service"); err != nil {
		t.Fatalf("ValidateName valid: %v", err)
	}
	if err := spec.ValidateName("../bad"); !errors.Is(err, sator.ErrUsage) {
		t.Fatalf("ValidateName invalid: got %v, want ErrUsage", err)
	}
	if err := spec.ValidateModule("github.com/acme/service"); err != nil {
		t.Fatalf("ValidateModule valid: %v", err)
	}
	if err := spec.ValidateModule("../bad"); !errors.Is(err, sator.ErrUsage) {
		t.Fatalf("ValidateModule invalid: got %v, want ErrUsage", err)
	}
	if err := spec.ValidateSingleLine("author", "Platform Team"); err != nil {
		t.Fatalf("ValidateSingleLine valid: %v", err)
	}
	if err := spec.ValidateSingleLine("author", "bad\nline"); !errors.Is(err, sator.ErrUsage) {
		t.Fatalf("ValidateSingleLine invalid: got %v, want ErrUsage", err)
	}
	kind, err := spec.ParseStorage("  POSTGRES ")
	if err != nil || kind != spec.StoragePostgres {
		t.Fatalf("ParseStorage valid: kind=%q err=%v", kind, err)
	}
	if _, err := spec.ParseStorage("mongodb"); !errors.Is(err, sator.ErrUsage) {
		t.Fatalf("ParseStorage invalid: got %v, want ErrUsage", err)
	}
}

func TestLanguageNormalizationValidationAndPTBRHelpers(t *testing.T) {
	normCases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"   ", ""},
		{"EN", "en"},
		{" pt-br ", "pt-BR"},
		{"PT-BR", "pt-BR"},
		{"en-us", "en-US"},
		{"es-419", "es-419"},
		{"zh-hans-cn", "zh-Hans-CN"},
		{"pt", "pt"},
	}
	for _, tc := range normCases {
		if got := spec.NormalizeLang(tc.in); got != tc.want {
			t.Errorf("NormalizeLang(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	for _, valid := range []string{"en", "pt-BR", "pt", "es", "es-419", "zh-Hans-CN", "fra"} {
		if err := spec.ValidateLang(valid); err != nil {
			t.Errorf("ValidateLang(%q) unexpected error: %v", valid, err)
		}
	}
	for _, invalid := range []string{"", " ", "e", "english", "en_US", "pt--BR", "pt-", "-br", "123", "en/us", "en-1"} {
		if err := spec.ValidateLang(invalid); !errors.Is(err, sator.ErrUsage) {
			t.Errorf("ValidateLang(%q) = %v, want ErrUsage", invalid, err)
		}
	}

	ptCases := []struct {
		docs      string
		specs     string
		wantDocs  bool
		wantSpecs bool
	}{
		{"en", "en", false, false},
		{"pt-br", "PT", true, true},
		{"PT-BR", "en", true, false},
		{"en", "pt-BR", false, true},
		{"pt-PT", "es", false, false},
	}
	for _, tc := range ptCases {
		cfg := spec.Default("locale-app")
		cfg.DocsLang = tc.docs
		cfg.SpecsLang = tc.specs
		cfg.Normalize()
		if err := cfg.Validate(); err != nil {
			t.Fatalf("Validate(%s/%s): %v", tc.docs, tc.specs, err)
		}
		if cfg.DocsIsPTBR() != tc.wantDocs || cfg.SpecsIsPTBR() != tc.wantSpecs {
			t.Errorf("langs (%q, %q): got PTBR=(%v, %v), want (%v, %v)",
				cfg.DocsLang, cfg.SpecsLang, cfg.DocsIsPTBR(), cfg.SpecsIsPTBR(), tc.wantDocs, tc.wantSpecs)
		}
	}
}

func FuzzValidate(f *testing.F) {
	f.Add("flag-service", "github.com/acme/flag-service", "Acme", "Flag service", "1.27.4", "sqlite", "en", "en")
	f.Add("../evil", "github.com/acme/evil", "Acme", "Desc", "1.27.4", "none", "pt-br", "pt-BR")
	f.Add("switch", "github.com/acme/switch", "Acme", "Desc", "1.27.4", "postgres", "es", "en")
	f.Add("demo", "github.com/../demo", "a\nb", "c\nd", "go1.27", "mongodb", "en_US", "invalid!")
	f.Add("my-svc", "", "", "", "", "mariadb", "", "  pt-br ")
	f.Fuzz(func(t *testing.T, name, mod, author, desc, goVer, storage, docsLang, specsLang string) {
		cfg := spec.ProjectConfig{
			Name:        name,
			Module:      mod,
			Author:      author,
			Description: desc,
			GoVersion:   goVer,
			DocsLang:    docsLang,
			SpecsLang:   specsLang,
			Storage:     spec.StorageKind(storage),
		}
		cfg.Normalize()
		err := cfg.Validate()
		if err != nil {
			if !errors.Is(err, sator.ErrUsage) {
				t.Fatalf("Validate error must wrap ErrUsage: %v", err)
			}
			return
		}
		if strings.Contains(cfg.Name, "..") || strings.ContainsAny(cfg.Name, `/\`) {
			t.Fatalf("accepted unsafe project name %q", cfg.Name)
		}
		if cfg.PackageName() == "" || strings.Contains(cfg.Module, "..") {
			t.Fatalf("accepted unsafe config: %+v", cfg)
		}
		if spec.NormalizeLang(cfg.DocsLang) != cfg.DocsLang || spec.NormalizeLang(cfg.SpecsLang) != cfg.SpecsLang {
			t.Fatalf("accepted non-normalized langs: docs=%q specs=%q", cfg.DocsLang, cfg.SpecsLang)
		}
		_ = cfg.Capabilities()
	})
}

func TestStarterToolchain(t *testing.T) {
	for _, tc := range []struct {
		pin     string
		storage spec.StorageKind
		want    string
	}{
		{"1.24.9", spec.StorageNone, ""},
		{"1.25", spec.StorageNone, "1.25.0"},
		{"1.25.2", spec.StorageSQLite, ""},
		{"1.26", spec.StorageSQLite, "1.26.0"},
		{"1.27.4", spec.StorageSQLite, "1.27.4"},
	} {
		cfg := spec.Default("service")
		cfg.GoVersion, cfg.Storage = tc.pin, tc.storage
		cfg.Normalize()
		err := cfg.Validate()
		if tc.want == "" {
			if !errors.Is(err, sator.ErrUsage) {
				t.Errorf("%+v: expected usage error, got %v", tc, err)
			}
		} else if err != nil || cfg.GoVersion != tc.want {
			t.Errorf("%+v: normalized to %q, err=%v", tc, cfg.GoVersion, err)
		}
	}
}
