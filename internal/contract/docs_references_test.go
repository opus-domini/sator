package contract_test

import (
	"errors"
	"fmt"
	"html"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// Docs links follow the Docsify that docsifyPins names, as the portal loader
// configures it (relativePath: true, homepage README.md); the four root
// Markdown files follow GitHub's rendering.

const (
	portalURL     = "https://opus-domini.github.io/sator"
	claimsPage    = "docs/internals/architecture.md"
	claimsHeading = "Claims and their proofs"
)

// rootMarkdownFiles are the repository-root Markdown files that GitHub renders.
var rootMarkdownFiles = []string{"README.md", "CONTRIBUTING.md", "AGENTS.md", "SECURITY.md"}

var (
	githubRepoURLRe    = regexp.MustCompile(`^https://github\.com/opus-domini/sator/(?:blob|tree)/main(/[^?#]*)?(\?[^#]*)?(?:#(.*))?$`)
	githubLineAnchorRe = regexp.MustCompile(`^L\d+(?:-L\d+)?$`)
	citedTestRe        = regexp.MustCompile(`^(?:Test|Fuzz)[A-Z0-9_]\w*$`)
	testFuncRe         = regexp.MustCompile(`(?m)^func\s+((?:Test|Fuzz)\w*)\s*\(`)
	docsifyTitleConfRe = regexp.MustCompile(`(?:^|\s):[\w-]+`)
	atxHeadingRe       = regexp.MustCompile(`^ {0,3}(#{1,6})(?:\s(.*))?$`)
	setextUnderlineRe  = regexp.MustCompile(`^ {0,3}(?:=+|-+) *$`)
	blockStartRe       = regexp.MustCompile(`^(?:#{1,6}(?:\s|$)|\||>|[-*+]\s|\d{1,9}[.)]\s|<)`)
	referenceDefRe     = regexp.MustCompile(`(?m)^ {0,3}\[[^\]\n]+\]:`)
	htmlTagRe          = regexp.MustCompile(`<[A-Za-z][A-Za-z0-9-]*(?:\s[^<>]*)?/?>`)
	htmlURLAttrRe      = regexp.MustCompile(`(?i)(?:^|\s)(href|src|srcset)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'<>` + "`" + `]+))`)
	autolinkRe         = regexp.MustCompile(`<([A-Za-z][A-Za-z0-9+.-]{1,31}:[^\s<>]*)>`)
	bareURLRe          = regexp.MustCompile(`https?://[^\s<>]+`)
)

type refKind string

const (
	refLink     refKind = "link"
	refImage    refKind = "image"
	refHTMLHref refKind = "HTML href"
	refHTMLSrc  refKind = "HTML src"
	refURL      refKind = "URL"
)

type slugFlavor string

const (
	docsifySlugs slugFlavor = "Docsify"
	githubSlugs  slugFlavor = "GitHub"
)

// mdDoc is a scanned Markdown file. lines holds the text with fenced code and
// HTML comments blanked (inline code intact), so line numbers match the file.
type mdDoc struct {
	path     string
	lines    []string
	headings []mdHeading
	refs     []mdRef
	spans    []mdSpan
	problems []string
	ids      map[slugFlavor]map[string]bool
}

type mdHeading struct {
	line  int
	level int
	text  string // the inline Markdown after the '#' marks, as the file writes it
}

type mdRef struct {
	line  int
	kind  refKind
	dest  string
	title string
}

type mdSpan struct {
	line int
	text string
}

// refTarget is what a reference must resolve to. An empty file means an
// external link that the test does not follow.
type refTarget struct {
	file   string
	anchor string
	flavor slugFlavor
	dirOK  bool
}

type docsReferenceReport struct {
	problems   []string
	files      int
	links      int
	anchors    int
	citedTests int
}

type docsChecker struct {
	repo   fs.FS
	docs   map[string]*mdDoc
	tests  map[string][]string
	report docsReferenceReport
}

// TestDocsReferences checks sidebar sections, links, assets, anchors, cited
// tests and packages, and the architecture claims table against the repository.
func TestDocsReferences(t *testing.T) {
	root, err := os.OpenRoot(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("open repository root: %v", err)
	}
	defer func() { _ = root.Close() }()

	report, err := checkDocsReferences(root.FS())
	if err != nil {
		t.Fatal(err)
	}
	for _, msg := range report.problems {
		t.Error(msg)
	}
	t.Logf("checked %d Markdown files: %d links, images, and URLs; %d anchors; %d cited tests",
		report.files, report.links, report.anchors, report.citedTests)
	if report.links == 0 || report.anchors == 0 || report.citedTests == 0 {
		t.Errorf("vacuous run: %d links, %d anchors, %d cited tests checked", report.links, report.anchors, report.citedTests)
	}
}

// checkDocsReferences scans docs/**/*.md and the root Markdown files of the
// repository in repo and returns every reference it cannot resolve.
func checkDocsReferences(repo fs.FS) (docsReferenceReport, error) {
	c := &docsChecker{repo: repo, docs: map[string]*mdDoc{}}

	var docsFiles []string
	err := fs.WalkDir(repo, "docs", func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() && p == "docs/assets" {
			return fs.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(p, ".md") {
			docsFiles = append(docsFiles, p)
		}
		return nil
	})
	if err != nil {
		return c.report, fmt.Errorf("walk docs: %w", err)
	}
	if c.tests, err = collectTestDefinitions(repo); err != nil {
		return c.report, err
	}
	c.checkDocsifyPins()

	var scanned []*mdDoc
	for _, p := range docsFiles {
		doc, readErr := c.doc(p)
		if readErr != nil {
			return c.report, readErr
		}
		for _, h := range doc.headings {
			if r, found := docsifyUnported(h.text); found {
				c.problemf("%s:%d: the heading has %q, whose place in an anchor depends on Unicode tables that this check does not carry; write the heading without it so its id can be checked", p, h.line, r)
			}
		}
		anyRoute := p == "docs/_sidebar.md" || p == "docs/_404.md"
		for _, ref := range doc.refs {
			target, resolveErr := resolveDocsifyRef(strings.TrimPrefix(p, "docs/"), anyRoute, ref)
			c.verify(doc, ref, target, resolveErr)
		}
		scanned = append(scanned, doc)
	}
	for _, p := range rootMarkdownFiles {
		doc, readErr := c.doc(p)
		if errors.Is(readErr, fs.ErrNotExist) {
			c.problemf("%s: missing root Markdown file", p)
			continue
		}
		if readErr != nil {
			return c.report, readErr
		}
		for _, ref := range doc.refs {
			target, resolveErr := resolveGitHubRef(p, ref)
			c.verify(doc, ref, target, resolveErr)
		}
		scanned = append(scanned, doc)
	}
	c.report.files = len(scanned)

	for _, doc := range scanned {
		c.report.problems = append(c.report.problems, doc.problems...)
		c.checkCitedTests(doc)
	}
	c.checkClaimsTable()
	return c.report, nil
}

// checkSidebarSections enforces Sator's 4-group sidebar taxonomy and ADR marker.
func (c *docsChecker) checkSidebarSections(name, src string) {
	directories := map[string][]string{
		"Get started":              {"/getting-started"},
		"Stacks":                   {"/stacks"},
		"Guides":                   {"/guides"},
		"Reference & Inside Sator": {"/reference", "/internals", "/architecture"},
	}
	const decisions = "/internals/adr/"
	indexes := map[string]string{"/": "Get started", decisions: "Reference & Inside Sator"}
	sections := make(map[string]bool)
	entries := make(map[string]bool)
	var section string
	for i, line := range strings.Split(src, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if label, ok := strings.CutPrefix(line, "- "); ok {
			section = strings.TrimSpace(label)
			if len(directories[section]) == 0 {
				c.problemf("%s:%d: unknown sidebar section %q", name, i+1, section)
			} else if sections[section] {
				c.problemf("%s:%d: duplicate sidebar section %q", name, i+1, section)
			}
			sections[section] = true
			continue
		}
		links := extractMarkdownLinks(line)
		if section == "" || !strings.HasPrefix(line, "  - [") || len(links) != 1 {
			c.problemf("%s:%d: expected one page link nested under a sidebar section", name, i+1)
			continue
		}
		dest := links[0]
		if strings.HasSuffix(strings.TrimSpace(line), "<!-- adr -->") != (dest == decisions) {
			c.problemf("%s:%d: mark only the decision index with <!-- adr -->", name, i+1)
		}
		if entries[dest] {
			c.problemf("%s:%d: duplicate sidebar entry %s", name, i+1, dest)
		}
		entries[dest] = true
		if indexes[dest] == section {
			continue
		}
		allowed := directories[section]
		if !slices.Contains(allowed, path.Dir(dest)) || path.Clean(dest) != dest || path.Ext(dest) != ".md" {
			c.problemf("%s:%d: %q expects %s/<page>.md, got %s", name, i+1, section, strings.Join(allowed, " or "), dest)
		}
	}
	for title := range directories {
		if !sections[title] {
			c.problemf("%s: missing sidebar section %q", name, title)
		}
	}
	for dest := range indexes {
		if !entries[dest] {
			c.problemf("%s: missing sidebar entry %s", name, dest)
		}
	}
}

// portalLoader holds the Docsify version and the routing mode of the site.
const portalLoader = "docs/assets/faber/portal.js"

// docsifyPins are the loader settings that resolveDocsifyRef and
// docsifyHeadingIDs port. testdata/docsify.json holds the cases that Faber's
// portal check compiles with that Docsify, so the pin moves together with the
// file of the Faber release that moves the portal.
var docsifyPins = []string{"/docsify@5.1.0/", "relativePath: true"}

// checkDocsifyPins fails when the loader stops loading the Docsify version
// and routing mode this file ports.
func (c *docsChecker) checkDocsifyPins() {
	raw, err := fs.ReadFile(c.repo, portalLoader)
	if err != nil {
		c.problemf("%s: %v", portalLoader, err)
		return
	}
	for _, pin := range docsifyPins {
		if !strings.Contains(string(raw), pin) {
			c.problemf(portalLoader+": %q not found; TestDocsReferences ports the Docsify of docsifyPins with relativePath: true, so copy testdata/docsify.json from the Faber release that moved the portal, bring resolveDocsifyRef and docsifyHeadingIDs to its cases, then update docsifyPins", pin)
		}
	}
}

func (c *docsChecker) problemf(format string, args ...any) {
	c.report.problems = append(c.report.problems, fmt.Sprintf(format, args...))
}

// doc reads and scans a repository Markdown file once.
func (c *docsChecker) doc(p string) (*mdDoc, error) {
	if doc, ok := c.docs[p]; ok {
		return doc, nil
	}
	raw, err := fs.ReadFile(c.repo, p)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", p, err)
	}
	// Inspect the ADR marker before the Markdown scanner strips HTML comments.
	if p == "docs/_sidebar.md" {
		c.checkSidebarSections(p, string(raw))
	}
	doc := parseMarkdown(p, string(raw))
	c.docs[p] = doc
	return doc, nil
}

