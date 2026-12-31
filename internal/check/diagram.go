package check

import (
	"bytes"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
)

const (
	overview          = "docs/architecture/overview.md"
	maxClaims         = 512
	maxNodes          = 256
	englishTitle      = "accTitle: Go imports"
	portugueseTitle   = "accTitle: Dependências em Go"
	titleMarker       = " —"
	englishPaths      = "Package labels are relative to the module root."
	portuguesePaths   = "Os rótulos dos pacotes são relativos à raiz do módulo."
	englishLiteral    = englishPaths + " Solid arrows represent direct Go package imports."
	portugueseLiteral = portuguesePaths + " Setas sólidas representam imports diretos entre pacotes Go."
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

// The reader attaches the page path to each parser diagnostic.
func diagramGap(code string, line int, message string) *Gap {
	return &Gap{Code: code, Line: line, Message: message}
}

// Keep the command and arrow semantics explicit. Only diagrams that use
// the public shorthand need to name a directory under pkg/.
const (
	englishCommand    = "Other packages below `(cmd/[a-zA-Z0-9_-]+)` live under "
	portugueseCommand = "Os demais pacotes abaixo de `(cmd/[a-zA-Z0-9_-]+)` ficam em "
)

var (
	englishLegend    = regexp.MustCompile("^(?:`pkg` stands for `(pkg/[a-zA-Z0-9_-]+)`[.] )?" + englishCommand + "`internal/`[.] Solid arrows represent direct Go package imports[.]")
	portugueseLegend = regexp.MustCompile("^(?:`pkg` representa `(pkg/[a-zA-Z0-9_-]+)`[.] )?" + portugueseCommand + "`internal/`[.] Setas sólidas representam imports diretos entre pacotes Go[.]")
	commandMapping   = regexp.MustCompile(englishCommand + "|" + portugueseCommand)
)

var markdown = parser.New()

type importGraph struct {
	nodes      map[string]string
	edges      []claim
	gaps       []Gap
	unresolved map[string]bool // sources whose full target set cannot be established
}

func readDiagram(data []byte, page string, exact bool) (importGraph, *Gap) {
	if !utf8.Valid(data) {
		return importGraph{}, diagramGap("invalid_document", 0, "The import page is not valid UTF-8.")
	}
	doc := markdown.Parse(data)
	var selected diagram
	for _, block := range mermaidBlocks(doc, data) {
		lines := strings.Split(block.Value.Str(data), "\n")
		legend, ambiguous := importTitle(lines)
		if legend == nil {
			continue
		}
		// Keep the physical line in the original file even after other fences.
		segments := block.Value.Segments()
		start := bytes.Count(data[:segments[0].Start], []byte("\n")) + 1
		if ambiguous || selected.lines != nil || block.Parent() != doc {
			return importGraph{}, diagramGap("ambiguous_diagram", start-1, "Keep a single titled Go import diagram at the top level.")
		}
		if segments[len(segments)-1].Stop >= len(data) {
			return importGraph{}, diagramGap("unclosed_diagram", start-1, "Close the Go import diagram fence.")
		}
		pkg, cmd, ok := packageMapping(block.NextSibling(), data, legend)
		if !ok {
			return importGraph{}, diagramGap("unknown_mapping", start-1, "Use one unambiguous package and solid-arrow legend after the diagram.")
		}
		selected = diagram{lines: lines, start: start, public: pkg, command: cmd}
	}
	if selected.lines == nil {
		return importGraph{}, diagramGap("no_diagram", 0, "No supported Go imports diagram on this page.")
	}
	return selected.claims(page, exact)
}

// Include nested blocks in the ambiguity check without treating quoted
// examples as the authoritative diagram.
func mermaidBlocks(doc ast.Node, data []byte) []*ast.CodeBlock {
	var blocks []*ast.CodeBlock
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if block, ok := n.(*ast.CodeBlock); entering && ok && block.CodeBlockKind == ast.CodeBlockKindFenced {
			if language, _ := block.Language(data); language == "mermaid" {
				blocks = append(blocks, block)
			}
		}
		return ast.WalkContinue, nil
	})
	return blocks
}

func splitTitle(line string) (title, page string, qualified bool) {
	title, page, qualified = strings.Cut(line, titleMarker+" ")
	if !qualified {
		// Trimming the line leaves just the marker when the path is empty.
		title, qualified = strings.CutSuffix(line, titleMarker)
	}
	return title, page, qualified
}

func importTitle(lines []string) (*regexp.Regexp, bool) {
	var legend *regexp.Regexp
	titles := 0
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if !strings.HasPrefix(line, "accTitle:") {
			continue
		}
		titles++
		title, _, _ := splitTitle(line)
		switch title {
		case englishTitle:
			legend = englishLegend
		case portugueseTitle:
			legend = portugueseLegend
		}
	}
	return legend, titles > 1
}

func packageMapping(node ast.Node, data []byte, legend *regexp.Regexp) (string, string, bool) {
	var prose strings.Builder
	for ; node != nil; node = node.NextSibling() {
		paragraph, ok := node.(*ast.Paragraph)
		if !ok {
			break
		}
		for _, seg := range paragraph.Source() {
			prose.Write(seg.Bytes(data))
			prose.WriteByte(' ')
		}
	}
	text := strings.Join(strings.Fields(prose.String()), " ")
	literal := englishLiteral
	if legend == portugueseLegend {
		literal = portugueseLiteral
	}
	if rest, ok := strings.CutPrefix(text, literal); ok {
		return "", "", !conflictingLegend(rest)
	}
	parts := legend.FindStringSubmatch(text)
	if parts == nil || len(parts[1]) > 128 || len(parts[2]) > 128 {
		return "", "", false
	}
	// Adjacent paragraphs may explain the map, but cannot redefine it.
	return parts[1], parts[2], !conflictingLegend(text[len(parts[0]):])
}

