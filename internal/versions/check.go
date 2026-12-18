package versions

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

var (
	// number is a version as a scan sees it: three numeric parts.
	number = regexp.MustCompile(`v?\d+\.\d+\.\d+`)
	// majorSuffix is the last path segment of a v2+ Go module.
	majorSuffix = regexp.MustCompile(`^v\d+$`)
	// decisionRecord is a numbered ADR filename.
	decisionRecord = regexp.MustCompile(`^\d{4}-[^/]+\.md$`)
	// tagged matches a package/module asked for by a tag, range, or short version.
	tagged = regexp.MustCompile("([\\w./:-]+@(?:latest|next|[\\^~<>=][^\\s\"'`]*|v?\\d+(?:\\.\\d+)?))(?:[^\\w.]|$)")
	// runner matches package runners invoked without an exact 3-part version.
	runner = regexp.MustCompile(`(?:^|[\s;&|(])(?:npx|bunx|uvx|pnpm\s+dlx|yarn\s+dlx|pipx\s+run)((?:\s+-[\w-]+(?:=\S+)?)*)\s+([^\s-]\S*)`)
	// exact matches an exact 3-part version specifier on a runner argument.
	exact = regexp.MustCompile(`(?:@|==)v?\d+\.\d+\.\d+`)
)

// Disagreements reports every copy of a listed entry whose version or commit
// hash differs from the canonical first occurrence.
func Disagreements(listed []Listed) []Problem {
	var problems []Problem
	for _, l := range listed {
		if len(l.Written) < 2 {
			continue
		}
		first := l.Written[0]
		for _, w := range l.Written[1:] {
			if bare(w.Version) == bare(first.Version) && w.Commit == first.Commit {
				continue
			}
			problems = append(problems, Problem{
				File: w.File, Line: w.Line, Text: w.describe(),
				Why: fmt.Sprintf("%s is %s in %s:%d", l.Entry.Name, first.describe(), first.File, first.Line),
			})
		}
	}
	return problems
}

// Unlisted reports every 3-part version number in scope.Files that is neither
// listed by inventory nor covered by scope.Exceptions, every loose version
// reference (@latest, ranges, short versions, unpinned runners), any missing
// scope path, and any unused exception.
func Unlisted(fsys fs.FS, listed []Listed, scope Scope) ([]Problem, error) {
	written := map[string][]string{}
	for _, l := range listed {
		for _, w := range l.Written {
			key := place(w.File, w.Line)
			written[key] = append(written[key], w.Version)
		}
	}
	used := make([]bool, len(scope.Exceptions))
	var problems []Problem
	for _, target := range scope.Files {
		files, err := filesUnder(fsys, target)
		if err != nil {
			return nil, err
		}
		if len(files) == 0 {
			problems = append(problems, Problem{File: target, Why: "the check for unlisted versions reads this path, and it is gone or empty"})
		}
		for _, file := range files {
			if slices.Contains(scope.SkipFiles, file) {
				continue
			}
			lines, err := readLines(fsys, file)
			if err != nil {
				return nil, err
			}
			for i, line := range lines {
				problems = append(problems, lineProblems(file, i+1, line, written[place(file, i+1)], scope, used)...)
			}
		}
	}
	for i, e := range scope.Exceptions {
		if !used[i] {
			problems = append(problems, Problem{File: e.File, Text: e.Version, Why: "an exception that no longer matches anything"})
		}
	}
	return problems, nil
}

func lineProblems(file string, n int, line string, read []string, scope Scope, used []bool) []Problem {
	var problems []Problem
	for _, found := range numbers(line) {
		if isWritten(read, found.version) {
			continue
		}
		if e := exceptionFor(scope.Exceptions, file, found.version); e >= 0 {
			used[e] = true
			continue
		}
		problems = append(problems, Problem{File: file, Line: n, Text: found.word, Why: "a version that the inventory does not list"})
	}
	for _, ref := range loose(line) {
		problems = append(problems, Problem{File: file, Line: n, Text: ref, Why: "a reference with no exact version, so what it fetches can change without an edit"})
	}
	return problems
}

type citedPin struct {
	name  string
	named *regexp.Regexp
}

// Cited reports every line of the Markdown files under roots (excluding
// numbered decision records directly under records) that writes a pinned
// entry's exact version beside the entry's name.
func Cited(fsys fs.FS, listed []Listed, roots []string, records string) ([]Problem, error) {
	pins := buildCitedPins(listed)
	var files []string
	for _, root := range roots {
		found, err := filesUnder(fsys, root)
		if err != nil {
			return nil, err
		}
		files = append(files, found...)
	}
	var problems []Problem
	for _, file := range files {
		if !strings.HasSuffix(file, ".md") || (records != "" && path.Dir(file) == records && decisionRecord.MatchString(path.Base(file))) {
			continue
		}
		found, err := citedInFile(fsys, file, pins)
		if err != nil {
			return nil, err
		}
		problems = append(problems, found...)
	}
	return problems, nil
}