func (c *docsChecker) verify(doc *mdDoc, ref mdRef, target refTarget, resolveErr error) {
	where := fmt.Sprintf("%s:%d: %s %q", doc.path, ref.line, ref.kind, ref.dest)
	if resolveErr != nil {
		c.problemf("%s: %v", where, resolveErr)
		return
	}
	if target.file == "" {
		return
	}
	c.report.links++
	info, err := fs.Stat(c.repo, target.file)
	if err != nil {
		c.problemf("%s: target %s does not exist", where, target.file)
		return
	}
	if info.IsDir() && !target.dirOK {
		c.problemf("%s: target %s is a directory, not a page or file", where, target.file)
		return
	}
	if target.anchor == "" {
		return
	}
	c.report.anchors++
	if !strings.HasSuffix(target.file, ".md") {
		c.problemf("%s: anchor #%s points into %s, which is not a Markdown page", where, target.anchor, target.file)
		return
	}
	targetDoc, err := c.doc(target.file)
	if err != nil {
		c.problemf("%s: %v", where, err)
		return
	}
	if !targetDoc.headingIDs(target.flavor)[target.anchor] {
		c.problemf("%s: %s has no heading with %s id %q", where, target.file, target.flavor, target.anchor)
	}
}

// resolveDocsifyRef resolves a reference in docs/<pageRel> the way Docsify
// does with relativePath: true. Pages rendered on any route (_sidebar.md,
// _404.md) must not depend on the current route.
func resolveDocsifyRef(pageRel string, anyRoute bool, ref mdRef) (refTarget, error) {
	dest := ref.dest
	// Docsify treats any href containing ':' or '//' as absolute and leaves it uncompiled.
	if strings.Contains(dest, ":") || strings.Contains(dest, "//") {
		return resolveExternal(dest)
	}
	switch ref.kind {
	case refImage:
		if strings.ContainsAny(dest, "#?") || dest == "" {
			return refTarget{}, errors.New("image paths take no '#' or '?'")
		}
		if anyRoute {
			return refTarget{}, errors.New("images on a page rendered on any route resolve against the current route")
		}
		// Docsify joins the page directory and the image path, so a leading '/' is still page-relative.
		file, err := joinWithin(path.Dir(pageRel), strings.TrimLeft(dest, "/"))
		if err != nil {
			return refTarget{}, err
		}
		return refTarget{file: "docs/" + file}, nil
	case refHTMLSrc:
		if strings.HasPrefix(dest, "/") || strings.ContainsAny(dest, "#?") || dest == "" {
			return refTarget{}, errors.New("raw HTML paths resolve against docs/index.html; use a relative path with no '#' or '?' (a leading '/' breaks under the portal's /sator/ base path)")
		}
		file, err := joinWithin(".", dest)
		if err != nil {
			return refTarget{}, err
		}
		return refTarget{file: "docs/" + file}, nil
	case refHTMLHref:
		if !strings.HasPrefix(dest, "#/") {
			return refTarget{}, errors.New("Docsify does not compile raw HTML hrefs; use a Markdown link")
		}
		return resolveDocsifyRoute(dest[1:])
	case refLink:
		if docsifyTitleConfRe.MatchString(ref.title) {
			return refTarget{}, fmt.Errorf("link title %q carries Docsify options, which change routing", ref.title)
		}
	case refURL:
		return refTarget{}, errors.New("unexpected URL without a scheme")
	}

	route, anchor, err := splitDocsifyAnchor(dest)
	if err != nil {
		return refTarget{}, err
	}
	if route == "" {
		if anyRoute {
			return refTarget{}, errors.New("a same-page anchor on a page rendered on any route has no fixed target")
		}
		return refTarget{file: "docs/" + pageRel, anchor: anchor, flavor: docsifySlugs}, nil
	}
	if !strings.HasPrefix(route, "/") {
		if anyRoute {
			return refTarget{}, errors.New("relative links on a page rendered on any route resolve against the current route; start the path with /")
		}
		route = "/" + path.Dir(pageRel) + "/" + route
	}
	file, err := docsifyRouteFile(strings.TrimSuffix(route, ".md"))
	if err != nil {
		return refTarget{}, err
	}
	return refTarget{file: "docs/" + file, anchor: anchor, flavor: docsifySlugs}, nil
}

