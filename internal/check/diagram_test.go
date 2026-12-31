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
	claims, gap := readDiagram([]byte(strings.ReplaceAll(page, "\n", "\r\n")))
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
		{"sequence", strings.Replace(demo, "flowchart TB", "sequenceDiagram", 1), "unsupported_diagram"},
		{"no solid arrows", overviewWith(`A -. "opens" .-> B`), "empty_diagram"},
		{"unknown target", overviewWith(simple + "\nPUB --> UNKNOWN"), "unknown_node"},
		{"duplicate id", overviewWith(simple + "\nPUB(\"other\")"), "ambiguous_node"},
		{"different command", strings.Replace(demo, "cmd/orders", "cmd/other", 1), "ambiguous_node"},
		{"traversal", strings.Replace(demo, "cmd/orders", "../secrets", 1), "unsupported_diagram"},
		{"encoded markup", strings.Replace(demo, "cmd/orders", "<b>app</b>", 1), "unsupported_diagram"},
		{"unsupported arrow", overviewWith(simple + "\nENTRY -->|via| PUB"), "unsupported_diagram"},
		{"compound arrow", overviewWith(simple + " --> ENTRY"), "unsupported_diagram"},
		{"excessive arrows", overviewWith(simple + strings.Repeat("\nENTRY --> PUB", maxClaims)), "unsupported_diagram"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			edges, problem := readDiagram([]byte(tc.page))
			if len(edges) > 0 || problem == nil || problem.Path != overview || problem.Code != tc.code || problem.Message == "" {
				t.Fatalf("want %s without claims, got %+v, %+v", tc.code, edges, problem)
			}
		})
	}
}

func FuzzReadDiagram(f *testing.F) {
	f.Add(overviewWith(simple))
	f.Add(overviewWith(simple + "\nPUB --> UNKNOWN"))
	f.Add(overviewWith("BAD(\"../outside\")"))
	f.Add("```mermaid\naccTitle: Go imports")
	f.Fuzz(func(t *testing.T, page string) {
		if len(page) > maxFileBytes {
			return
		}
		edges, gap := readDiagram([]byte(page))
		if gap != nil {
			if gap.Code == "" || len(edges) != 0 {
				t.Fatal("ambiguous diagram produced claims")
			}
			return
		}
		if len(edges) == 0 || len(edges) > maxClaims {
			t.Fatalf("invalid evidence count %d", len(edges))
		}
		lines := strings.Split(page, "\n")
		for _, e := range edges {
			if !fs.ValidPath(e.from) || !fs.ValidPath(e.to) || e.line < 1 || e.line > len(lines) || !strings.Contains(lines[e.line-1], "-->") {
				t.Fatalf("unsafe package mapping or wrong evidence line: %+v", e)
			}
		}
	})
}
func TestConflictingLegends(t *testing.T) {
	page := overviewWith(simple)
	other := strings.Replace(legend, "pkg/orders", "pkg/alternative", 1)
	for _, sep := range []string{" ", "\n", "\n\n"} {
		for _, pair := range [][2]string{{legend, other}, {other, legend}} {
			data := strings.Replace(page, legend, strings.Join(pair[:], sep), 1)
			edges, gap := readDiagram([]byte(data))
			if len(edges) > 0 || gap == nil || gap.Code != "unknown_mapping" {
				t.Fatalf("contradictory legends separated by %q: got %v, %+v", sep, edges, gap)
			}
		}
	}
}
