package check

import (
	"io/fs"
	"strings"
	"testing"
)

func TestDiagramSelection(t *testing.T) {
	demo := overviewWith(simple)
	unrelated := "```mermaid\nflowchart TB\n  accTitle: Requests\n  A --> B\n```\n"
	quoted := "````markdown\n" + demo + "````\n"
	page := unrelated + quoted + demo + unrelated
	graph, gap := readDiagram([]byte(strings.ReplaceAll(page, "\n", "\r\n")), overview, false)
	claims := graph.edges
	if gap != nil || len(claims) != 1 || claims[0].from != "cmd/orders" || claims[0].to != "pkg/orders" ||
		claims[0].line != strings.Count(unrelated+quoted, "\n")+6 {
		t.Fatalf("wrong block, mapping or physical line: %+v, %+v", claims, gap)
	}

	for _, tc := range []struct{ name, page, code string }{
		{"other charts", unrelated, "no_diagram"},
		{"fenced example", quoted, "no_diagram"},
		{"hidden example", "<!--\n" + demo + "-->\n", "no_diagram"},
		{"literal example", "<pre>\n" + demo + "</pre>\n", "no_diagram"},
		{"indented comment", demo + "\n    <!--\n\n" + demo, "ambiguous_diagram"},
		{"additional quoted diagram", demo + "\n> " + strings.ReplaceAll(demo, "\n", "\n> "), "ambiguous_diagram"},
		{"indented example", "    " + strings.ReplaceAll(demo, "\n", "\n    "), "no_diagram"},
		{"duplicate blocks", demo + demo, "ambiguous_diagram"},
		{"two titles", overviewWith("accTitle: Other\n" + simple), "ambiguous_diagram"},
		{"no legend", strings.Replace(demo, legend, "", 1), "unknown_mapping"},
		{"conceptual", strings.Replace(demo, "direct Go package imports", "runtime calls", 1), "unknown_mapping"},
		{"bad bytes", demo + "\xff", "invalid_document"},
		{"not closed", strings.TrimSuffix(demo, "\n```\n\n"+legend+"\n"), "unclosed_diagram"},
		{"other direction", strings.Replace(demo, "flowchart TB", "flowchart RL", 1), "unsupported_diagram"},
		{"extra statement", strings.Replace(demo, "flowchart TB", "flowchart LR; A --> B", 1), "unsupported_diagram"},
		{"sequence", strings.Replace(demo, "flowchart TB", "sequenceDiagram", 1), "unsupported_diagram"},
		{"no solid arrows", overviewWith(`A -. "opens" .-> B`), "empty_diagram"},
		{"different command", strings.Replace(demo, "cmd/orders", "cmd/other", 1), "ambiguous_node"},
		{"traversal", strings.Replace(demo, "cmd/orders", "../secrets", 1), "unsupported_diagram"},
		{"encoded markup", strings.Replace(demo, "cmd/orders", "<b>app</b>", 1), "unsupported_diagram"},
		{"unsupported arrow", overviewWith(simple + "\nENTRY -->|via| PUB"), "unsupported_diagram"},
		{"compound arrow", overviewWith(simple + " --> ENTRY"), "unsupported_diagram"},
		{"excessive arrows", overviewWith(simple + strings.Repeat("\nENTRY --> PUB", maxClaims)), "unsupported_diagram"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			graph, problem := readDiagram([]byte(tc.page), overview, false)
			edges := graph.edges
			if len(edges) > 0 || problem == nil || problem.Path != "" || problem.Code != tc.code || problem.Message == "" {
				t.Fatalf("want %s without claims, got %+v, %+v", tc.code, edges, problem)
			}
		})
	}
}

