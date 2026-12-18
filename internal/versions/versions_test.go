package versions

import (
	"io/fs"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	sha1 = "3d3c42e5aac5ba805825da76410c181273ba90b1"
	sha2 = "d8cbb8045d7f43706b9177cceb36c1f91a6644d5"
)

func repository() fs.FS { return os.DirFS("../..") }

func tree(files map[string]string) fstest.MapFS {
	out := fstest.MapFS{}
	for name, text := range files {
		out[name] = &fstest.MapFile{Data: []byte(text)}
	}
	return out
}

func said(problems []Problem) []string {
	out := make([]string, 0, len(problems))
	for _, p := range problems {
		out = append(out, p.String())
	}
	return out
}

func mustRead(t *testing.T, fsys fs.FS, inventory []Entry) []Listed {
	t.Helper()
	listed, err := Read(fsys, inventory)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	return listed
}

func expect(t *testing.T, got []Problem, want ...string) {
	t.Helper()
	if !slices.Equal(said(got), want) {
		t.Errorf("problems:\n  got  %q\n  want %q", said(got), want)
	}
}

func sampleRepo() map[string]string {
	return map[string]string{
		"go.mod":                      "module example.org/app\n\ngo 1.27.5\n",
		"Makefile":                    "LINT_VERSION ?= v2.15.0\nDOCS_HOST ?= 127.0.0.1\n",
		"mise.toml":                   "[tools]\ngo = \"1.27.5\"\nlint = \"2.15.0\"\n",
		"flows/ci.yml":                "jobs:\n  ci:\n    runs-on: ubuntu-latest\n    steps:\n      - uses: actions/checkout@" + sha1 + " # v7.0.1\n",
		"templates/ci.tmpl":           "steps:\n  - uses: actions/checkout@" + sha1 + " # v7.0.1\n",
		"templates/package.json":      "{\"devDependencies\":{\"oxlint\":\"1.89.0\"}}\n",
		"templates/package-lock.json": "{\n  \"packages\": {\n    \"\": {\"devDependencies\": {\"oxlint\": \"1.89.0\"}},\n    \"node_modules/oxlint\": {\"version\": \"1.89.0\", \"bin\": {\"oxlint\": \"bin/oxlint\"}}\n  }\n}\n",
		"scripts/check.sh":            "#!/usr/bin/env bash\n",
	}
}

func sampleInventory() []Entry {
	return []Entry{
		{Name: "Go", Kind: GoToolchain, Places: []Place{
			{File: "go.mod", Before: "\ngo "},
			{File: "mise.toml", Before: `go = "`},
		}},
		{Name: "lint", Kind: GitHubRelease, Package: "example/lint", Places: []Place{
			{File: "Makefile", Before: "LINT_VERSION ?= "},
			{File: "mise.toml", Before: `lint = "`},
		}},
		{Name: "GitHub Actions", Kind: GitHubRelease, Workflows: []string{"flows", "templates/ci.tmpl"}},
		{Name: "oxlint", Kind: NPM, Package: "oxlint", Places: []Place{
			{File: "templates/package.json", Before: `"oxlint":"`},
			{File: "templates/package-lock.json", Lockfile: true},
		}},
	}
}

func sampleScope() Scope {
	return Scope{
		Files:     []string{"go.mod", "Makefile", "mise.toml", "flows", "templates", "scripts"},
		SkipFiles: []string{"templates/package-lock.json"},
	}
}