// resolveDocsifyRoute resolves "/<route>[?id=<anchor>]" from a portal hash.
func resolveDocsifyRoute(hashRoute string) (refTarget, error) {
	route, anchor, err := splitDocsifyAnchor(hashRoute)
	if err != nil {
		return refTarget{}, err
	}
	file, err := docsifyRouteFile(route)
	if err != nil {
		return refTarget{}, err
	}
	return refTarget{file: "docs/" + file, anchor: anchor, flavor: docsifySlugs}, nil
}

// splitDocsifyAnchor splits "path#anchor" or "path?id=anchor".
func splitDocsifyAnchor(dest string) (route, anchor string, err error) {
	i := strings.IndexAny(dest, "#?")
	if i < 0 {
		return dest, "", nil
	}
	route, anchor = dest[:i], dest[i+1:]
	if strings.ContainsAny(anchor, "#?") {
		return "", "", errors.New("more than one '#' or '?' in the link")
	}
	if dest[i] == '?' {
		if !strings.HasPrefix(anchor, "id=") || strings.Contains(anchor, "&") {
			return "", "", errors.New("Docsify links accept only ?id=<heading-id> as a query")
		}
		anchor = strings.TrimPrefix(anchor, "id=")
	}
	if anchor == "" {
		return "", "", errors.New("empty anchor")
	}
	return route, anchor, nil
}

// docsifyRouteFile maps an absolute route to the file Docsify fetches, relative
// to docs/: "/" and "<dir>/" load README.md, and a route without ".md" gets it.
func docsifyRouteFile(route string) (string, error) {
	trailing := strings.HasSuffix(route, "/")
	var segs []string
	for seg := range strings.SplitSeq(route, "/") {
		switch seg {
		case "", ".":
		case "..":
			if len(segs) == 0 {
				return "", errors.New("path escapes the docs root")
			}
			segs = segs[:len(segs)-1]
		default:
			segs = append(segs, seg)
		}
	}
	file := strings.Join(segs, "/")
	switch {
	case file == "" || trailing:
		return path.Join(file, "README.md"), nil
	case strings.HasSuffix(file, ".html"):
		return "", errors.New("Docsify renders an .html target as Markdown; link the .md page")
	case strings.HasSuffix(file, ".md"):
		return file, nil
	default:
		return file + ".md", nil
	}
}

// resolveGitHubRef resolves a reference in a root Markdown file as GitHub does:
// paths are relative to the file (a leading '/' means the repository root).
func resolveGitHubRef(fileRel string, ref mdRef) (refTarget, error) {
	dest := ref.dest
	if strings.Contains(dest, ":") || strings.HasPrefix(dest, "//") {
		return resolveExternal(dest)
	}
	p, anchor, hasAnchor := strings.Cut(dest, "#")
	if strings.Contains(p, "?") || strings.Contains(anchor, "#") || (hasAnchor && anchor == "") {
		return refTarget{}, errors.New("unsupported query or anchor form")
	}
	if p == "" {
		return refTarget{file: fileRel, anchor: anchor, flavor: githubSlugs}, nil
	}
	base := path.Dir(fileRel)
	if strings.HasPrefix(p, "/") {
		base, p = ".", strings.TrimLeft(p, "/")
	}
	file, err := joinWithin(base, p)
	if err != nil {
		return refTarget{}, err
	}
	return refTarget{file: file, anchor: anchor, flavor: githubSlugs, dirOK: true}, nil
}

