package check

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	overview        = "docs/architecture/overview.md"
	maxClaims       = 512
	maxNodes        = 256
	englishTitle    = "accTitle: Go imports"
	portugueseTitle = "accTitle: Dependências em Go"
)

type claim struct {
	from, to string
	line     int
}

type diagram struct {
	lines           []string
	start           int
	public, command string
}

func diagramGap(code string, line int, message string) *Gap {
	return &Gap{Code: code, Path: overview, Line: line, Message: message}
}

// Match the starter's explicit mapping, never the first package in pkg/.
var (
	englishLegend    = regexp.MustCompile("^`pkg` stands for `(pkg/[a-zA-Z0-9_-]+)`[.] Other packages below `(cmd/[a-zA-Z0-9_-]+)` live under `internal/`[.] Solid arrows represent direct Go package imports[.]")
	portugueseLegend = regexp.MustCompile("^`pkg` representa `(pkg/[a-zA-Z0-9_-]+)`[.] Os demais pacotes abaixo de `(cmd/[a-zA-Z0-9_-]+)` ficam em `internal/`[.] Setas sólidas representam imports diretos entre pacotes Go[.]")
)

func readDiagram(data []byte) ([]claim, *Gap) {
	if !utf8.Valid(data) {
		return nil, diagramGap("invalid_document", 0, "The architecture overview is not valid UTF-8.")
	}
	lines := strings.Split(string(data), "\n")
	var selected diagram
	for i := 0; i < len(lines); i++ {
		if strings.HasPrefix(strings.TrimSpace(lines[i]), "<!--") {
			i = endComment(lines, i)
			continue
		}
		fence, info := openingFence(lines[i])
		if fence == "" {
			continue
		}
		start := i + 1
		i = closingFence(lines, start, fence)
		if info != "mermaid" {
			continue
		}
		legend, ambiguous := importTitle(lines[start:i])
		if legend == nil {
			continue
		}
		if ambiguous || selected.lines != nil {
			return nil, diagramGap("ambiguous_diagram", start, "Keep a single titled Go import diagram.")
		}
		if i == len(lines) {
			return nil, diagramGap("unclosed_diagram", start, "Close the Go import diagram fence.")
		}
		pkg, cmd, ok := packageMapping(lines[i+1:], legend)
		if !ok {
			return nil, diagramGap("unknown_mapping", i+1, "The Go diagram needs its explicit package and solid-arrow legend.")
		}
		selected = diagram{lines: lines[start:i], start: start + 1, public: pkg, command: cmd}
	}
	if selected.lines == nil {
		return nil, diagramGap("no_diagram", 0, "No supported Go imports diagram in the overview.")
	}
	return selected.claims()
}

func endComment(lines []string, start int) int {
	for i := start; i < len(lines); i++ {
		if strings.Contains(lines[i], "-->") {
			return i
		}
	}
	return len(lines)
}

func indentedCode(line string) bool {
	return strings.HasPrefix(line, "    ") || strings.HasPrefix(strings.TrimLeft(line, " "), "\t")
}

// Skip other fenced blocks, including a longer fence around an example.
func openingFence(line string) (string, string) {
	if indentedCode(line) {
		return "", ""
	}
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "```") && !strings.HasPrefix(line, "~~~") {
		return "", ""
	}
	rest := strings.TrimLeft(line, line[:1])
	return line[:len(line)-len(rest)], strings.TrimSpace(rest)
}

func closingFence(lines []string, start int, fence string) int {
	for i := start; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if !indentedCode(lines[i]) && strings.HasPrefix(line, fence) && strings.Trim(line, fence[:1]) == "" {
			return i
		}
	}
	return len(lines)
}

func importTitle(lines []string) (*regexp.Regexp, bool) {
	var legend *regexp.Regexp
	titles := 0
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "accTitle:") {
			titles++
		}
		switch line {
		case englishTitle:
			legend = englishLegend
		case portugueseTitle:
			legend = portugueseLegend
		}
	}
	return legend, titles > 1
}

