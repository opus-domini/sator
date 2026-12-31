package check

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"

	"golang.org/x/mod/module"
)

// Selectors are module-relative directories, never paths to normalize.
var (
	ErrExactConflict   = errors.New("--exact requires the Go import check")
	ErrInvalidPackages = errors.New("use up to 256 distinct module-relative package paths or . for the root")
	packagePath        = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*(/[A-Za-z0-9_-][A-Za-z0-9_.-]*)*$`)
)

func validPackage(dir string) bool {
	return dir == "." || len(dir) <= 128 && packagePath.MatchString(dir) && module.CheckImportPath(dir) == nil
}

func validatePackages(dirs []string) error {
	if len(dirs) == 0 || len(dirs) > maxNodes {
		return ErrInvalidPackages
	}
	seen := make(map[string]bool, len(dirs))
	for _, dir := range dirs {
		if !validPackage(dir) || seen[dir] {
			return ErrInvalidPackages
		}
		seen[dir] = true
	}
	return nil
}

func (g importGraph) declaredOnce(dir string) bool {
	count := 0
	for _, node := range g.nodes {
		if node == dir {
			count++
		}
	}
	return count == 1
}

// Check each set independently. An empty, readable leaf is one promise.
// A missing node or unreadable source cannot prove any such promise.
func (r *Result) checkExact(g importGraph, read func(string) *source) {
	remaining := maxClaims
	for _, dir := range r.Exact {
		if !g.declaredOnce(dir) {
			r.Gaps = append(r.Gaps, Gap{
				Code: "exact_node", Path: overview,
				Message: fmt.Sprintf("Declare exactly one node for %s.", packageLabel(dir)),
			})
			continue
		}
		if g.unresolved[dir] {
			continue // A missing endpoint could be the very import we would flag.
		}
		src := read(dir)
		if src == nil {
			continue
		}
		missing, gap := g.omissions(dir, src, remaining)
		r.Findings = append(r.Findings, missing...)
		remaining -= len(missing)
		if gap != nil {
			r.Gaps = append(r.Gaps, *gap)
		} else {
			r.Checked++
		}
	}
}

func (g importGraph) omissions(dir string, src *source, remaining int) ([]Finding, *Gap) {
	documented := make(map[string]bool)
	for _, edge := range g.edges {
		if edge.from == dir {
			documented[edge.to] = true
		}
	}
	if len(src.imports) > maxClaims {
		return nil, diagramLimit(dir)
	}
	var missing []Finding
	var gap *Gap
	for _, target := range slices.Sorted(maps.Keys(src.imports)) {
		if documented[target] {
			continue
		}
		loc := src.imports[target]
		if !validPackage(target) {
			if gap == nil {
				gap = &Gap{Code: "unsupported_import", Path: loc.path, Line: loc.line, Message: "Cannot represent this import as a package path."}
			}
			continue
		}
		if len(missing) == remaining {
			return missing, diagramLimit(dir)
		}
		missing = append(missing, Finding{
			Path: loc.path, Line: loc.line, From: dir, To: target,
			Message: fmt.Sprintf("Undocumented direct import of %s in %s.", packageLabel(target), packageLabel(dir)),
			Hint:    "Add the missing solid arrow if intentional, or reconsider the dependency.",
		})
	}
	return missing, gap
}

func diagramLimit(dir string) *Gap {
	return &Gap{Code: "limit", Path: dir, Message: "Too many direct imports to compare with the diagram."}
}