func TestDiagramPartialClaims(t *testing.T) {
	for _, tc := range []struct {
		body, code string
		edges      int
	}{
		{simple + "\nPUB --> UNKNOWN", "unknown_node", 1},
		{simple + "\nUNKNOWN --> PUB", "unknown_node", 1},
		{simple + "\nPUB(\"other\")", "ambiguous_node", 0},
		{simple + "\nX(\"one\")\nX(\"two\")", "ambiguous_node", 1},
		{"A --> B", "unknown_node", 0},
	} {
		for _, exact := range []bool{false, true} {
			graph, gap := readDiagram([]byte(overviewWith(tc.body)), overview, exact)
			if gap != nil || len(graph.edges) != tc.edges || len(graph.gaps) == 0 || graph.gaps[0].Code != tc.code {
				t.Fatalf("expected %d resolved arrows and %s: %+v, %+v", tc.edges, tc.code, graph, gap)
			}
			if tc.edges == 1 && graph.edges[0] != (claim{from: "cmd/orders", to: "pkg/orders", line: 6}) {
				t.Fatalf("wrong surviving arrow: %+v", graph.edges)
			}
		}
	}
}

func FuzzReadDiagram(f *testing.F) {
	f.Add(overviewWith(simple))
	f.Add(strings.Replace(overviewWith(simple), englishTitle, "accTitle: Go imports — other.md", 1))
	f.Add(strings.Replace(overviewWith(simple), englishTitle, "accTitle: Go imports — ", 1))
	f.Add(strings.Replace(overviewWith(simple), "flowchart TB", "flowchart LR", 1))
	f.Add(strings.Replace(overviewWith(internalMap), legend, internalLegend, 1))
	f.Add(strings.Replace(overviewWith(internalMap), legend, internalLegend+"\n\n"+internalLegendPT, 1))
	f.Add(overviewWith(simple + "\nPUB --> UNKNOWN"))
	f.Add(overviewWith(simple + "\nPUB(\"other\")"))
	f.Add(overviewWith("A --> B"))
	f.Add(overviewWith("BAD(\"../outside\")"))
	f.Add("```mermaid\naccTitle: Go imports")
	f.Fuzz(func(t *testing.T, page string) {
		if len(page) > maxFileBytes {
			return
		}
		graph, gap := readDiagram([]byte(page), overview, false)
		edges := graph.edges
		if gap != nil {
			if gap.Code == "" || len(edges) != 0 {
				t.Fatal("ambiguous diagram produced claims")
			}
			return
		}
		if (len(edges) == 0 && len(graph.gaps) == 0) || len(edges) > maxClaims {
			t.Fatalf("invalid evidence count %d", len(edges))
		}
		lines := strings.Split(page, "\n")
		for _, problem := range graph.gaps {
			if problem.Line < 1 || problem.Line > len(lines) {
				t.Fatalf("bad diagnostic location: %+v", problem)
			}
			switch problem.Code {
			case "title_page":
				if !strings.HasPrefix(strings.TrimSpace(lines[problem.Line-1]), "accTitle:") {
					t.Fatalf("wrong title line: %+v", problem)
				}
			case "unknown_node", "ambiguous_node":
			default:
				t.Fatalf("unexpected partial evidence: %+v", problem)
			}
		}
		for _, e := range edges {
			if !fs.ValidPath(e.from) || !fs.ValidPath(e.to) || e.line < 1 || e.line > len(lines) || !strings.Contains(lines[e.line-1], "-->") {
				t.Fatalf("unsafe package mapping or wrong evidence line: %+v", e)
			}
		}
	})
}

const (
	internalLegend   = "Other packages below `cmd/orders` live under `internal/`. Solid arrows represent direct Go package imports."
	internalLegendPT = "Os demais pacotes abaixo de `cmd/orders` ficam em `internal/`. Setas sólidas representam imports diretos entre pacotes Go."
	internalMap      = `CMD(["cmd/orders"])
CLI("cli")
CMD --> CLI`
)

