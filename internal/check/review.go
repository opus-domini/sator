package check

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"os"
	"slices"
)

// A review compares regressions. It may also return Incomplete.
const (
	NoRegressions = "no_regressions"
	Regressions   = "regressions"
	staleArrow    = "stale_arrow"
	missingArrow  = "missing_arrow"
)

// Review separates changes in code from the promises made about it.
// Added, New and Inherited point into the head. Removed, Resolved and
// Withdrawn refer to the base. Neither checkout needs a diagram.
type Review struct {
	Module    string   `json:"module"`
	Status    string   `json:"status"`
	Page      string   `json:"page"`
	Exact     []string `json:"exact,omitempty"`
	Base      Snapshot `json:"base"`
	Head      Snapshot `json:"head"`
	Added     []Change `json:"added"`
	Removed   []Change `json:"removed"`
	New       []Issue  `json:"new"`
	Inherited []Issue  `json:"inherited"`
	Resolved  []Issue  `json:"resolved"`
	Withdrawn []Import `json:"withdrawn"`
}

// Change locates a declaration and summarizes the same direction in the
// other tree (base for an addition, head for a removal).
type Change struct {
	Import
	Other Connection `json:"other"`
}

// Connection names the first hop and length of an indirect route. Missing
// endpoints, self-imports and disconnected packages have no route to display.
type Connection struct {
	Status   string   `json:"status"`
	Distance int      `json:"distance,omitempty"`
	Via      string   `json:"via,omitempty"`
	Absent   []string `json:"absent,omitempty"`
}

// Snapshot reports diagram evidence independently of source inventory size.
type Snapshot struct {
	Packages     int      `json:"packages"`
	Imports      int      `json:"imports"`
	Unresolved   []string `json:"unresolved"`
	Coverage     string   `json:"coverage"`
	Checked      int      `json:"checked"`
	Gaps         []Gap    `json:"gaps"`
	Unclassified []Issue  `json:"unclassified,omitempty"`
}

// Issue identifies one contradiction and its physical source.
type Issue struct {
	Kind string `json:"kind"`
	Import
}

type pair struct{ from, to string }

type evidence struct {
	summary  Snapshot
	packages inventory
	imports  []Import
	claims   map[pair]int
	issues   map[pair]Issue
}

// Compare examines two different directories for one module. A broken
// inventory invalidates the delta. A broken page only limits the claim review.
func Compare(ctx context.Context, base, dir string, opts Options) (Review, error) {
	if _, err := opts.selection(); err != nil {
		return Review{}, err
	}
	if opts.Only != "" && opts.Only != DirectImportID {
		return Review{}, ErrImportConflict
	}
	left, right, module, err := openPair(ctx, base, dir)
	if err != nil {
		return Review{}, err
	}
	defer func() { _ = left.Close(); _ = right.Close() }()
	before, err := readEvidence(ctx, left, module, opts)
	if err != nil {
		return Review{}, fmt.Errorf("base: %w", err)
	}
	after, err := readEvidence(ctx, right, module, opts)
	if err != nil {
		return Review{}, fmt.Errorf("head: %w", err)
	}
	review := Review{
		Module: module, Status: NoRegressions, Page: cmp.Or(opts.Page, overview),
		Exact: slices.Sorted(slices.Values(opts.Exact)), Base: before.summary, Head: after.summary,
		Added: after.changesFrom(ctx, before), Removed: before.changesFrom(ctx, after),
		New: []Issue{}, Inherited: []Issue{}, Resolved: []Issue{}, Withdrawn: []Import{},
	}
	review.compareClaims(before, after, opts.Page != "" || len(opts.Exact) > 0)
	if err := ctx.Err(); err != nil {
		return Review{}, err
	}
	return review, nil
}

