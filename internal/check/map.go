package check

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// ImportMap is a proposal for a team to review before copying the Markdown.
type ImportMap struct {
	Module   string   `json:"module"`
	Page     string   `json:"page,omitempty"`
	From     []string `json:"from"`
	Imports  []Import `json:"imports"`
	Markdown string   `json:"markdown"`
}

// Import locates the first occurrence of a distinct module import.
type Import struct {
	From string `json:"from"`
	To   string `json:"to"`
	Path string `json:"path"`
	Line int    `json:"line"`
}

var errMapSize = fmt.Errorf("map exceeds %d packages or %d arrows: select fewer sources", maxNodes, maxClaims)

// PreviewOptions names the sources and the destination printed for review.
type PreviewOptions struct {
	From       []string
	Page       string
	Portuguese bool
}

// Preview reads only the chosen sources. Never return a partial drawing:
// a missing edge could turn an unreadable package into an apparent leaf.
func Preview(ctx context.Context, dir string, opts PreviewOptions) (ImportMap, error) {
	if err := validatePage(opts.Page); err != nil {
		return ImportMap{}, err
	}
	if err := validatePackages(opts.From); err != nil {
		return ImportMap{}, err
	}
	root, mod, err := openModule(ctx, dir)
	if err != nil {
		return ImportMap{}, err
	}
	defer func() { _ = root.Close() }()

	m := ImportMap{Module: mod.Module.Mod.Path, Page: opts.Page, From: slices.Clone(opts.From), Imports: []Import{}}
	slices.Sort(m.From)
	budget := newReadBudget()
	for _, name := range m.From {
		src, gap := budget.readPackage(ctx, root, name, m.Module)
		if err := ctx.Err(); err != nil {
			return ImportMap{}, err
		}
		if gap != nil {
			return ImportMap{}, fmt.Errorf("inspect %q: %s", gap.Path, gap.Message)
		}
		if err := m.addImports(name, src); err != nil {
			return ImportMap{}, err
		}
	}
	m.Markdown, err = m.render(opts.Portuguese)
	if err != nil {
		return ImportMap{}, err
	}
	if err := ctx.Err(); err != nil {
		return ImportMap{}, err
	}
	return m, nil
}

func (m *ImportMap) addImports(name string, src *source) error {
	if len(src.imports) > maxClaims-len(m.Imports) {
		return errMapSize
	}
	for _, target := range slices.Sorted(maps.Keys(src.imports)) {
		loc := src.imports[target]
		if !validPackage(target) {
			return fmt.Errorf("%q:%d: cannot represent this import as a package path", loc.path, loc.line)
		}
		m.Imports = append(m.Imports, Import{From: name, To: target, Path: loc.path, Line: loc.line})
	}
	return nil
}

func (m ImportMap) render(portuguese bool) (string, error) {
	title, legend := englishTitle, englishLiteral
	description := "Arrows point to imported packages. Pill-shaped nodes mark selected sources."
	instruction := "Review from the module root with"
	if portuguese {
		title, legend = portugueseTitle, portugueseLiteral
		description = "As setas apontam para os pacotes importados. Os nós em formato de cápsula indicam as origens selecionadas."
		instruction = "Confira a partir da raiz do módulo com"
	}
	if m.Page != "" {
		title += titleMarker + " " + m.Page
	}

	// Number sources first. Short IDs keep long paths out of the arrow list.
	ids := make(map[string]int)
	for _, dir := range m.From {
		ids[dir] = len(ids) + 1
	}
	var targets []string
	for _, edge := range m.Imports {
		if ids[edge.To] != 0 {
			continue
		}
		if len(ids) == maxNodes {
			return "", errMapSize
		}
		ids[edge.To] = len(ids) + 1
		targets = append(targets, edge.To)
	}

	direction := "TB"
	if len(targets) >= 6 {
		// Stack destinations vertically to avoid shrinking long rows of paths.
		direction = "LR"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "```mermaid\nflowchart %s\n  %s\n  accDescr: %s\n", direction, title, description)
	for _, dir := range m.From {
		fmt.Fprintf(&b, "  P%d([\"%s\"]):::entry\n", ids[dir], dir)
	}
	for _, dir := range targets {
		fmt.Fprintf(&b, "  P%d(\"%s\"):::core\n", ids[dir], dir)
	}
	for _, edge := range m.Imports {
		fmt.Fprintf(&b, "  P%d --> P%d\n", ids[edge.From], ids[edge.To])
	}
	b.WriteString("  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px\n")
	b.WriteString("  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px\n")
	fmt.Fprintf(&b, "```\n\n%s\n\n%s `sator check", legend, instruction)
	if m.Page != "" {
		fmt.Fprintf(&b, " --page %s", m.Page)
	}
	for _, dir := range m.From {
		fmt.Fprintf(&b, " --exact %s", dir)
	}
	b.WriteString("`.\n")
	return b.String(), nil
}
