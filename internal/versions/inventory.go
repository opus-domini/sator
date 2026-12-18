package versions

const (
	goMod           = "go.mod"
	makefile        = "Makefile"
	miseFile        = "mise.toml"
	specConfig      = "internal/spec/config.go"
	workflowsDir    = ".github/workflows"
	ciFlow          = workflowsDir + "/ci.yml"
	portalFlow      = workflowsDir + "/portal.yml"
	releaseFlow     = workflowsDir + "/release.yml"
	setupFaber      = ".github/scripts/setup-faber.sh"
	faberManifest   = ".faber.json"
	portalLoader    = "docs/assets/faber/portal.js"
	contractRefs    = "internal/contract/docs_references_test.go"
	templateAssets  = "internal/templates/assets"
	goCITemplate    = templateAssets + "/base/ci.yml.tmpl"
	tsCITemplate    = templateAssets + "/typescript/.github/workflows/ci.yml.tmpl"
	tsManifest      = templateAssets + "/typescript/package.json.tmpl"
	tsLockfile      = templateAssets + "/typescript/package-lock.json.tmpl"
	webSPAManifest  = templateAssets + "/web/spa/package.json.tmpl"
	healthTestTmpl  = templateAssets + "/base/internal/health/health_test.go.tmpl"
	omarchyManifest = templateAssets + "/omarchy/manifest.json.tmpl"
)

func npmTemplatePin(name, manifest string, copies ...Place) Entry {
	places := append([]Place{{File: manifest, Before: `"` + name + `": "`}}, copies...)
	return Entry{Name: name, Kind: NPM, Package: name, Places: places}
}

