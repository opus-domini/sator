package check

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/opus-domini/sator/internal/safefs"
)

// The graph has its own limits. A module can be much larger than a diagram.
const (
	maxGraphImports  = 8192
	maxGraphPackages = 2048
	maxDepth         = 64
)

type inventory map[string]*source

// scanModule reads the union of production declarations across build variants.
// A failed tree walk cannot establish that a package or import disappeared.
func scanModule(ctx context.Context, root *os.Root, module string) (inventory, error) {
	budget := newReadBudget()
	packages := make(inventory)
	total := 0
	queue := []string{"."}
	for len(queue) > 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		dir := queue[0]
		queue = queue[1:]
		entries, gap := budget.list(root, dir)
		if gap != nil {
			return nil, fmt.Errorf("%q: %s", gap.Path, gap.Message)
		}
		src, gap := budget.readFiles(ctx, root, dir, module, entries)
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if gap != nil {
			return nil, fmt.Errorf("%q: %s", gap.Path, gap.Message)
		}
		if len(src.files) > 0 {
			if err := packages.add(dir, src, &total); err != nil {
				return nil, err
			}
		}
		for _, entry := range entries {
			if !entry.IsDir() || skipDirectory(entry.Name()) {
				continue
			}
			child := path.Join(dir, entry.Name())
			include, err := moduleDirectory(root, child)
			if err != nil {
				return nil, err
			}
			if include {
				queue = append(queue, child)
			}
		}
	}
	if len(packages) == 0 {
		return nil, errors.New("no production Go files in this module")
	}
	return packages, nil
}

func skipDirectory(name string) bool {
	return strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") ||
		name == "vendor" || name == "testdata" || name == "node_modules"
}

func moduleDirectory(root *os.Root, dir string) (bool, error) {
	if !utf8.ValidString(dir) || strings.Count(dir, "/") >= maxDepth {
		return false, fmt.Errorf("expected UTF-8 directory names at most %d levels deep", maxDepth)
	}
	marker := dir + "/go.mod"
	if err := safefs.RejectAncestorSymlinks(root, marker); err != nil {
		return false, fmt.Errorf("cannot safely inspect directory %q", dir)
	}
	info, err := root.Lstat(filepath.FromSlash(marker))
	if errors.Is(err, fs.ErrNotExist) {
		return true, nil
	}
	if err != nil || !info.Mode().IsRegular() {
		return false, fmt.Errorf("cannot safely identify module boundary %q", marker)
	}
	return false, nil
}

func (inv inventory) add(dir string, src *source, total *int) error {
	if !validPackage(dir) {
		return fmt.Errorf("unsupported package path %q", dir)
	}
	*total += len(src.imports)
	if len(inv) >= maxGraphPackages || *total > maxGraphImports {
		return fmt.Errorf("module exceeds %d packages or %d import pairs", maxGraphPackages, maxGraphImports)
	}
	for _, target := range slices.Sorted(maps.Keys(src.imports)) {
		if !validPackage(target) {
			at := src.imports[target]
			return fmt.Errorf("%q:%d: unsupported module import path", at.path, at.line)
		}
	}
	inv[dir] = src
	return nil
}

func (inv inventory) lookup(dir string) (*source, *Gap) {
	if src := inv[dir]; src != nil {
		return src, nil
	}
	return nil, &Gap{Code: "unavailable_package", Path: dir, Message: "No production source in the scanned module. Check the path and exclusions."}
}

// Different declarations of a pair contribute one physical location.
func (inv inventory) imports() []Import {
	var result []Import
	for _, from := range slices.Sorted(maps.Keys(inv)) {
		src := inv[from]
		for _, to := range slices.Sorted(maps.Keys(src.imports)) {
			at := src.imports[to]
			result = append(result, Import{From: from, To: to, Path: at.path, Line: at.line})
		}
	}
	return result
}

func (inv inventory) unresolved(edges []Import) []string {
	missing := make(map[string]bool)
	for _, edge := range edges {
		if inv[edge.To] == nil {
			missing[edge.To] = true
		}
	}
	if len(missing) == 0 {
		return []string{}
	}
	return slices.Sorted(maps.Keys(missing))
}

// scanPair reads only production declarations. A review that also needs
// diagrams keeps the roots open and evaluates each page against its inventory.
func scanPair(ctx context.Context, base, dir string) (inventory, inventory, string, error) {
	left, right, name, err := openPair(ctx, base, dir)
	if err != nil {
		return nil, nil, "", err
	}
	defer func() { _ = left.Close(); _ = right.Close() }()
	before, err := scanModule(ctx, left, name)
	if err != nil {
		return nil, nil, "", fmt.Errorf("base: %w", err)
	}
	after, err := scanModule(ctx, right, name)
	if err != nil {
		return nil, nil, "", fmt.Errorf("head: %w", err)
	}
	return before, after, name, nil
}

// Open both roots before scanning either tree. No VCS or build tools run.
func openPair(ctx context.Context, base, dir string) (*os.Root, *os.Root, string, error) {
	if strings.TrimSpace(base) == "" || strings.TrimSpace(dir) == "" {
		return nil, nil, "", errors.New("choose two module directories")
	}
	left, a, err := openModule(ctx, base)
	if err != nil {
		return nil, nil, "", fmt.Errorf("base: %w", err)
	}
	right, b, err := openModule(ctx, dir)
	if err != nil {
		_ = left.Close()
		return nil, nil, "", fmt.Errorf("head: %w", err)
	}
	l, le := left.Stat(".")
	r, re := right.Stat(".")
	switch {
	case le != nil || re != nil:
		err = errors.New("cannot identify module directories")
	case os.SameFile(l, r):
		err = errors.New("base and head name the same directory: choose distinct copies")
	case a.Module.Mod.Path != b.Module.Mod.Path:
		err = fmt.Errorf("different Go modules: base %q and head %q", a.Module.Mod.Path, b.Module.Mod.Path)
	default:
		return left, right, a.Module.Mod.Path, nil
	}
	_ = left.Close()
	_ = right.Close()
	return nil, nil, "", err
}