// resolveExternal validates the two URL forms that point into this repository
// (the published portal and github.com/opus-domini/sator blob or tree on main),
// rejects other spellings of a portal URL, and ignores other http, https, and
// mailto links.
func resolveExternal(dest string) (refTarget, error) {
	if dest == portalURL || strings.HasPrefix(dest, portalURL+"/") {
		rest := strings.TrimPrefix(strings.TrimPrefix(dest, portalURL), "/")
		switch {
		case rest == "":
			return refTarget{file: "docs/README.md"}, nil
		case strings.HasPrefix(rest, "#/"):
			return resolveDocsifyRoute(rest[1:])
		case strings.ContainsAny(rest, "#?"):
			return refTarget{}, errors.New("portal URLs take the form " + portalURL + "/#/<route>[?id=<heading-id>]")
		}
		file, err := joinWithin(".", rest)
		if err != nil {
			return refTarget{}, err
		}
		return refTarget{file: "docs/" + file}, nil
	}
	if u, err := url.Parse(dest); err == nil && strings.EqualFold(u.Hostname(), "opus-domini.github.io") &&
		(u.Path == "/sator" || strings.HasPrefix(u.Path, "/sator/")) {
		return refTarget{}, errors.New("portal URLs take the form " + portalURL + "/#/<route>[?id=<heading-id>]")
	}
	if m := githubRepoURLRe.FindStringSubmatch(dest); m != nil {
		if m[2] != "" {
			return refTarget{}, errors.New("repository URLs take no query string")
		}
		p, err := url.PathUnescape(strings.TrimPrefix(m[1], "/"))
		if err != nil {
			return refTarget{}, fmt.Errorf("invalid escape in repository path: %w", err)
		}
		file, err := joinWithin(".", p)
		if err != nil {
			return refTarget{}, err
		}
		anchor := m[3]
		if anchor != "" && !strings.HasSuffix(file, ".md") {
			if !githubLineAnchorRe.MatchString(anchor) {
				return refTarget{}, errors.New("anchors on non-Markdown repository files must be line anchors such as #L10")
			}
			anchor = ""
		}
		return refTarget{file: file, anchor: anchor, flavor: githubSlugs, dirOK: true}, nil
	}
	lower := strings.ToLower(dest)
	if strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "mailto:") {
		return refTarget{}, nil
	}
	return refTarget{}, errors.New("unknown link form; use a docs path, an http(s) URL, or a mailto: address")
}

// joinWithin joins base and rel and rejects results outside the root.
func joinWithin(base, rel string) (string, error) {
	if strings.Contains(rel, "\\") {
		return "", errors.New("backslash in path")
	}
	joined := path.Join(base, rel)
	if joined == ".." || strings.HasPrefix(joined, "../") {
		return "", errors.New("path escapes its root")
	}
	return joined, nil
}

func (c *docsChecker) checkCitedTests(doc *mdDoc) {
	for _, span := range doc.spans {
		name := strings.TrimSpace(span.text)
		if !citedTestRe.MatchString(name) {
			continue
		}
		c.report.citedTests++
		if len(c.tests[name]) == 0 {
			c.problemf("%s:%d: `%s` names no Test or Fuzz function in a *_test.go file", doc.path, span.line, name)
		}
	}
}

// checkClaimsTable requires each test in a Claims and their proofs row to be
// defined in the package that row names, such as (`internal/scaffold`).
func (c *docsChecker) checkClaimsTable() {
	doc, rows, ok := c.sectionTable(claimsPage, claimsHeading)
	if !ok {
		return
	}
	col := -1
	for i, cell := range rows[0].cells {
		if strings.HasPrefix(cell, "Proof") {
			col = i
		}
	}
	if col < 0 {
		c.problemf("%s:%d: %q table has no Proof column", doc.path, rows[0].line, claimsHeading)
		return
	}
	for _, row := range rows[2:] {
		var tests, pkgs []string
		if col < len(row.cells) {
			for _, span := range tableCodeSpans(row.cells[col]) {
				switch {
				case citedTestRe.MatchString(span):
					tests = append(tests, span)
				case strings.Contains(span, "/"):
					pkgs = append(pkgs, span)
				}
			}
		}
		if len(tests) == 0 || len(pkgs) != 1 {
			c.problemf("%s:%d: a %q row must name one or more tests and exactly one package, such as `TestX` (`internal/pkg`)", doc.path, row.line, claimsHeading)
			continue
		}
		for _, name := range tests {
			dirs := c.tests[name]
			if !slices.Contains(dirs, pkgs[0]) {
				where := "no *_test.go file"
				if len(dirs) > 0 {
					where = strings.Join(dirs, ", ")
				}
				c.problemf("%s:%d: `%s` is cited for package %s but is defined in %s", doc.path, row.line, name, pkgs[0], where)
			}
		}
	}
}

type tableRow struct {
	line  int
	cells []string
}

// sectionTable returns the first table under the heading whose raw text is
// heading in the docs page p, including its header and delimiter rows.
func (c *docsChecker) sectionTable(p, heading string) (*mdDoc, []tableRow, bool) {
	doc, ok := c.docs[p]
	if !ok {
		c.problemf("%s: missing page", p)
		return nil, nil, false
	}
	start, end, level := -1, len(doc.lines), 0
	for _, h := range doc.headings {
		if start < 0 && h.text == heading {
			start, level = h.line, h.level
		} else if start >= 0 && h.level <= level {
			end = h.line - 1
			break
		}
	}
	if start < 0 {
		c.problemf("%s: no heading %q", p, heading)
		return nil, nil, false
	}
	var rows []tableRow
	for i := start; i < end; i++ {
		line := strings.TrimSpace(doc.lines[i])
		if strings.HasPrefix(line, "|") {
			rows = append(rows, tableRow{line: i + 1, cells: splitTableRow(line)})
		} else if len(rows) > 0 {
			break
		}
	}
	if len(rows) < 3 {
		c.problemf("%s:%d: no table with data rows under %q", p, start, heading)
		return nil, nil, false
	}
	return doc, rows, true
}

