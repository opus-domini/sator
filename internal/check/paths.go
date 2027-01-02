package check

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// PathQuery names distinct package directories in a module and an optional
// second copy of that module for comparison.
type PathQuery struct {
	From, To string
	Base     string
}

// Explanation holds one shortest declared path in each selected tree.
type Explanation struct {
	Module string `json:"module"`
	From   string `json:"from"`
	To     string `json:"to"`
	Base   *Route `json:"base,omitempty"`
	Head   Route  `json:"head"`
}

// Route distinguishes missing packages from two disconnected packages.
type Route struct {
	Status string   `json:"status"`
	Steps  []Import `json:"steps"`
	Absent []string `json:"absent,omitempty"`
}

// Impact lists the other packages with a path to Package.
type Impact struct {
	Module    string     `json:"module"`
	Package   string     `json:"package"`
	Direct    int        `json:"direct"`
	Indirect  int        `json:"indirect"`
	Importers []Importer `json:"importers"`
}

// Importer gives the first hop of a shortest path to the selected target.
type Importer struct {
	Import
	Distance int `json:"distance"`
}

func inventoryAt(ctx context.Context, dir string) (inventory, string, error) {
	root, mod, err := openModule(ctx, dir)
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = root.Close() }()
	name := mod.Module.Mod.Path
	inv, err := scanModule(ctx, root, name)
	return inv, name, err
}

// Why explains one connection without requiring an import diagram.
func Why(ctx context.Context, dir string, q PathQuery) (Explanation, error) {
	if err := validatePackages([]string{q.From, q.To}); err != nil {
		return Explanation{}, err
	}
	report := Explanation{From: q.From, To: q.To}
	if q.Base == "" {
		inv, name, err := inventoryAt(ctx, dir)
		if err != nil {
			return Explanation{}, err
		}
		report.Module = name
		report.Head = inv.route(q.From, q.To)
		if len(report.Head.Absent) > 0 {
			return Explanation{}, fmt.Errorf("no production source for %s", strings.Join(report.Head.Absent, ", "))
		}
	} else {
		left, right, name, err := openPair(ctx, q.Base, dir)
		if err != nil {
			return Explanation{}, err
		}
		defer func() { _ = left.Close(); _ = right.Close() }()
		before, err := scanModule(ctx, left, name)
		if err != nil {
			return Explanation{}, fmt.Errorf("base: %w", err)
		}
		after, err := scanModule(ctx, right, name)
		if err != nil {
			return Explanation{}, fmt.Errorf("head: %w", err)
		}
		report.Module = name
		base := before.route(q.From, q.To)
		report.Base = &base
		report.Head = after.route(q.From, q.To)
		if len(base.Absent) > 0 && len(report.Head.Absent) > 0 {
			return Explanation{}, fmt.Errorf("neither tree has both packages: absent in base: %s, absent in head: %s",
				strings.Join(base.Absent, ", "), strings.Join(report.Head.Absent, ", "))
		}
	}
	if err := ctx.Err(); err != nil {
		return Explanation{}, err
	}
	return report, nil
}

func (inv inventory) route(from, to string) Route {
	result := Route{Status: "no_path", Steps: []Import{}, Absent: inv.absent(from, to)}
	if len(result.Absent) > 0 {
		result.Status = "absent"
		return result
	}
	hops := inv.walk(from, false)
	if hops[to].Distance == 0 {
		return result
	}
	for next := to; next != from; next = hops[next].From {
		result.Steps = append(result.Steps, hops[next].Import)
	}
	slices.Reverse(result.Steps)
	result.Status = "direct"
	if len(result.Steps) > 1 {
		result.Status = "indirect"
	}
	return result
}

func (inv inventory) absent(from, to string) []string {
	var missing []string
	if inv[from] == nil {
		missing = append(missing, from)
	}
	if to != from && inv[to] == nil {
		missing = append(missing, to)
	}
	return missing
}

// ImpactOf follows declared imports backward. Distances count import edges.
func ImpactOf(ctx context.Context, dir, target string) (Impact, error) {
	if !validPackage(target) {
		return Impact{}, ErrInvalidPackages
	}
	inv, name, err := inventoryAt(ctx, dir)
	if err != nil {
		return Impact{}, err
	}
	if inv[target] == nil {
		return Impact{}, fmt.Errorf("no production source for %s", target)
	}
	hops := inv.walk(target, true)
	importers := slices.SortedFunc(maps.Values(hops), func(a, b Importer) int {
		return cmp.Or(cmp.Compare(a.Distance, b.Distance), cmp.Compare(a.From, b.From))
	})
	if err := ctx.Err(); err != nil {
		return Impact{}, err
	}
	report := Impact{Module: name, Package: target, Importers: importers}
	if report.Importers == nil {
		report.Importers = []Importer{}
	}
	for _, hop := range importers {
		if hop.Distance == 1 {
			report.Direct++
		} else {
			report.Indirect++
		}
	}
	return report, nil
}

func (inv inventory) walk(start string, reverse bool) map[string]Importer {
	return inv.traversal(inv.imports(), reverse).walk(start)
}

// A comparison reuses the adjacency list and one search across a group of
// changes from the same source. Neighbors are lexical in either direction.
type traversal struct {
	reverse  bool
	adjacent map[string][]Import
	reached  map[string]Importer
	queue    []string
}

func (inv inventory) traversal(edges []Import, reverse bool) *traversal {
	g := &traversal{
		reverse:  reverse,
		adjacent: make(map[string][]Import),
		reached:  make(map[string]Importer),
		queue:    make([]string, 0, len(inv)),
	}
	for _, edge := range edges {
		if inv[edge.To] == nil {
			continue
		}
		at := edge.From
		if reverse {
			at = edge.To
		}
		g.adjacent[at] = append(g.adjacent[at], edge)
	}
	return g
}

// The next walk replaces the result. Keep every witness in import direction.
func (g *traversal) walk(start string) map[string]Importer {
	clear(g.reached)
	g.queue = append(g.queue[:0], start)
	for i := 0; i < len(g.queue); i++ {
		cur := g.queue[i]
		distance := g.reached[cur].Distance + 1
		for _, edge := range g.adjacent[cur] {
			next := edge.To
			if g.reverse {
				next = edge.From
			}
			if next == start || g.reached[next].Distance != 0 {
				continue
			}
			g.reached[next] = Importer{Import: edge, Distance: distance}
			g.queue = append(g.queue, next)
		}
	}
	return g.reached
}