func TestEveryWrittenVersionIsListed(t *testing.T) {
	t.Run("in this repository", func(t *testing.T) {
		listed := mustRead(t, repository(), Inventory())
		problems, err := Unlisted(repository(), listed, Repository())
		if err != nil {
			t.Fatal(err)
		}
		expect(t, problems)
	})

	cases := []struct {
		name   string
		change func(files map[string]string, scope *Scope)
		want   []string
	}{
		{name: "sample repository passes"},
		{
			name: "unlisted tool version in workflow",
			change: func(files map[string]string, _ *Scope) {
				files["flows/ci.yml"] += "      - run: go install example.org/lint/cmd/lint@v2.15.0\n"
			},
			want: []string{"flows/ci.yml:6: example.org/lint/cmd/lint@v2.15.0: a version that the inventory does not list"},
		},
		{
			name: "unpinned latest tag in Makefile",
			change: func(files map[string]string, _ *Scope) {
				files["Makefile"] += "\tgo install golang.org/x/tools/cmd/goimports@latest\n"
			},
			want: []string{"Makefile:3: golang.org/x/tools/cmd/goimports@latest: a reference with no exact version, so what it fetches can change without an edit"},
		},
		{
			name: "short two-part version reference",
			change: func(files map[string]string, _ *Scope) {
				files["flows/ci.yml"] += "      - run: go install example.org/lint/v2/cmd/lint@v2.16\n"
			},
			want: []string{"flows/ci.yml:6: example.org/lint/v2/cmd/lint@v2.16: a reference with no exact version, so what it fetches can change without an edit"},
		},
		{
			name: "range and next tag in script",
			change: func(files map[string]string, _ *Scope) {
				files["scripts/check.sh"] = "npm install chart@^4.5.1 left@next\n"
			},
			want: []string{
				"scripts/check.sh:1: chart@^4.5.1: a version that the inventory does not list",
				"scripts/check.sh:1: chart@^4.5.1: a reference with no exact version, so what it fetches can change without an edit",
				"scripts/check.sh:1: left@next: a reference with no exact version, so what it fetches can change without an edit",
			},
		},
		{
			name: "unpinned package runner",
			change: func(files map[string]string, _ *Scope) {
				files["scripts/check.sh"] = "npx --yes prettier --check docs\n"
			},
			want: []string{"scripts/check.sh:1: npx --yes prettier: a reference with no exact version, so what it fetches can change without an edit"},
		},
		{
			name: "exception covers only its version",
			change: func(files map[string]string, scope *Scope) {
				files["flows/release.json"] = "{\"first\": \"0.0.1\", \"tool\": \"9.9.9\"}\n"
				scope.Exceptions = []Exception{{File: "flows/release.json", Version: "0.0.1", Reason: "initial"}}
			},
			want: []string{"flows/release.json:1: 9.9.9: a version that the inventory does not list"},
		},
		{
			name: "unused exception is flagged",
			change: func(_ map[string]string, scope *Scope) {
				scope.Exceptions = []Exception{{File: "Makefile", Version: "0.0.0", Reason: "stale"}}
			},
			want: []string{"Makefile: 0.0.0: an exception that no longer matches anything"},
		},
		{
			name: "missing scope path is flagged",
			change: func(_ map[string]string, scope *Scope) {
				scope.Files = append(scope.Files, "missing.sh")
			},
			want: []string{"missing.sh: the check for unlisted versions reads this path, and it is gone or empty"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files, scope := sampleRepo(), sampleScope()
			if c.change != nil {
				c.change(files, &scope)
			}
			fsys := tree(files)
			problems, err := Unlisted(fsys, mustRead(t, fsys, sampleInventory()), scope)
			if err != nil {
				t.Fatal(err)
			}
			expect(t, problems, c.want...)
		})
	}
}

func TestCopiesOfAVersionAgree(t *testing.T) {
	t.Run("in this repository", func(t *testing.T) {
		listed := mustRead(t, repository(), Inventory())
		expect(t, Disagreements(listed))
		for _, name := range []string{
			"Go", "Cobra", "Node", "golangci-lint", "govulncheck",
			"agent-browser", "Faber", "Docsify",
			"@types/node", "oxlint", "typescript",
			"actions/checkout", "actions/setup-go", "actions/setup-node", "actions/upload-artifact",
		} {
			i := slices.IndexFunc(listed, func(l Listed) bool { return l.Entry.Name == name })
			if i < 0 || len(listed[i].Written) < 2 {
				t.Errorf("%s: inventory must read at least two copies so disagreements are caught", name)
			}
		}
	})

	cases := []struct {
		name   string
		change func(files map[string]string)
		want   []string
	}{
		{name: "leading v difference is ignored"},
		{
			name:   "mise copy left behind",
			change: func(files map[string]string) { files["mise.toml"] = "[tools]\ngo = \"1.27.5\"\nlint = \"2.14.0\"\n" },
			want:   []string{"mise.toml:3: 2.14.0: lint is v2.15.0 in Makefile:1"},
		},
		{
			name: "template action SHA left behind",
			change: func(files map[string]string) {
				files["templates/ci.tmpl"] = "steps:\n  - uses: actions/checkout@" + sha2 + " # v7.0.0\n"
			},
			want: []string{"templates/ci.tmpl:2: v7.0.0 at d8cbb8045d7f: actions/checkout is v7.0.1 at 3d3c42e5aac5 in flows/ci.yml:5"},
		},
		{
			name: "lockfile root devDependencies left behind while node_modules updated",
			change: func(files map[string]string) {
				files["templates/package-lock.json"] = "{\n  \"packages\": {\n    \"\": {\"devDependencies\": {\"oxlint\": \"1.88.0\"}},\n    \"node_modules/oxlint\": {\"version\": \"1.89.0\", \"bin\": {\"oxlint\": \"bin/oxlint\"}}\n  }\n}\n"
			},
			want: []string{"templates/package-lock.json:3: 1.88.0: oxlint is 1.89.0 in templates/package.json:1"},
		},
		{
			name: "same version comment over two commits",
			change: func(files map[string]string) {
				files["templates/ci.tmpl"] = "steps:\n  - uses: actions/checkout@" + sha2 + " # v7.0.1\n"
			},
			want: []string{"templates/ci.tmpl:2: v7.0.1 at d8cbb8045d7f: actions/checkout is v7.0.1 at 3d3c42e5aac5 in flows/ci.yml:5"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := sampleRepo()
			if c.change != nil {
				c.change(files)
			}
			fsys := tree(files)
			expect(t, Disagreements(mustRead(t, fsys, sampleInventory())), c.want...)
		})
	}
}