func TestInternalOnlyMap(t *testing.T) {
	root := newModule(t)
	write(t, root, "cmd/orders/main.go", "package main\nimport \"example.org/orders/internal/cli\"\nfunc main() { cli.Run() }")
	write(t, root, "internal/cli/run.go", "package cli\nfunc Run() {}")
	for _, tc := range []struct{ title, mapping string }{
		{englishTitle, internalLegend},
		{portugueseTitle, internalLegendPT},
	} {
		page := strings.NewReplacer(englishTitle, tc.title, legend, tc.mapping).Replace(overviewWith(internalMap))
		write(t, root, overview, page+"\nMore context for readers.\n")
		if r := inspect(t, root, Clean); r.Checked != 1 || len(r.Gaps) != 0 {
			t.Fatalf("missing internal import in %s: %+v", tc.title, r)
		}
		write(t, root, overview, strings.Replace(page, "CMD --> CLI", "CLI --> CMD", 1))
		r := inspect(t, root, Findings)
		if r.Checked != 1 || len(r.Findings) != 1 || r.Findings[0].From != "internal/cli" ||
			r.Findings[0].To != "cmd/orders" || r.Findings[0].Line != 6 {
			t.Fatalf("wrong reversal in %s: %+v", tc.title, r)
		}
		for _, extra := range []string{"\nUNUSED(\"pkg\")", "\nCLI --> PUBLIC\nPUBLIC(\"pkg\")"} {
			write(t, root, overview, strings.Replace(page, internalMap, internalMap+extra, 1))
			bad := inspect(t, root, Incomplete)
			if bad.Checked != 0 || len(bad.Gaps) != 1 || bad.Gaps[0].Code != "unknown_mapping" {
				t.Fatalf("unmapped public node in %s: %+v", tc.title, bad)
			}
		}
	}
}

func TestLegendExplanations(t *testing.T) {
	for _, tc := range []struct{ title, mapping, comment string }{
		{englishTitle, legend, "Other packages below the HTTP layer are omitted."},
		{englishTitle, internalLegend, "Other packages below `cmd/orders` are omitted."},
		{portugueseTitle, "`pkg` representa `pkg/orders`. " + internalLegendPT, "Os demais pacotes abaixo de HTTP foram omitidos."},
		{portugueseTitle, internalLegendPT, "Os demais pacotes abaixo de `cmd/orders` foram omitidos."},
	} {
		page := strings.NewReplacer(englishTitle, tc.title, legend, tc.mapping).Replace(overviewWith(internalMap))
		graph, gap := readDiagram([]byte(page+"\n"+tc.comment), overview, false)
		claims := graph.edges
		if gap != nil || len(claims) != 1 || claims[0].from != "cmd/orders" || claims[0].to != "internal/cli" {
			t.Errorf("lost the import after %q: %+v, %+v", tc.comment, claims, gap)
		}
	}
}

func TestConflictingLegends(t *testing.T) {
	other := strings.Replace(legend, "pkg/orders", "pkg/alternative", 1)
	anotherCommand := strings.Replace(internalLegend, "cmd/orders", "cmd/other", 1)
	anotherCommandPT := strings.Replace(internalLegendPT, "cmd/orders", "cmd/outro", 1)
	for _, sep := range []string{" ", "\n", "\n\n"} {
		for _, pair := range [][2]string{
			{legend, other}, {other, legend}, {legend, anotherCommand}, {anotherCommand, legend},
			{internalLegend, anotherCommand}, {legend, internalLegendPT}, {internalLegend, internalLegendPT},
			{internalLegend, "`pkg` stands for `pkg/late`."}, {legend, "Solid arrows represent runtime calls."},
			{internalLegend, "Other packages below `cmd/orders` live under `lib/`."},
			{internalLegendPT, "Os demais pacotes abaixo de `cmd/orders` ficam em `lib/`."},
			{internalLegendPT, anotherCommandPT}, {internalLegendPT, legend}, {internalLegendPT, "Setas sólidas representam eventos."},
		} {
			for _, body := range []string{simple, internalMap} {
				page := overviewWith(body)
				if pair[0] == internalLegendPT {
					page = strings.Replace(page, englishTitle, portugueseTitle, 1)
				}
				data := strings.Replace(page, legend, strings.Join(pair[:], sep), 1)
				graph, gap := readDiagram([]byte(data), overview, false)
				edges := graph.edges
				if len(edges) > 0 || gap == nil || gap.Code != "unknown_mapping" {
					t.Fatalf("conflicting legends %q separated by %q: got %v, %+v", pair, sep, edges, gap)
				}
			}
		}
	}
}
