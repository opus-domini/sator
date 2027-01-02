package check

import (
	"cmp"
	"context"
	"maps"
	"slices"
)

// Affected separates changed production files from other packages with a
// declared dependency on them. No diagram or toolchain claim is evaluated.
type Affected struct {
	Module         string             `json:"module"`
	Changed        []PackageChange    `json:"changed"`
	Importers      []AffectedImporter `json:"importers"`
	BaseUnresolved []string           `json:"base_unresolved"`
	HeadUnresolved []string           `json:"head_unresolved"`
}

// PackageChange names a directory added, modified or removed in the head.
type PackageChange struct {
	Path   string       `json:"path"`
	Status string       `json:"status"`
	Files  []FileChange `json:"files"`
}

// FileChange identifies one changed module-relative path.
type FileChange struct {
	Path   string `json:"path"`
	Status string `json:"status"`
}

// AffectedImporter gives the first hop to a nearest changed package in Tree.
type AffectedImporter struct {
	Importer
	Tree   string `json:"tree"`
	Target string `json:"target"`
}

// AffectedBy compares production sources, including edits that leave every
// import intact. Each tree supplies its own paths to changed packages.
func AffectedBy(ctx context.Context, base, dir string) (Affected, error) {
	before, after, module, err := scanPair(ctx, base, dir)
	if err != nil {
		return Affected{}, err
	}
	changed := changedPackages(before, after)
	baseEdges, headEdges := before.imports(), after.imports()
	result := Affected{
		Module: module, Changed: changed,
		BaseUnresolved: before.unresolved(baseEdges), HeadUnresolved: after.unresolved(headEdges),
	}
	importers := make(map[string]AffectedImporter)
	before.collectImporters("base", baseEdges, changed, importers)
	after.collectImporters("head", headEdges, changed, importers)
	result.Importers = slices.SortedFunc(maps.Values(importers), func(a, b AffectedImporter) int {
		return cmp.Or(cmp.Compare(a.Distance, b.Distance), cmp.Compare(a.From, b.From))
	})
	if result.Importers == nil {
		result.Importers = []AffectedImporter{}
	}
	if err := ctx.Err(); err != nil {
		return Affected{}, err
	}
	return result, nil
}

func changedPackages(before, after inventory) []PackageChange {
	changed := []PackageChange{}
	for _, name := range unionKeys(before, after) {
		a, b := before[name], after[name]
		row := PackageChange{Path: name, Status: "modified"}
		switch {
		case a == nil:
			row.Status = "added"
			a = &source{}
		case b == nil:
			row.Status = "removed"
			b = &source{}
		case maps.Equal(a.files, b.files):
			continue
		}
		for _, file := range unionKeys(a.files, b.files) {
			previous, had := a.files[file]
			current, has := b.files[file]
			switch {
			case !had:
				row.Files = append(row.Files, FileChange{file, "added"})
			case !has:
				row.Files = append(row.Files, FileChange{file, "removed"})
			case previous != current:
				row.Files = append(row.Files, FileChange{file, "modified"})
			}
		}
		changed = append(changed, row)
	}
	return changed
}

func unionKeys[V any](a, b map[string]V) []string {
	names := slices.AppendSeq(slices.Collect(maps.Keys(a)), maps.Keys(b))
	slices.Sort(names)
	return slices.Compact(names)
}

// A reverse walk discovers importers only after their next hop. Propagating
// the changed target in that order keeps one witness without storing paths.
func (inv inventory) collectImporters(tree string, edges []Import, changed []PackageChange, out map[string]AffectedImporter) {
	var starts []string
	targets := make(map[string]string)
	for _, pkg := range changed {
		if inv[pkg.Path] != nil {
			starts = append(starts, pkg.Path)
			targets[pkg.Path] = pkg.Path
		}
	}
	if len(starts) == 0 {
		return
	}
	graph := inv.traversal(edges, true)
	hops := graph.walk(starts...)
	for _, name := range graph.queue[len(starts):] {
		hop := hops[name]
		targets[name] = targets[hop.To]
		prev, found := out[name]
		if !found || hop.Distance < prev.Distance || (hop.Distance == prev.Distance && tree == "head") {
			out[name] = AffectedImporter{Importer: hop, Tree: tree, Target: targets[name]}
		}
	}
}