// splitTableRow splits a GFM table row on pipes outside code spans.
func splitTableRow(line string) []string {
	line = strings.TrimSuffix(strings.TrimPrefix(line, "|"), "|")
	var cells []string
	last := 0
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case '\\':
			i++
		case '`':
			n := runLength(line[i:], '`')
			if closeAt := closingBacktickRun(line, i+n, n); closeAt >= 0 {
				i = closeAt + n - 1
			} else {
				i += n - 1
			}
		case '|':
			cells = append(cells, strings.TrimSpace(line[last:i]))
			last = i + 1
		}
	}
	return append(cells, strings.TrimSpace(line[last:]))
}

// tableCodeSpans returns the contents of the code spans in one table cell.
func tableCodeSpans(cell string) []string {
	var spans []string
	for i := 0; i < len(cell); i++ {
		if cell[i] != '`' {
			continue
		}
		n := runLength(cell[i:], '`')
		closeAt := closingBacktickRun(cell, i+n, n)
		if closeAt < 0 {
			i += n - 1
			continue
		}
		spans = append(spans, codeSpanContent(cell[i+n:closeAt]))
		i = closeAt + n - 1
	}
	return spans
}

// collectTestDefinitions maps each Test*/Fuzz* function to the directories of
// the *_test.go files that declare it.
func collectTestDefinitions(repo fs.FS) (map[string][]string, error) {
	defs := map[string][]string{}
	err := fs.WalkDir(repo, ".", func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		name := d.Name()
		if d.IsDir() {
			if p != "." && (strings.HasPrefix(name, ".") || name == "testdata" || name == "bin" || name == "dist") {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, "_test.go") {
			return nil
		}
		raw, err := fs.ReadFile(repo, p)
		if err != nil {
			return err
		}
		for _, m := range testFuncRe.FindAllStringSubmatch(string(raw), -1) {
			defs[m[1]] = append(defs[m[1]], path.Dir(p))
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("collect test definitions: %w", err)
	}
	return defs, nil
}

// headingIDs returns the set of anchor ids the page's headings get.
func (doc *mdDoc) headingIDs(flavor slugFlavor) map[string]bool {
	if ids, ok := doc.ids[flavor]; ok {
		return ids
	}
	ids := map[string]bool{}
	var list []string
	if flavor == docsifySlugs {
		list = docsifyHeadingIDs(doc.headings)
	} else {
		list = githubHeadingIDs(doc.headings)
	}
	for _, id := range list {
		ids[id] = true
	}
	if doc.ids == nil {
		doc.ids = map[slugFlavor]map[string]bool{}
	}
	doc.ids[flavor] = ids
	return ids
}

// --- Markdown scanning -------------------------------------------------------

// parseMarkdown finds headings, links, images, raw HTML URLs, bare URLs, and
// code spans outside fenced code blocks (``` or ~~~, at any indentation, so
// fences inside list items count), HTML comments, and inline code.
func parseMarkdown(name, src string) *mdDoc {
	src = strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(src)
	written := strings.Split(src, "\n")
	src = strings.ReplaceAll(src, "\t", "    ")
	doc := &mdDoc{path: name}
	starts := []int{0}
	for i := range len(src) {
		if src[i] == '\n' {
			starts = append(starts, i+1)
		}
	}
	lineAt := func(off int) int {
		return sort.Search(len(starts), func(i int) bool { return starts[i] > off })
	}

	block := blankFencedCode(src)
	inline := blankInlineCodeAndComments(block, lineAt, doc)
	doc.lines = strings.Split(string(block), "\n")
	doc.scanHeadings(written)
	doc.scanRefs(inline, lineAt)
	return doc
}

func blankFencedCode(src string) []byte {
	out := []byte(src)
	var fenceChar byte
	fenceLen := 0
	off := 0
	for _, line := range strings.SplitAfter(src, "\n") {
		trimmed := strings.TrimLeft(strings.TrimRight(line, "\n"), " ")
		inFence := fenceLen > 0
		if !inFence {
			if n := runLength(trimmed, '`'); n >= 3 && !strings.Contains(trimmed[n:], "`") {
				fenceChar, fenceLen, inFence = '`', n, true
			} else if n := runLength(trimmed, '~'); n >= 3 {
				fenceChar, fenceLen, inFence = '~', n, true
			}
		} else if n := runLength(trimmed, fenceChar); n >= fenceLen && strings.TrimSpace(trimmed[n:]) == "" {
			fenceLen = 0
		}
		if inFence {
			blankBytes(out[off : off+len(line)])
		}
		off += len(line)
	}
	return out
}

// blankInlineCodeAndComments records code spans and blanks HTML comments in
// block. It returns a copy of block with the code spans blanked as well.
func blankInlineCodeAndComments(block []byte, lineAt func(int) int, doc *mdDoc) []byte {
	out := append([]byte(nil), block...)
	text := string(block)
	for i := 0; i < len(text); {
		switch {
		case text[i] == '\\' && i+1 < len(text) && isASCIIPunct(text[i+1]):
			i += 2
		case strings.HasPrefix(text[i:], "<!--"):
			stop := len(text)
			if end := strings.Index(text[i+4:], "-->"); end >= 0 {
				stop = i + 4 + end + 3
			}
			blankBytes(block[i:stop])
			blankBytes(out[i:stop])
			i = stop
		case text[i] == '`':
			n := runLength(text[i:], '`')
			closeAt := closingBacktickAcrossLines(text, i+n, n)
			if closeAt < 0 {
				i += n
				continue
			}
			doc.spans = append(doc.spans, mdSpan{line: lineAt(i), text: codeSpanContent(text[i+n : closeAt])})
			blankBytes(out[i : closeAt+n])
			i = closeAt + n
		default:
			i++
		}
	}
	return out
}

// closingBacktickAcrossLines finds the backtick run of exactly n that closes a
// code span; the span may continue onto following lines of the same paragraph.
func closingBacktickAcrossLines(s string, from, n int) int {
	lineStart := strings.LastIndexByte(s[:from], '\n') + 1
	for i := from; i < len(s); {
		switch s[i] {
		case '`':
			run := runLength(s[i:], '`')
			if run == n {
				return i
			}
			i += run
		case '\n':
			next := s[i+1:]
			if j := strings.IndexByte(next, '\n'); j >= 0 {
				next = next[:j]
			}
			cur := strings.TrimLeft(s[lineStart:i], " ")
			next = strings.TrimLeft(next, " ")
			if next == "" || strings.HasPrefix(cur, "#") || strings.HasPrefix(cur, "|") || blockStartRe.MatchString(next) {
				return -1
			}
			lineStart = i + 1
			i++
		default:
			i++
		}
	}
	return -1
}

// closingBacktickRun finds the backtick run of exactly n in a single line.
func closingBacktickRun(s string, from, n int) int {
	for i := from; i < len(s); {
		if s[i] != '`' {
			i++
			continue
		}
		run := runLength(s[i:], '`')
		if run == n {
			return i
		}
		i += run
	}
	return -1
}

// codeSpanContent applies CommonMark's code span normalization.
func codeSpanContent(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if strings.Trim(s, " ") != "" && strings.HasPrefix(s, " ") && strings.HasSuffix(s, " ") {
		s = s[1 : len(s)-1]
	}
	return s
}

// scanHeadings collects ATX headings and rejects setext headings, whose ids
// the checker does not compute. A line is a heading by what is left of it
// outside code and comments, and the text of the heading is what the file
// writes in that line, with its tabs and its comments: Docsify makes the id
// from that text.
func (doc *mdDoc) scanHeadings(written []string) {
	prev := ""
	for i, line := range doc.lines {
		if m := atxHeadingRe.FindStringSubmatch(line); m != nil {
			if m = atxHeadingRe.FindStringSubmatch(written[i]); m == nil {
				prev = line
				continue
			}
			text := strings.TrimFunc(m[2], jsIsSpace)
			if strings.HasSuffix(text, "#") {
				if trimmed := strings.TrimRight(text, "#"); trimmed == "" || strings.HasSuffix(trimmed, " ") {
					text = strings.TrimFunc(trimmed, jsIsSpace)
				}
			}
			doc.headings = append(doc.headings, mdHeading{line: i + 1, level: len(m[1]), text: text})
		} else if setextUnderlineRe.MatchString(line) && strings.TrimSpace(prev) != "" &&
			!strings.HasPrefix(prev, " ") && !blockStartRe.MatchString(prev) && !setextUnderlineRe.MatchString(prev) {
			doc.problems = append(doc.problems, fmt.Sprintf("%s:%d: setext heading underline; write the heading as '## %s' so its id can be checked", doc.path, i+1, strings.TrimSpace(prev)))
		}
		prev = line
	}
}

// scanRefs finds references in text, which has code and comments blanked.
// Inline links come first so that a <destination> is not read as an HTML tag.
func (doc *mdDoc) scanRefs(text []byte, lineAt func(int) int) {
	add := func(off int, kind refKind, dest, title string) {
		doc.refs = append(doc.refs, mdRef{line: lineAt(off), kind: kind, dest: dest, title: title})
	}
	for _, m := range referenceDefRe.FindAllIndex(text, -1) {
		doc.problems = append(doc.problems, fmt.Sprintf("%s:%d: reference-style link definition; use an inline [text](target) link", doc.path, lineAt(m[0])))
	}

	s := string(text)
	skip := map[int]int{}
	for i := 0; i < len(s); i++ {
		if end, ok := skip[i]; ok {
			i = end - 1
			continue
		}
		switch s[i] {
		case '\\':
			i++
		case '[':
			link, state := parseInlineLink(s, i)
			if state == linkMalformed {
				doc.problems = append(doc.problems, fmt.Sprintf("%s:%d: malformed inline link; wrap a destination with spaces in <>", doc.path, lineAt(i)))
			}
			if state != linkOK {
				continue
			}
			kind := refLink
			if i > 0 && s[i-1] == '!' && (i < 2 || s[i-2] != '\\') {
				kind = refImage
			}
			add(i, kind, link.dest, link.title)
			skip[link.destStart] = link.end
			blankBytes(text[link.destStart:link.end])
		}
	}

	for _, m := range htmlTagRe.FindAllIndex(text, -1) {
		for _, attr := range htmlURLAttrRe.FindAllSubmatch(text[m[0]:m[1]], -1) {
			value := html.UnescapeString(string(attr[2]) + string(attr[3]) + string(attr[4]))
			switch strings.ToLower(string(attr[1])) {
			case "href":
				add(m[0], refHTMLHref, value, "")
			case "src":
				add(m[0], refHTMLSrc, value, "")
			default: // srcset: "url [descriptor], url [descriptor]"
				for candidate := range strings.SplitSeq(value, ",") {
					if fields := strings.Fields(candidate); len(fields) > 0 {
						add(m[0], refHTMLSrc, fields[0], "")
					}
				}
			}
		}
		blankBytes(text[m[0]:m[1]])
	}
	for _, m := range autolinkRe.FindAllSubmatchIndex(text, -1) {
		add(m[0], refURL, string(text[m[2]:m[3]]), "")
		blankBytes(text[m[0]:m[1]])
	}
	for _, m := range bareURLRe.FindAllIndex(text, -1) {
		add(m[0], refURL, trimURLPunctuation(string(text[m[0]:m[1]])), "")
	}
	sort.SliceStable(doc.refs, func(a, b int) bool { return doc.refs[a].line < doc.refs[b].line })
}

// trimURLPunctuation drops the trailing characters GFM excludes from a bare URL.
func trimURLPunctuation(u string) string {
	for u != "" {
		last := u[len(u)-1]
		switch {
		case strings.IndexByte("?!.,:*_~'\"", last) >= 0:
			u = u[:len(u)-1]
		case last == ')' && strings.Count(u, "(") < strings.Count(u, ")"):
			u = u[:len(u)-1]
		default:
			return u
		}
	}
	return u
}

type linkState int

const (
	linkNone linkState = iota
	linkMalformed
	linkOK
)

type inlineLink struct {
	label, dest, title string
	destStart, end     int // destStart indexes '(' and end is just past ')'
}

// parseInlineLink parses [label](destination "title") with s[open] == '['.
func parseInlineLink(s string, open int) (inlineLink, linkState) {
	closeAt := matchingBracket(s, open)
	if closeAt < 0 || closeAt+1 >= len(s) || s[closeAt+1] != '(' {
		return inlineLink{}, linkNone
	}
	i := skipLinkSpace(s, closeAt+2)
	var dest string
	if i < len(s) && s[i] == '<' {
		j := strings.IndexAny(s[i+1:], ">\n")
		if j < 0 || s[i+1+j] != '>' {
			return inlineLink{}, linkMalformed
		}
		dest, i = s[i+1:i+1+j], i+j+2
	} else {
		start, depth := i, 0
	scan:
		for ; i < len(s); i++ {
			switch c := s[i]; {
			case c == '\\' && i+1 < len(s) && isASCIIPunct(s[i+1]):
				i++
			case c == '(':
				depth++
			case c == ')':
				if depth == 0 {
					break scan
				}
				depth--
			case c <= ' ':
				break scan
			}
		}
		dest = s[start:i]
	}
	j := skipLinkSpace(s, i)
	title := ""
	if j > i && j < len(s) && strings.IndexByte(`"'(`, s[j]) >= 0 {
		closer := s[j]
		if closer == '(' {
			closer = ')'
		}
		k := strings.IndexByte(s[j+1:], closer)
		if k < 0 {
			return inlineLink{}, linkMalformed
		}
		title = s[j+1 : j+1+k]
		j = skipLinkSpace(s, j+k+2)
	}
	if j >= len(s) || s[j] != ')' {
		return inlineLink{}, linkMalformed
	}
	return inlineLink{label: s[open+1 : closeAt], dest: unescapeMarkdown(dest), title: title, destStart: closeAt + 1, end: j + 1}, linkOK
}

// matchingBracket returns the index of the ']' that closes s[open], skipping
// escapes and code spans and stopping at a blank line.
func matchingBracket(s string, open int) int {
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '`':
			n := runLength(s[i:], '`')
			if closeAt := closingBacktickRun(s[:lineEnd(s, i)], i+n, n); closeAt >= 0 {
				i = closeAt + n - 1
			} else {
				i += n - 1
			}
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return i
			}
		case '\n':
			if strings.TrimSpace(s[i+1:lineEnd(s, i+1)]) == "" {
				return -1
			}
		}
	}
	return -1
}

