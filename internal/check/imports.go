package check

import (
	"cmp"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/opus-domini/sator/internal/safefs"
)

const (
	maxSourceBytes = 32 << 20
	maxEntries     = 10000
)

// A preview prints this path unquoted in a shell command. Accept only the
// same portable spelling as a package selector, with a Markdown suffix.
func validatePage(page string) error {
	if page != "" && (!strings.HasSuffix(page, ".md") || !validPackage(page)) {
		return ErrInvalidPage
	}
	return nil
}

func readImportPage(root *os.Root, page string, exact bool) (importGraph, *Gap) {
	if err := safefs.RejectAncestorSymlinks(root, page); err != nil {
		gap := readGap(page, err)
		return importGraph{}, &gap
	}
	if gap := nestedModule(root, path.Dir(page)); gap != nil {
		return importGraph{}, gap
	}
	data, err := safefs.ReadRegularNoSymlink(root, page, maxFileBytes)
	if errors.Is(err, fs.ErrNotExist) {
		if page == overview {
			return importGraph{}, &Gap{Code: "no_overview", Path: page, Message: "No architecture overview to check."}
		}
		return importGraph{}, &Gap{Code: "no_page", Path: page, Message: "No import page at the selected path."}
	}
	if err != nil {
		gap := readGap(page, err)
		return importGraph{}, &gap
	}
	graph, gap := readDiagram(data, page, exact)
	if gap != nil {
		gap.Path = page
	}
	for i := range graph.gaps {
		graph.gaps[i].Path = page
	}
	return graph, gap
}

func checkImports(ctx context.Context, root *os.Root, module string, opts Options) Result {
	budget := newReadBudget()
	result, _ := evaluateImports(root, opts, func(dir string) (*source, *Gap) {
		if ctx.Err() != nil {
			return nil, nil
		}
		return budget.readPackage(ctx, root, dir, module)
	})
	return result
}

// A focused check loads only selected packages. A comparison uses its existing
// inventory so the page and the import changes refer to the same declarations.
func evaluateImports(root *os.Root, opts Options, load func(string) (*source, *Gap)) (Result, importGraph) {
	result := newResult(DirectImportID)
	result.Page = opts.Page
	result.Exact = slices.Clone(opts.Exact)
	slices.Sort(result.Exact)
	page := cmp.Or(opts.Page, overview)
	graph, gap := readImportPage(root, page, len(opts.Exact) != 0)
	if gap != nil {
		switch gap.Code {
		case "no_overview", "no_page", "no_diagram":
			return result.withGap(NoCoverage, *gap), graph
		default:
			return result.withGap(Incomplete, *gap), graph
		}
	}

	result.Gaps = append(result.Gaps, graph.gaps...)
	packages := make(map[string]*source)
	read := func(dir string) *source {
		if src, ok := packages[dir]; ok {
			return src
		}
		src, problem := load(dir)
		packages[dir] = src
		if problem != nil {
			result.Gaps = append(result.Gaps, *problem)
		}
		return src
	}
	for _, edge := range graph.edges {
		src := read(edge.from)
		if src == nil {
			continue
		}
		result.Checked++
		if _, ok := src.imports[edge.to]; !ok {
			result.Findings = append(result.Findings, Finding{
				kind: staleArrow,
				Path: page, Line: edge.line, From: edge.from, To: edge.to,
				Message: fmt.Sprintf("No direct import of %s in %s (%d non-test Go %s checked).", packageLabel(edge.to), packageLabel(edge.from), len(src.files), fileNoun(len(src.files))),
				Hint:    "Remove or correct the solid arrow if the dependency changed. Test imports do not count.",
			})
		}
	}
	result.checkExact(page, graph, read)
	switch {
	case len(result.Gaps) != 0:
		result.Status = Incomplete
	case len(result.Findings) != 0:
		result.Status = Findings
	}
	return result, graph
}

func packageLabel(dir string) string {
	if dir == "." {
		return "the module root"
	}
	return dir
}

func fileNoun(n int) string {
	if n == 1 {
		return "file"
	}
	return "files"
}

type readBudget struct {
	bytes   int64
	entries int
}

func newReadBudget() readBudget {
	return readBudget{bytes: maxSourceBytes, entries: maxEntries}
}

type location struct {
	path string
	line int
}

type source struct {
	files   map[string][sha256.Size]byte
	imports map[string]location
}