// Inventory lists every third-party version pinned by Sator's toolchain, CI,
// release pipeline, and embedded starter templates.
func Inventory() []Entry {
	return []Entry{
		{
			Name: "Go", Kind: GoToolchain,
			Places: []Place{
				{File: goMod, Before: "\ngo "},
				{File: miseFile, Before: `go = "`},
				{File: specConfig, Before: `DefaultGoVersion           = "`},
			},
		},
		{Name: "Go modules", Kind: GoModule, Modules: goMod},
		{
			Name: "Cobra", Kind: GoModule, Package: "github.com/spf13/cobra",
			Places: []Place{
				{File: goMod, Before: "github.com/spf13/cobra "},
				{File: specConfig, Before: `DefaultCobraVersion        = "`},
			},
		},
		{
			Name: "Node", Kind: Node,
			Places: []Place{
				{File: makefile, Before: "NODE_VERSION          ?= "},
				{File: miseFile, Before: `node = "`},
				{File: ciFlow, Before: "NODE_VERSION: "},
				{File: portalFlow, Before: "NODE_VERSION: "},
				{File: specConfig, Before: `DefaultNodeVersion         = "`},
			},
		},
		{
			Name: "npm", Kind: NPM, Package: "npm",
			Places: []Place{{File: specConfig, Before: `DefaultNPMVersion          = "`}},
		},
		{
			Name: "golangci-lint", Kind: GitHubRelease, Package: "golangci/golangci-lint",
			Places: []Place{
				{File: makefile, Before: "GOLANGCI_LINT_VERSION ?= "},
				{File: miseFile, Before: `golangci-lint = "`},
				{File: specConfig, Before: `DefaultGolangCILintVersion = "`},
			},
		},
		{
			Name: "govulncheck", Kind: GoModule, Package: "golang.org/x/vuln",
			Places: []Place{
				{File: makefile, Before: "GOVULNCHECK_VERSION   ?= "},
				{File: miseFile, Before: `"go:golang.org/x/vuln/cmd/govulncheck" = "`},
				{File: specConfig, Before: `DefaultGovulncheckVersion  = "`},
			},
		},
		{
			Name: "agent-browser", Kind: NPM, Package: "agent-browser",
			Places: []Place{
				{File: makefile, Before: "AGENT_BROWSER_VERSION ?= "},
				{File: miseFile, Before: `"npm:agent-browser" = "`},
			},
		},
		{
			Name: "Faber", Kind: GitHubRelease, Package: "opus-domini/faber",
			Places: []Place{
				{File: setupFaber, Before: "version="},
				{File: faberManifest, Before: `"faber_version": "`},
			},
		},
		{
			Name: "Docsify", Kind: NPM, Package: "docsify",
			Places: []Place{
				{File: portalLoader, Before: "cdn.jsdelivr.net/npm/docsify@"},
				{File: contractRefs, Before: `var docsifyPins = []string{"/docsify@`},
			},
		},
		{
			Name: "GoReleaser", Kind: GitHubRelease, Package: "goreleaser/goreleaser",
			Places: []Place{{File: releaseFlow, Before: "distribution: goreleaser\n          version: "}},
		},
		{
			Name:      "GitHub Actions",
			Kind:      GitHubRelease,
			Workflows: []string{workflowsDir, goCITemplate, tsCITemplate},
		},
		// Go starter SQL drivers pinned in internal/spec/config.go.
		{
			Name: "modernc.org/sqlite", Kind: GoModule, Package: "modernc.org/sqlite",
			Places: []Place{{File: specConfig, Before: `DefaultSQLiteVersion       = "`}},
		},
		{
			Name: "pgx", Kind: GoModule, Package: "github.com/jackc/pgx/v5",
			Places: []Place{{File: specConfig, Before: `DefaultPGXVersion          = "`}},
		},
		{
			Name: "go-sql-driver/mysql", Kind: GoModule, Package: "github.com/go-sql-driver/mysql",
			Places: []Place{{File: specConfig, Before: `DefaultMySQLVersion        = "`}},
		},
		// Standalone TypeScript starter npm devDependencies (manifest + lockfile root & packages).
		npmTemplatePin("@types/node", tsManifest, Place{File: tsLockfile, Lockfile: true}),
		npmTemplatePin("oxlint", tsManifest, Place{File: tsLockfile, Lockfile: true}),
		npmTemplatePin("typescript", tsManifest, Place{File: tsLockfile, Lockfile: true}),
		// Embedded Go web SPA npm dependencies.
		npmTemplatePin("react", webSPAManifest),
		npmTemplatePin("react-dom", webSPAManifest),
		npmTemplatePin("@types/react", webSPAManifest),
		npmTemplatePin("@types/react-dom", webSPAManifest),
		npmTemplatePin("@vitejs/plugin-react", webSPAManifest),
		npmTemplatePin("jsdom", webSPAManifest),
		{
			Name: "TypeScript (web SPA)", Kind: NPM, Package: "typescript",
			Places: []Place{{File: webSPAManifest, Before: `"typescript": "`}},
		},
		npmTemplatePin("vite", webSPAManifest),
		npmTemplatePin("vitest", webSPAManifest),
	}
}

// Repository defines the files scanned by Sator's offline unlisted-version check.
func Repository() Scope {
	return Scope{
		Files: []string{
			goMod,
			makefile,
			miseFile,
			"install.sh",
			".goreleaser.yaml",
			".github",
			"scripts",
			specConfig,
			templateAssets,
		},
		SkipFiles: []string{
			// Transitive platform bindings and node-engine ranges live in the
			// generated lockfile; its root devDependencies are cross-checked by
			// Inventory() against package.json.tmpl.
			tsLockfile,
		},
		Exceptions: []Exception{
			{File: ".github/.release-please-manifest.json", Reason: "version of Sator written by release-please"},
			{File: ".github/release-please-config.json", Version: "0.0.1", Reason: "initial pre-1.0 version of Sator"},
			{File: releaseFlow, Version: "0.0.0", Reason: "forbidden zero version rejected by release-gate"},
			{File: "scripts/test-install.sh", Version: "0.0.1", Reason: "synthetic release archive version used in installer tamper tests"},
			{File: healthTestTmpl, Version: "1.0.0", Reason: "synthetic application version asserted in generated health unit tests"},
			{File: omarchyManifest, Version: "0.1.0", Reason: "initial version of a newly generated Omarchy plugin"},
			{File: tsManifest, Version: "0.1.0", Reason: "initial version of a newly generated TypeScript service"},
			{File: tsManifest, Version: "26.0.0", Reason: "minimum Node.js major floor declared in engines.node"},
			{File: webSPAManifest, Version: "0.1.0", Reason: "initial version of a newly generated web SPA"},
		},
	}
}
