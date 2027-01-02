package check

import (
	"cmp"
	"context"
	"maps"
	"slices"
)

// Inspection describes a single source inventory. Shown counts distinct imports
// also drawn on the selected page. A nil count means the overlap is unknown.
type Inspection struct {
	Module string `json:"module"`
	Page   string `json:"page"`
	Snapshot
	Shown    *int            `json:"shown"`
	Findings []Issue         `json:"findings"`
	Sources  []PackageCounts `json:"sources"`
}

// PackageCounts includes only direct relationships within the module.
type PackageCounts struct {
	Path      string `json:"path"`
	Imports   int    `json:"imports"`
	Importers int    `json:"importers"`
	Shown     *int   `json:"shown"`
}

// Inspect reads the same declared pairs and ordinary claims as one side of a
// review. A broken page can limit the overlap without hiding the inventory.
func Inspect(ctx context.Context, dir, page string) (Inspection, error) {
	if err := validatePage(page); err != nil {
		return Inspection{}, err
	}
	root, mod, err := openModule(ctx, dir)
	if err != nil {
		return Inspection{}, err
	}
	defer func() { _ = root.Close() }()
	name := mod.Module.Mod.Path
	e, err := readEvidence(ctx, root, name, Options{Page: page})
	if err != nil {
		return Inspection{}, err
	}
	report := Inspection{
		Module: name, Page: cmp.Or(page, overview), Snapshot: e.summary,
		Findings: append([]Issue{}, e.allIssues()...),
	}
	incoming := make(map[string]int)
	shown := make(map[string]int)
	for _, edge := range e.imports {
		incoming[edge.To]++
		if e.claims[pair{edge.From, edge.To}] != 0 {
			shown[edge.From]++
		}
	}
	if report.Coverage == Clean || report.Coverage == Findings {
		report.Shown = new(int)
	}
	for _, dir := range slices.Sorted(maps.Keys(e.packages)) {
		row := PackageCounts{Path: dir, Imports: len(e.packages[dir].imports), Importers: incoming[dir]}
		if report.Shown != nil {
			row.Shown = new(shown[dir])
			*report.Shown += *row.Shown
		}
		report.Sources = append(report.Sources, row)
	}
	if err := ctx.Err(); err != nil {
		return Inspection{}, err
	}
	return report, nil
}

// PreviewSource offers a small map that fits even when every target is a
// different node. A leaf illustrates an exact check in a module without edges.
func (r Inspection) PreviewSource() string {
	best := min(maxNodes, maxClaims+1)
	var name string
	for _, p := range r.Sources {
		if r.Imports == 0 {
			return p.Path
		}
		if p.Imports > 0 && p.Imports < best {
			best, name = p.Imports, p.Path
		}
	}
	return name
}