func TestDocsNameNoPinnedVersion(t *testing.T) {
	rootDocRoots := []string{"README.md", "CONTRIBUTING.md", "AGENTS.md", "SECURITY.md", "docs"}
	t.Run("in this repository", func(t *testing.T) {
		listed := mustRead(t, repository(), Inventory())
		problems, err := Cited(repository(), listed, rootDocRoots, "docs/internals/adr")
		if err != nil {
			t.Fatal(err)
		}
		expect(t, problems)
	})

	const lintMsg = ": the version lint is pinned at, which a page of the documentation never names"
	const goMsg = ": the version Go is pinned at, which a page of the documentation never names"
	cases := []struct {
		name string
		file string
		line string
		more map[string]string
		also []Entry
		want []string
	}{
		{name: "version in prose", line: "Install lint 2.15.0 first.",
			want: []string{"docs/guide.md:2: 2.15.0" + lintMsg}},
		{name: "version in README.md", file: "README.md", line: "Requires Go 1.27.5.",
			want: []string{"README.md:2: 1.27.5." + goMsg}},
		{name: "version in CONTRIBUTING.md", file: "CONTRIBUTING.md", line: "Install lint 2.15.0 first.",
			want: []string{"CONTRIBUTING.md:2: 2.15.0" + lintMsg}},
		{name: "snake_case JSON key go_version", line: `  "go_version": "1.27.5",`,
			want: []string{`docs/guide.md:2: 1.27.5` + goMsg}},
		{name: "fused go version", line: "Build with GOTOOLCHAIN=go1.27.5 set.",
			want: []string{"docs/guide.md:2: GOTOOLCHAIN=go1.27.5" + goMsg}},
		{name: "action repository pin", line: "Workflows use `actions/checkout` v7.0.1.",
			want: []string{"docs/guide.md:2: v7.0.1.: the version actions/checkout is pinned at, which a page of the documentation never names"}},
		{name: "decision record may name historical versions", file: "docs/internals/adr/0001-pin.md", line: "On that day we pinned lint 2.15.0."},
		{name: "ADR catalog must not name pinned versions", file: "docs/internals/adr/README.md", line: "Uses lint 2.15.0.",
			want: []string{"docs/internals/adr/README.md:2: 2.15.0." + lintMsg}},
		{name: "unrelated project sharing version number", line: "Compared with OtherTool 2.15.0."},
		{name: "machine IP address ignored", line: "Listen on 10.2.15.0 locally."},
		{name: "non-markdown asset ignored", file: "docs/assets/site.css", line: "/* lint 2.15.0 */"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := sampleRepo()
			file := c.file
			if file == "" {
				file = "docs/guide.md"
			}
			files[file] = "# Guide\n" + c.line + "\n"
			maps.Copy(files, c.more)
			fsys := tree(files)
			inventory := append(sampleInventory(), c.also...)
			problems, err := Cited(fsys, mustRead(t, fsys, inventory), rootDocRoots, "docs/internals/adr")
			if err != nil {
				t.Fatal(err)
			}
			expect(t, problems, c.want...)
		})
	}
}

func FuzzNumbers(f *testing.F) {
	for _, seed := range []string{"", "v1.2.3", "127.0.0.1", "x@1.2.3-rc.1/y", "1.2.3.4", "..1.2.3..", "\"1.2.3\"", "v1.2.3v4.5.6"} {
		f.Add(seed)
	}
	exactVersion := regexp.MustCompile(`^v?\d+\.\d+\.\d+$`)
	f.Fuzz(func(t *testing.T, line string) {
		for _, n := range numbers(line) {
			if !exactVersion.MatchString(n.version) {
				t.Fatalf("numbers(%q): %q is not a three-part version", line, n.version)
			}
			if !strings.Contains(n.word, n.version) || !strings.Contains(line, n.word) {
				t.Fatalf("numbers(%q): word %q must hold %q and come from line", line, n.word, n.version)
			}
			if strings.ContainsAny(n.word, " \t\"'`<>(),;") {
				t.Fatalf("numbers(%q): word %q crossed a delimiter", line, n.word)
			}
		}
	})
}