func lineEnd(s string, from int) int {
	if j := strings.IndexByte(s[from:], '\n'); j >= 0 {
		return from + j
	}
	return len(s)
}

// skipLinkSpace skips spaces and at most one line break.
func skipLinkSpace(s string, i int) int {
	newline := false
	for i < len(s) && (s[i] == ' ' || (s[i] == '\n' && !newline)) {
		newline = newline || s[i] == '\n'
		i++
	}
	return i
}

func unescapeMarkdown(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) && isASCIIPunct(s[i+1]) {
			i++
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func runLength(s string, c byte) int {
	n := 0
	for n < len(s) && s[n] == c {
		n++
	}
	return n
}

func blankBytes(b []byte) {
	for i := range b {
		if b[i] != '\n' {
			b[i] = ' '
		}
	}
}

func isASCIIPunct(c byte) bool {
	return strings.IndexByte("!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~", c) >= 0
}

// --- Heading ids -------------------------------------------------------------

var (
	inlineHTMLRe     = regexp.MustCompile("^(?:<!--[\\s\\S]*?-->|</[a-zA-Z][\\w:-]*\\s*>|<[a-zA-Z][\\w-]*(?:\\s+[a-zA-Z:_][\\w.:-]*(?:\\s*=\\s*\"[^\"]*\"|\\s*=\\s*'[^']*'|\\s*=\\s*[^\\s\"'=<>`]+)?)*?\\s*/?>)")
	inlineAutolinkRe = regexp.MustCompile(`^<([a-zA-Z][a-zA-Z0-9+.-]{1,31}:[^\s\x00-\x1f<>]*)>`)
	htmlEntityRe     = regexp.MustCompile(`^&#?\w+;`)
	stripTagsRe      = regexp.MustCompile(`<[^>]+>`)
	docsifyConfigRe  = regexp.MustCompile(`(?:^|\s):([\w-]+:?)=?([\w%-]+)?`)
	inlineLinkRe     = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
)

// docsifyHeadingIDs ports the heading renderer of Docsify: the id comes from
// the heading as the file writes it, marks included, unless the heading names
// one with an ":id=value" option, and slugify derives it with a per-page
// counter.
func docsifyHeadingIDs(headings []mdHeading) []string {
	seen := map[string]int{}
	ids := make([]string, len(headings))
	for i, h := range headings {
		source, ok := docsifyHeadingSource(h.text)
		if !ok {
			continue // slugify returns "" for what is no string, without counting
		}
		ids[i] = docsifySlugify(source, seen)
	}
	return ids
}

// docsifyHeadingSource is the text that the heading renderer gives slugify.
// Docsify looks for ":id" options in the HTML that marked renders, as
// getAndRemoveConfig does: one value, even when repeated, is the text. ok is
// false when the options leave no single value, which is an ":id" without a
// value or two values that differ.
func docsifyHeadingSource(text string) (string, bool) {
	const (
		unset = iota
		value
		none
	)
	state, id := unset, ""
	rendered := renderInlineHTML(text)
	for _, m := range docsifyConfigRe.FindAllStringSubmatchIndex(rendered, -1) {
		if rendered[m[2]:m[3]] != "id" {
			continue
		}
		switch {
		case m[4] < 0:
			state = none
		case state == unset:
			state, id = value, rendered[m[4]:m[5]]
		case state != value || rendered[m[4]:m[5]] != id:
			state = none
		}
	}
	switch state {
	case value:
		return id, true
	case none:
		return "", false
	}
	return text, true
}

// docsifyUnported returns the first character of a heading that keeps
// docsifySlugify from giving its id. Docsify normalizes the text and removes
// emoji by Unicode tables that this check does not carry, so the port answers
// for ASCII, for the Latin letters with their accents and for the punctuation
// that Docsify removes.
func docsifyUnported(text string) (rune, bool) {
	for _, r := range text {
		if r > unicode.MaxASCII && !docsifyPunct(r) && (r < 0x00C0 || r > 0x024F || r == '×' || r == '÷') {
			return r, true
		}
	}
	return 0, false
}

// docsifySlugify ports slugify from Docsify, including its duplicate counter:
// a repeated slug gets -1, -2, ..., and the suffixed slug is not itself
// recorded. A link keeps its label, a tag goes away, each space becomes a
// hyphen and a run of hyphens stays as it is.
func docsifySlugify(s string, seen map[string]int) string {
	s = strings.TrimFunc(s, jsIsSpace)
	s = inlineLinkRe.ReplaceAllString(s, "$1")
	s = strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}, s)
	s = stripTagsRe.ReplaceAllString(s, "")
	s = strings.Map(func(r rune) rune {
		switch {
		case docsifyPunct(r):
			return -1
		case jsIsSpace(r):
			return '-'
		}
		return r
	}, s)
	if s != "" && s[0] >= '0' && s[0] <= '9' {
		s = "_" + s
	}
	count, ok := seen[s]
	if ok {
		count++
	}
	seen[s] = count
	if count > 0 {
		return s + "-" + strconv.Itoa(count)
	}
	return s
}