func buildCitedPins(listed []Listed) map[string][]citedPin {
	pins := map[string][]citedPin{}
	for _, l := range listed {
		names := namesOf(l.Entry)
		if len(names) == 0 {
			continue
		}
		named := regexp.MustCompile(`(?i)(?:^|[^A-Za-z0-9-])(?:` + strings.Join(names, "|") + `)(?:[^A-Za-z0-9-]|$|v?\d)`)
		for _, w := range l.Written {
			pins[bare(w.Version)] = append(pins[bare(w.Version)], citedPin{name: l.Entry.Name, named: named})
		}
	}
	return pins
}

func citedInFile(fsys fs.FS, file string, pins map[string][]citedPin) ([]Problem, error) {
	lines, err := readLines(fsys, file)
	if err != nil {
		return nil, err
	}
	var problems []Problem
	for i, line := range lines {
		for _, found := range numbers(line) {
			for _, p := range pins[bare(found.version)] {
				if p.named.MatchString(line) {
					problems = append(problems, Problem{File: file, Line: i + 1, Text: found.word, Why: "the version " + p.name + " is pinned at, which a page of the documentation never names"})
					break
				}
			}
		}
	}
	return problems, nil
}

func namesOf(e Entry) []string {
	var names []string
	if e.Name != "" {
		names = append(names, e.Name)
		if first, _, ok := strings.Cut(e.Name, " "); ok {
			names = append(names, first)
		}
	}
	if e.Package != "" {
		parts := strings.Split(e.Package, "/")
		last := parts[len(parts)-1]
		if len(parts) > 1 && majorSuffix.MatchString(last) {
			last = parts[len(parts)-2]
		}
		names = append(names, e.Package, last)
	}
	for i, n := range names {
		names[i] = regexp.QuoteMeta(n)
	}
	return names
}

func loose(line string) []string {
	var out []string
	for _, m := range tagged.FindAllStringSubmatch(line, -1) {
		out = append(out, m[1])
	}
	for _, m := range runner.FindAllStringSubmatch(line, -1) {
		if pkg := m[2]; !exact.MatchString(pkg) {
			out = append(out, strings.TrimSpace(m[0]))
		}
	}
	return out
}

type numbered struct {
	version string
	word    string
}

func numbers(line string) []numbered {
	var out []numbered
	for _, m := range number.FindAllStringIndex(line, -1) {
		start, end := m[0], m[1]
		if end+1 < len(line) && line[end] == '.' && isDigit(line[end+1]) {
			continue
		}
		if start >= 2 && line[start-1] == '.' && isDigit(line[start-2]) {
			continue
		}
		from, to := start, end
		for from > 0 && !endsWord(line[from-1]) {
			from--
		}
		for to < len(line) && !endsWord(line[to]) {
			to++
		}
		out = append(out, numbered{version: line[start:end], word: line[from:to]})
	}
	return out
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

func endsWord(b byte) bool {
	return strings.IndexByte(" \t\"'`<>(),;", b) >= 0
}

func isWritten(versions []string, found string) bool {
	for _, v := range versions {
		rest, ok := strings.CutPrefix(v, found)
		if ok && (rest == "" || rest[0] == '-') {
			return true
		}
	}
	return false
}

func exceptionFor(exceptions []Exception, file, found string) int {
	for i, e := range exceptions {
		if e.File == file && (e.Version == "" || e.Version == bare(found)) {
			return i
		}
	}
	return -1
}

func filesUnder(fsys fs.FS, target string) ([]string, error) {
	info, err := fs.Stat(fsys, target)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", target, err)
	}
	if !info.IsDir() {
		return []string{target}, nil
	}
	var files []string
	err = fs.WalkDir(fsys, target, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() {
			files = append(files, name)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", target, err)
	}
	sort.Strings(files)
	return files, nil
}

func readLines(fsys fs.FS, file string) ([]string, error) {
	data, err := fs.ReadFile(fsys, file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	if !utf8.Valid(data) {
		return nil, nil
	}
	return strings.Split(string(data), "\n"), nil
}

func place(file string, line int) string { return fmt.Sprintf("%s:%d", file, line) }

func bare(version string) string { return strings.TrimPrefix(version, "v") }

func (w Written) describe() string {
	if w.Commit == "" {
		return w.Version
	}
	return w.Version + " at " + w.Commit[:12]
}
