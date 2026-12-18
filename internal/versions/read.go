package versions

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strings"

	"golang.org/x/mod/modfile"
)

var (
	// versionAt reads the version starting right after a Place.Before anchor.
	versionAt = regexp.MustCompile(`^v?\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]*[0-9A-Za-z])?`)
	// usesLine matches a workflow step or job referencing a GitHub Action.
	usesLine = regexp.MustCompile(`^\s*(?:-\s+)?uses:\s*(\S+)(.*)$`)
	// pinnedAction matches an action pinned by a 40-char lowercase commit SHA.
	pinnedAction = regexp.MustCompile(`^([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)(?:/[^@\s]+)?@([0-9a-f]{40})$`)
	// versionComment matches the exact release tag comment beside an action SHA.
	versionComment = regexp.MustCompile(`^\s+#\s+(v\d+\.\d+\.\d+)\s*$`)
)

// Read loads every entry in inventory from fsys, expanding go.mod requirements
// and GitHub Actions workflow pins into individual Listed entries.
func Read(fsys fs.FS, inventory []Entry) ([]Listed, error) {
	var out []Listed
	for _, e := range inventory {
		shapes := 0
		for _, has := range []bool{len(e.Places) > 0, e.Modules != "", len(e.Workflows) > 0, e.Floats != ""} {
			if has {
				shapes++
			}
		}
		if shapes != 1 {
			return nil, fmt.Errorf("inventory: %s must have places, a go.mod, workflows or a reason to float, and only one of them", e.Name)
		}
		var (
			read []Listed
			err  error
		)
		switch {
		case e.Floats != "":
			read = []Listed{{Entry: e}}
		case e.Modules != "":
			read, err = readModules(fsys, e)
		case len(e.Workflows) > 0:
			read, err = readWorkflows(fsys, e)
		default:
			read, err = readPlaces(fsys, e)
		}
		if err != nil {
			return nil, err
		}
		out = append(out, read...)
	}
	return out, nil
}

func readPlaces(fsys fs.FS, e Entry) ([]Listed, error) {
	l := Listed{Entry: e}
	for _, p := range e.Places {
		data, err := fs.ReadFile(fsys, p.File)
		if err != nil {
			return nil, fmt.Errorf("%s: the version of %s is written here and the file cannot be read: %w", p.File, e.Name, err)
		}
		if p.Lockfile {
			entries, lockErr := readLockfilePin(p.File, data, e.Package)
			if lockErr != nil {
				return nil, lockErr
			}
			l.Written = append(l.Written, entries...)
			continue
		}
		text := string(data)
		switch strings.Count(text, p.Before) {
		case 0:
			return nil, fmt.Errorf("%s: the version of %s comes after %q, and the file no longer has that text", p.File, e.Name, p.Before)
		case 1:
		default:
			return nil, fmt.Errorf("%s: the version of %s comes after %q, and the file has that text more than once", p.File, e.Name, p.Before)
		}
		start := strings.Index(text, p.Before) + len(p.Before)
		line := 1 + strings.Count(text[:start], "\n")
		version := versionAt.FindString(text[start:])
		if version == "" {
			return nil, fmt.Errorf("%s:%d: no version of %s comes after %q", p.File, line, e.Name, p.Before)
		}
		l.Written = append(l.Written, Written{File: p.File, Line: line, Version: version})
	}
	return []Listed{l}, nil
}

func readLockfilePin(file string, data []byte, pkg string) ([]Written, error) {
	var lock struct {
		Packages map[string]struct {
			Version         string            `json:"version"`
			DevDependencies map[string]string `json:"devDependencies"`
		} `json:"packages"`
	}
	if err := json.Unmarshal(data, &lock); err != nil {
		return nil, fmt.Errorf("%s: parse lockfile JSON: %w", file, err)
	}
	rootVer := lock.Packages[""].DevDependencies[pkg]
	if !versionAt.MatchString(rootVer) {
		return nil, fmt.Errorf("%s: missing exact packages[\"\"].devDependencies[%q]", file, pkg)
	}
	modKey := "node_modules/" + pkg
	modVer := lock.Packages[modKey].Version
	if !versionAt.MatchString(modVer) {
		return nil, fmt.Errorf("%s: missing exact packages[%q].version", file, modKey)
	}
	text := string(data)
	return []Written{
		{File: file, Line: findLineContaining(text, `"`+pkg+`": "`+rootVer+`"`), Version: rootVer},
		{File: file, Line: findLineContaining(text, `"`+modKey+`"`), Version: modVer},
	}, nil
}

func findLineContaining(text, needle string) int {
	idx := strings.Index(text, needle)
	if idx < 0 {
		return 1
	}
	return 1 + strings.Count(text[:idx], "\n")
}

func readModules(fsys fs.FS, e Entry) ([]Listed, error) {
	data, err := fs.ReadFile(fsys, e.Modules)
	if err != nil {
		return nil, fmt.Errorf("%s: the modules are written here and the file cannot be read: %w", e.Modules, err)
	}
	mod, err := modfile.Parse(e.Modules, data, nil)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", e.Modules, err)
	}
	var out []Listed
	for _, r := range mod.Require {
		out = append(out, Listed{
			Entry:   Entry{Name: r.Mod.Path, Kind: GoModule, Package: r.Mod.Path},
			Written: []Written{{File: e.Modules, Line: r.Syntax.Start.Line, Version: r.Mod.Version}},
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Entry.Name < out[j].Entry.Name })
	return out, nil
}

func readWorkflows(fsys fs.FS, e Entry) ([]Listed, error) {
	files, err := workflowFiles(fsys, e.Workflows)
	if err != nil {
		return nil, err
	}
	byRepo := map[string]*Listed{}
	for _, file := range files {
		data, err := fs.ReadFile(fsys, file)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			m := usesLine.FindStringSubmatch(line)
			if m == nil || strings.HasPrefix(m[1], "./") {
				continue
			}
			action := pinnedAction.FindStringSubmatch(m[1])
			version := versionComment.FindStringSubmatch(m[2])
			if action == nil || version == nil {
				return nil, fmt.Errorf("%s:%d: %s is not named by a commit hash with its exact version in a comment, as in owner/action@<hash> # v1.2.3", file, i+1, m[1])
			}
			l, ok := byRepo[action[1]]
			if !ok {
				l = &Listed{Entry: Entry{Name: action[1], Kind: GitHubRelease, Package: action[1]}}
				byRepo[action[1]] = l
			}
			l.Written = append(l.Written, Written{File: file, Line: i + 1, Version: version[1], Commit: action[2]})
		}
	}
	out := make([]Listed, 0, len(byRepo))
	for _, l := range byRepo {
		out = append(out, *l)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Entry.Name < out[j].Entry.Name })
	return out, nil
}

func workflowFiles(fsys fs.FS, targets []string) ([]string, error) {
	var files []string
	for _, target := range targets {
		info, err := fs.Stat(fsys, target)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", target, err)
		}
		if !info.IsDir() {
			files = append(files, target)
			continue
		}
		var dirFiles []string
		for _, pattern := range []string{"*.yml", "*.yaml"} {
			found, err := fs.Glob(fsys, target+"/"+pattern)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", target, err)
			}
			dirFiles = append(dirFiles, found...)
		}
		if len(dirFiles) == 0 {
			return nil, fmt.Errorf("%s: no workflow to read", target)
		}
		sort.Strings(dirFiles)
		files = append(files, dirFiles...)
	}
	return files, nil
}