// docsifyPunct is Docsify's /[\u2000-\u206F\u2E00-\u2E7F\\'!"#$%&()*+,./:;<=>?@[\]^`{|}~]/.
func docsifyPunct(r rune) bool {
	return (r >= 0x2000 && r <= 0x206F) || (r >= 0x2E00 && r <= 0x2E7F) ||
		(r < unicode.MaxASCII && strings.ContainsRune("\\'!\"#$%&()*+,./:;<=>?@[]^`{|}~", r))
}

// jsIsSpace matches JavaScript's \s.
func jsIsSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0x00A0, 0x1680, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000, 0xFEFF:
		return true
	}
	return r >= 0x2000 && r <= 0x200A
}

// githubHeadingIDs approximates GitHub's heading anchors: the heading's plain
// text, lowercased, without characters other than letters, marks, numbers,
// '_', '-', and spaces, with spaces turned into '-'; repeats get -1, -2.
func githubHeadingIDs(headings []mdHeading) []string {
	seen := map[string]bool{}
	ids := make([]string, len(headings))
	for i, h := range headings {
		plain := html.UnescapeString(stripTagsRe.ReplaceAllString(renderInlineHTML(h.text), ""))
		base := strings.Map(func(r rune) rune {
			switch {
			case r == ' ':
				return '-'
			case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.Is(unicode.M, r):
				return r
			}
			return -1
		}, strings.ToLower(strings.TrimSpace(plain)))
		id := base
		for n := 1; seen[id]; n++ {
			id = base + "-" + strconv.Itoa(n)
		}
		seen[id] = true
		ids[i] = id
	}
	return ids
}