func readEvidence(ctx context.Context, root *os.Root, module string, opts Options) (evidence, error) {
	inv, err := scanModule(ctx, root, module)
	if err != nil {
		return evidence{}, err
	}
	result, graph := evaluateImports(root, opts, inv.lookup)
	imports := inv.imports()
	unresolved := make(map[string]bool)
	for _, edge := range imports {
		if inv[edge.To] == nil {
			unresolved[edge.To] = true
		}
	}
	e := evidence{
		packages: inv, imports: imports, claims: make(map[pair]int), issues: make(map[pair]Issue),
		summary: Snapshot{
			Packages: len(inv), Imports: len(imports), Unresolved: slices.Sorted(maps.Keys(unresolved)),
			Coverage: result.Status, Checked: result.Checked, Gaps: result.Gaps,
		},
	}
	if e.summary.Unresolved == nil {
		e.summary.Unresolved = []string{}
	}
	for _, c := range graph.edges {
		p := pair{c.from, c.to}
		if e.claims[p] == 0 {
			e.claims[p] = c.line
		}
	}
	// A given pair cannot be both missing and stale in the same diagram.
	for _, f := range result.Findings {
		p := pair{f.From, f.To}
		if _, found := e.issues[p]; !found {
			e.issues[p] = Issue{Kind: f.kind, Import: Import{From: f.From, To: f.To, Path: f.Path, Line: f.Line}}
		}
	}
	return e, nil
}

func (e evidence) changesFrom(ctx context.Context, other evidence) []Change {
	delta := []Change{}
	var graph *traversal
	var start string
	for _, edge := range e.imports {
		if ctx.Err() != nil {
			return nil // Compare discards the whole report on cancellation.
		}
		if src := other.packages[edge.From]; src != nil {
			if _, found := src.imports[edge.To]; found {
				continue
			}
		}
		var connection Connection
		switch missing := other.packages.absent(edge.From, edge.To); {
		case len(missing) != 0:
			connection = Connection{Status: "absent", Absent: missing}
		case edge.From == edge.To:
			connection = Connection{Status: "self"}
		default:
			if graph == nil {
				graph = other.packages.traversal(other.imports, false)
			}
			// The input is sorted by source, then target.
			if start != edge.From {
				start = edge.From
				graph.walk(start)
			}
			connection = graph.connection(edge.To)
		}
		delta = append(delta, Change{Import: edge, Other: connection})
	}
	return delta
}

func (g *traversal) connection(to string) Connection {
	hop, ok := g.reached[to]
	if !ok {
		return Connection{Status: "no_path"}
	}
	distance := hop.Distance
	for hop.Distance > 1 {
		hop = g.reached[hop.From]
	}
	return Connection{Status: "indirect", Distance: distance, Via: hop.To}
}

func orderedPairs[T any](items map[pair]T) []pair {
	return slices.SortedFunc(maps.Keys(items), func(a, b pair) int {
		return cmp.Or(cmp.Compare(a.from, b.from), cmp.Compare(a.to, b.to))
	})
}

func (e evidence) allIssues() []Issue {
	var out []Issue
	for _, p := range orderedPairs(e.issues) {
		out = append(out, e.issues[p])
	}
	return out
}

func (r *Review) compareClaims(before, after evidence, required bool) {
	lost := r.Head.Coverage == NoCoverage && (required || r.Base.Coverage != NoCoverage)
	if lost || r.Base.Coverage == Incomplete || r.Head.Coverage == Incomplete {
		r.Status = Incomplete
		r.Base.Unclassified = before.allIssues()
		r.Head.Unclassified = after.allIssues()
		return
	}
	for _, p := range orderedPairs(after.issues) {
		current := after.issues[p]
		if before.issues[p].Kind == current.Kind {
			r.Inherited = append(r.Inherited, current)
		} else {
			r.New = append(r.New, current)
			r.Status = Regressions
		}
	}
	for _, p := range orderedPairs(before.claims) {
		if after.claims[p] == 0 {
			r.Withdrawn = append(r.Withdrawn, Import{From: p.from, To: p.to, Path: r.Page, Line: before.claims[p]})
		}
	}
	for _, p := range orderedPairs(before.issues) {
		previous := before.issues[p]
		if previous.Kind == staleArrow && after.claims[p] == 0 {
			continue
		}
		if _, outstanding := after.issues[p]; !outstanding {
			r.Resolved = append(r.Resolved, previous)
		}
	}
}
