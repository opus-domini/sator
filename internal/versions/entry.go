// Package versions names every third-party version this repository writes and
// verifies offline that every written version is listed, copies agree, and
// living docs do not hardcode pinned versions. It is tooling of this
// repository: no product package imports it and no release carries it.
package versions

import "fmt"

// Kind identifies the ecosystem that publishes an entry's versions.
type Kind int

const (
	// NPM is a package of the npm registry.
	NPM Kind = iota + 1
	// GitHubRelease is a repository that publishes releases on GitHub.
	GitHubRelease
	// GoToolchain is the Go distribution.
	GoToolchain
	// GoModule is a module served by the Go proxy.
	GoModule
	// Node is the Node.js runtime.
	Node
)

// Entry describes one third-party dependency pinned by this repository.
type Entry struct {
	// Name is how a person calls the dependency.
	Name string
	// Kind and Package identify the dependency in its ecosystem.
	Kind    Kind
	Package string
	// Places are where the version is written. The first is the canonical
	// source; every subsequent place is a copy that must agree with it.
	Places []Place
	// Modules names a go.mod whose requirements are expanded into one entry each.
	Modules string
	// Workflows names workflow files or directories whose uses: pins are
	// expanded into one entry per action repository.
	Workflows []string
	// Floats gives the reason an entry carries no fixed version.
	Floats string
}

// Place locates a version inside File either right after a unique literal
// Before anchor, or (when Lockfile is true) inside an npm package-lock.json
// root devDependencies and node_modules/<package> entries.
type Place struct {
	File     string
	Before   string
	Lockfile bool
}

// Exception marks a 3-part number in a scanned file that is not a third-party
// dependency pin. An empty Version covers every number in File.
type Exception struct {
	File    string
	Version string
	Reason  string
}

// Scope selects the files scanned by the offline unlisted-version check.
type Scope struct {
	// Files are repository-relative files or directories to scan.
	Files []string
	// SkipFiles are repository-relative file paths excluded from scanning.
	SkipFiles []string
	// Exceptions are literal non-dependency versions allowed in scanned files.
	Exceptions []Exception
}

// Written records one version occurrence read from the repository.
type Written struct {
	File    string
	Line    int
	Version string
	// Commit holds the 40-char commit SHA for a pinned GitHub Action.
	Commit string
}

// Listed pairs an inventory Entry with every version occurrence read for it.
type Listed struct {
	Entry   Entry
	Written []Written
}

// Problem describes one violation found by an offline check.
type Problem struct {
	File string
	Line int
	Text string
	Why  string
}

func (p Problem) String() string {
	where := p.File
	if p.Line > 0 {
		where = fmt.Sprintf("%s:%d", p.File, p.Line)
	}
	if p.Text == "" {
		return fmt.Sprintf("%s: %s", where, p.Why)
	}
	return fmt.Sprintf("%s: %s: %s", where, p.Text, p.Why)
}