// renderInlineHTML renders heading text the way marked, which Docsify
// bundles, does, to the extent that changes GitHub's slug or the options that
// Docsify reads in a heading: code spans and
// text are HTML-escaped, raw HTML passes through, links keep their rendered
// label, images and '_' emphasis delimiters vanish. '*' emphasis is left as
// text because GitHub's slug and the options Docsify reads do not depend on it.
func renderInlineHTML(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '\\' && i+1 < len(s) && isASCIIPunct(s[i+1]):
			b.WriteString(escapeHTML(s[i+1:i+2], false))
			i += 2
		case c == '`':
			n := runLength(s[i:], '`')
			closeAt := closingBacktickRun(s, i+n, n)
			if closeAt < 0 {
				b.WriteString(s[i : i+n])
				i += n
				continue
			}
			writeTag(&b, "code", escapeHTML(codeSpanContent(s[i+n:closeAt]), true))
			i = closeAt + n
		case c == '<' && inlineHTMLRe.MatchString(s[i:]):
			m := inlineHTMLRe.FindString(s[i:])
			b.WriteString(m)
			i += len(m)
		case c == '<' && inlineAutolinkRe.MatchString(s[i:]):
			m := inlineAutolinkRe.FindStringSubmatch(s[i:])
			writeTag(&b, "a", escapeHTML(m[1], false))
			i += len(m[0])
		case c == '!' && i+1 < len(s) && s[i+1] == '[':
			if link, state := parseInlineLink(s, i+1); state == linkOK {
				b.WriteString("<img>")
				i = link.end
			} else {
				b.WriteByte('!')
				i++
			}
		case c == '[':
			if link, state := parseInlineLink(s, i); state == linkOK {
				writeTag(&b, "a", renderInlineHTML(link.label))
				i = link.end
			} else {
				b.WriteByte('[')
				i++
			}
		case c == '_':
			if inner, end, ok := underscoreEmphasis(s, i); ok {
				writeTag(&b, "em", renderInlineHTML(inner))
				i = end
			} else {
				b.WriteByte('_')
				i++
			}
		case c == '&' && htmlEntityRe.MatchString(s[i:]):
			b.WriteByte('&') // marked keeps an '&' that already starts an entity
			i++
		default:
			b.WriteString(escapeHTML(s[i:i+1], true))
			i++
		}
	}
	return b.String()
}

// underscoreEmphasis matches _x_, __x__, or ___x___ that may open at s[i]:
// no letter or digit outside either delimiter run and no space inside them.
func underscoreEmphasis(s string, i int) (string, int, bool) {
	n := runLength(s[i:], '_')
	if n > 3 || (i > 0 && isAlnumByte(s[i-1])) || i+n >= len(s) || s[i+n] == ' ' {
		return "", 0, false
	}
	for j := i + n; j < len(s); j++ {
		if s[j] != '_' {
			continue
		}
		run := runLength(s[j:], '_')
		if run == n && s[j-1] != ' ' && (j+run == len(s) || !isAlnumByte(s[j+run])) {
			return s[i+n : j], j + run, true
		}
		j += run - 1
	}
	return "", 0, false
}

func isAlnumByte(c byte) bool {
	return c >= 0x80 || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// writeTag writes inner wrapped in an HTML element with no attributes.
func writeTag(b *strings.Builder, tag, inner string) {
	b.WriteString("<")
	b.WriteString(tag)
	b.WriteString(">")
	b.WriteString(inner)
	b.WriteString("</")
	b.WriteString(tag)
	b.WriteString(">")
}

// escapeHTML ports marked's escape(): it encodes & < > " ', except that with
// encode false an '&' that already starts an entity such as &amp; is kept.
func escapeHTML(s string, encode bool) string {
	var b strings.Builder
	for i := range len(s) {
		switch c := s[i]; c {
		case '&':
			if !encode && htmlEntityRe.MatchString(s[i:]) {
				b.WriteByte('&')
			} else {
				b.WriteString("&amp;")
			}
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&#39;")
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}