func packageMapping(lines []string, legend *regexp.Regexp) (string, string, bool) {
	for _, line := range lines {
		if line = strings.TrimSpace(line); line != "" {
			if parts := legend.FindStringSubmatch(line); parts != nil && len(parts[1]) <= 128 && len(parts[2]) <= 128 {
				return parts[1], parts[2], true
			}
			break
		}
	}
	return "", "", false
}

const nodeID = `[A-Za-z][A-Za-z0-9_]{0,63}`

var (
	nodePattern   = regexp.MustCompile(`^(` + nodeID + `)\((\[?)"([A-Za-z0-9_-]+(?:/[A-Za-z0-9_-]+)*)"(\]?)\)(?::{3}[A-Za-z0-9_-]+)?$`)
	arrowPattern  = regexp.MustCompile(`^(` + nodeID + `)[ \t]+-->[ \t]+(` + nodeID + `)$`)
	wiringPattern = regexp.MustCompile(`^` + nodeID + ` -\. "(opens|abre)" \.-> ` + nodeID + `$`)
)

func (d diagram) claims() ([]claim, *Gap) {
	if strings.TrimSpace(d.lines[0]) != "flowchart TB" {
		return nil, diagramGap("unsupported_diagram", d.start, "Expected a Go imports flowchart TB.")
	}
	nodes := make(map[string]string)
	var edges []claim
	for n, raw := range d.lines {
		line, pos := strings.TrimSpace(raw), d.start+n
		if n == 0 || annotation(line) {
			continue
		}
		if len(line) > 512 {
			return nil, unsupported(pos)
		}
		if parts := nodePattern.FindStringSubmatch(line); parts != nil {
			dir := d.packageDir(parts[3])
			if dir == "" || len(parts[2]) != len(parts[4]) || nodes[parts[1]] != "" || len(nodes) >= maxNodes {
				return nil, diagramGap("ambiguous_node", pos, "Use unique node IDs and unambiguous package labels.")
			}
			nodes[parts[1]] = dir
			continue
		}
		parts := arrowPattern.FindStringSubmatch(line)
		if parts == nil || len(edges) >= maxClaims {
			return nil, unsupported(pos)
		}
		edges = append(edges, claim{from: parts[1], to: parts[2], line: pos})
	}
	if len(edges) == 0 {
		return nil, diagramGap("empty_diagram", d.start, "No solid direct import arrows to check.")
	}
	return resolveClaims(edges, nodes)
}

func annotation(line string) bool {
	return line == "" || line == englishTitle || line == portugueseTitle ||
		strings.HasPrefix(line, "accDescr:") || wiringPattern.MatchString(line) ||
		(strings.HasPrefix(line, "classDef ") && !strings.ContainsAny(line, ";<>"))
}

// Resolve after collecting declarations. Mermaid permits forward references.
func resolveClaims(edges []claim, nodes map[string]string) ([]claim, *Gap) {
	for i, e := range edges {
		if nodes[e.from] == "" || nodes[e.to] == "" {
			return nil, diagramGap("unknown_node", e.line, "Declare both packages before relying on this arrow.")
		}
		edges[i].from, edges[i].to = nodes[e.from], nodes[e.to]
	}
	return edges, nil
}

func unsupported(line int) *Gap {
	return diagramGap("unsupported_diagram", line, "The diagram exceeds the supported syntax or claim limit. Review the arrows manually.")
}

func (d diagram) packageDir(label string) string {
	switch {
	case label == "pkg":
		return d.public
	case label == d.command:
		return label
	case len(label) > 128, strings.HasPrefix(label, "cmd/"), strings.HasPrefix(label, "pkg/"), strings.HasPrefix(label, "internal/"):
		return ""
	default:
		return "internal/" + label
	}
}