func conflictingLegend(rest string) bool {
	if commandMapping.MatchString(rest) {
		return true
	}
	for _, prefix := range []string{
		"Package labels are relative to ", "Os rótulos dos pacotes são relativos ",
		"`pkg` stands for ", "`pkg` representa ",
		"Solid arrows represent ", "Setas sólidas representam ",
	} {
		if strings.Contains(rest, prefix) {
			return true
		}
	}
	return false
}

const nodeID = `[A-Za-z][A-Za-z0-9_]{0,63}`

var (
	nodePattern   = regexp.MustCompile(`^(` + nodeID + `)\((\[?)"([.]|[A-Za-z0-9_-][A-Za-z0-9_.-]*(?:/[A-Za-z0-9_-][A-Za-z0-9_.-]*)*)"(\]?)\)(?::{3}[A-Za-z0-9_-]+)?$`)
	arrowPattern  = regexp.MustCompile(`^(` + nodeID + `)[ \t]+-->[ \t]+(` + nodeID + `)$`)
	wiringPattern = regexp.MustCompile(`^` + nodeID + ` -\. "(opens|abre)" \.-> ` + nodeID + `$`)
)

func (d diagram) claims(page string, exact bool) (importGraph, *Gap) {
	header := strings.TrimSpace(d.lines[0])
	if header != "flowchart TB" && header != "flowchart LR" {
		return importGraph{}, diagramGap("unsupported_diagram", d.start, "Expected flowchart TB or flowchart LR for Go imports.")
	}
	g := importGraph{nodes: make(map[string]string), unresolved: make(map[string]bool)}
	var edges []claim
	declarations := 0
	for n, raw := range d.lines {
		line, pos := strings.TrimSpace(raw), d.start+n
		if n == 0 || g.annotation(line, pos, page) {
			continue
		}
		if len(line) > 512 {
			return importGraph{}, unsupported(pos)
		}
		if parts := nodePattern.FindStringSubmatch(line); parts != nil {
			declarations++
			if declarations > maxNodes {
				return importGraph{}, unsupported(pos)
			}
			if gap := d.addNode(&g, parts, pos); gap != nil {
				return importGraph{}, gap
			}
			continue
		}
		parts := arrowPattern.FindStringSubmatch(line)
		if parts == nil || len(edges) >= maxClaims {
			return importGraph{}, unsupported(pos)
		}
		edges = append(edges, claim{from: parts[1], to: parts[2], line: pos})
	}
	g.resolveClaims(edges)
	// An unresolved endpoint invalidates its own arrow. Other resolved
	// arrows still provide evidence in both ordinary and exact reviews.
	if !exact && len(edges) == 0 && len(g.gaps) == 0 {
		return importGraph{}, diagramGap("empty_diagram", d.start, "No solid direct import arrows to check.")
	}
	return g, nil
}

func (d diagram) addNode(g *importGraph, parts []string, line int) *Gap {
	id, openBracket, label, closeBracket := parts[1], parts[2], parts[3], parts[4]
	if label == "pkg" && d.command != "" && d.public == "" {
		return diagramGap("unknown_mapping", line, "Name the public package in the legend when a node uses the pkg label.")
	}
	dir := d.packageDir(label)
	if dir == "" || len(openBracket) != len(closeBracket) {
		return diagramGap("ambiguous_node", line, "Use unique node IDs and unambiguous package labels.")
	}
	if old, exists := g.nodes[id]; exists {
		// No arrow may use either interpretation of this ID.
		g.nodes[id] = ""
		g.unresolved[old], g.unresolved[dir] = true, true
		g.gaps = append(g.gaps, *diagramGap("ambiguous_node", line, "Declare each node ID only once."))
		return nil
	}
	g.nodes[id] = dir
	return nil
}

func (g *importGraph) annotation(line string, pos int, page string) bool {
	// Selection already required a single supported title. Its qualifier
	// describes this page and never selects a file to open.
	if strings.HasPrefix(line, "accTitle:") {
		if _, name, qualified := splitTitle(line); qualified && name != page {
			g.gaps = append(g.gaps, *diagramGap("title_page", pos, "Update the path in accTitle to match this page."))
		}
		return true
	}
	return line == "" || strings.HasPrefix(line, "accDescr:") || wiringPattern.MatchString(line) ||
		(strings.HasPrefix(line, "classDef ") && !strings.ContainsAny(line, ";<>"))
}

// Resolve after collecting declarations. Mermaid permits forward references.
func (g *importGraph) resolveClaims(edges []claim) {
	for _, edge := range edges {
		from, to := g.nodes[edge.from], g.nodes[edge.to]
		if from == "" || to == "" {
			g.gaps = append(g.gaps, *diagramGap("unknown_node", edge.line, "Declare both packages before relying on this arrow."))
			g.unresolved[from] = true
			continue
		}
		g.edges = append(g.edges, claim{from: from, to: to, line: edge.line})
	}
}

func unsupported(line int) *Gap {
	return diagramGap("unsupported_diagram", line, "The diagram exceeds the supported syntax or claim limit. Review the arrows manually.")
}

func (d diagram) packageDir(label string) string {
	// Only the literal legend omits a command path.
	if d.command == "" {
		if validPackage(label) {
			return label
		}
		return ""
	}
	switch {
	case strings.Contains(label, "."):
		return ""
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