func (b *readBudget) readPackage(ctx context.Context, root *os.Root, dir, module string) (*source, *Gap) {
	if err := safefs.RejectAncestorSymlinks(root, dir+"/go.mod"); err != nil {
		return nil, &Gap{Code: "unsafe_package", Path: dir, Message: "Cannot safely open this package directory."}
	}
	if gap := nestedModule(root, dir); gap != nil {
		return nil, gap
	}
	entries, gap := b.list(root, dir)
	if gap != nil {
		return nil, gap
	}
	src, gap := b.readFiles(ctx, root, dir, module, entries)
	if src != nil && len(src.files) == 0 {
		return nil, &Gap{Code: "empty_package", Path: dir, Message: "No non-test Go files. Check the module-relative path."}
	}
	return src, gap
}

func (b *readBudget) readFiles(ctx context.Context, root *os.Root, dir, module string, entries []os.DirEntry) (*source, *Gap) {
	src := &source{files: make(map[string][sha256.Size]byte), imports: make(map[string]location)}
	for _, entry := range entries {
		if ctx.Err() != nil {
			return nil, nil // The caller returns the context error without partial results.
		}
		name := entry.Name()
		if entry.IsDir() || !productionFile(name) {
			continue
		}
		// JSON replaces invalid bytes with U+FFFD, which may name a different file.
		if !utf8.ValidString(name) {
			return nil, &Gap{Code: "invalid_filename", Path: dir, Message: "Rename the non-test Go file whose name is not valid UTF-8."}
		}
		file := path.Join(dir, name)
		data, err := safefs.ReadRegularNoSymlink(root, file, min(b.bytes, maxFileBytes))
		if err != nil {
			problem := readGap(file, err)
			return nil, &problem
		}
		b.bytes -= int64(len(data))
		if !src.collect(data, file, module) {
			return nil, &Gap{Code: "invalid_go", Path: file, Message: "Cannot parse Go source. Check this file before reviewing the package."}
		}
	}
	return src, nil
}

func productionFile(name string) bool {
	return strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") &&
		!strings.HasPrefix(name, "_") && !strings.HasPrefix(name, ".")
}

func (s *source) collect(data []byte, name, module string) bool {
	// Parse the whole file so a broken source cannot prove an import absent.
	positions := token.NewFileSet()
	file, err := parser.ParseFile(positions, "", data, parser.SkipObjectResolution)
	if err != nil {
		return false
	}
	prefix := module + "/"
	for _, spec := range file.Imports {
		literal, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return false
		}
		local := "."
		if literal != module {
			var ok bool
			local, ok = strings.CutPrefix(literal, prefix)
			if !ok {
				continue
			}
			if local == "." {
				return false
			}
		}
		if _, seen := s.imports[local]; !seen {
			// Diagnostics must locate the physical file even under //line directives.
			s.imports[local] = location{name, positions.PositionFor(spec.Path.Pos(), false).Line}
		}
	}
	// Compare the bytes that supplied the imports, without reopening the file.
	s.files[name] = sha256.Sum256(data)
	return true
}

// Call after rejecting symlinks in dir and its ancestors.
func nestedModule(root *os.Root, dir string) *Gap {
	for p := dir; p != "."; p = path.Dir(p) {
		name := p + "/go.mod"
		_, err := root.Lstat(filepath.FromSlash(name))
		if err == nil {
			return &Gap{Code: "nested_module", Path: name, Message: "This path belongs to a nested module. Check its root separately."}
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return &Gap{Code: "unknown_module", Path: name, Message: "Cannot determine the module for this path."}
		}
	}
	return nil
}

func (b *readBudget) list(root *os.Root, dir string) ([]os.DirEntry, *Gap) {
	exhausted := &Gap{Code: "limit", Path: dir, Message: "Directory entries exceed the module review limit."}
	d, err := root.Open(filepath.FromSlash(dir))
	if err != nil {
		return nil, &Gap{Code: "unavailable_package", Path: dir, Message: "Cannot open this package. Check the module-relative path."}
	}
	defer func() { _ = d.Close() }()
	// One extra entry distinguishes an exact fit from a partial directory.
	// Charge the listing even when this package cannot be evaluated.
	entries, err := d.ReadDir(b.entries + 1)
	b.entries -= len(entries)
	if b.entries < 0 {
		b.entries = 0
		return nil, exhausted
	}
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, &Gap{Code: "unavailable_package", Path: dir, Message: "Cannot list this package directory."}
	}
	slices.SortFunc(entries, func(a, b os.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	return entries, nil
}

func readGap(file string, err error) Gap {
	if errors.Is(err, safefs.ErrTooLarge) {
		return Gap{Code: "limit", Path: file, Message: "File exceeds the read budget. Review it manually."}
	}
	return Gap{Code: "unreadable", Path: file, Message: "Expected a readable, regular file without symlinks."}
}
