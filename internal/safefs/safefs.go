// Package safefs provides confined os.Root filesystem helpers with complete
// ancestor/leaf symlink rejection and atomic temp-file-plus-rename writes.
package safefs

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// OpenDir resolves dir to an absolute directory path and opens a confined os.Root on it.
func OpenDir(dir string) (string, *os.Root, error) {
	if strings.TrimSpace(dir) == "" {
		dir = "."
	}
	absRoot, err := filepath.Abs(dir)
	if err != nil {
		return "", nil, fmt.Errorf("resolve directory path: %w", err)
	}
	info, err := os.Stat(absRoot)
	if err != nil {
		// os.Stat already returns a *PathError naming the operation and path.
		return "", nil, err
	}
	if !info.IsDir() {
		return "", nil, &fs.PathError{Op: "open", Path: absRoot, Err: syscall.ENOTDIR}
	}
	rootFS, err := os.OpenRoot(absRoot)
	if err != nil {
		// os.OpenRoot already returns a *PathError naming the path.
		return "", nil, fmt.Errorf("open confined root: %w", err)
	}
	return absRoot, rootFS, nil
}

// CleanRel validates and cleans a slash- or OS-separated relative file path inside a root.
func CleanRel(rel string) (string, error) {
	if strings.TrimSpace(rel) == "" || strings.HasPrefix(rel, "/") || strings.Contains(rel, `\`) {
		return "", fmt.Errorf("unsafe relative path %q", rel)
	}
	clean := filepath.Clean(filepath.FromSlash(rel))
	if strings.TrimSpace(clean) == "" || filepath.IsAbs(clean) || clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("unsafe relative path %q", rel)
	}
	return clean, nil
}

// RejectAncestorSymlinks verifies that no existing directory component above rel is a symlink or regular file.
func RejectAncestorSymlinks(root *os.Root, rel string) error {
	clean, err := CleanRel(rel)
	if err != nil {
		return err
	}
	parts := strings.Split(filepath.ToSlash(clean), "/")
	cur := ""
	for i := range len(parts) - 1 {
		if cur == "" {
			cur = parts[i]
		} else {
			cur = cur + "/" + parts[i]
		}
		info, statErr := root.Lstat(filepath.FromSlash(cur))
		if statErr != nil {
			if errors.Is(statErr, fs.ErrNotExist) {
				return nil
			}
			return fmt.Errorf("stat ancestor %s: %w", cur, statErr)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to traverse symlink directory at %s", cur)
		}
		if !info.IsDir() {
			return fmt.Errorf("expected directory at %s, found regular file", cur)
		}
	}
	return nil
}

// StatRegularNoSymlink validates that rel and all of its ancestor directories exist
// without traversing symlinks, and that rel is a regular file (not a directory).
func StatRegularNoSymlink(root *os.Root, rel string) (os.FileInfo, error) {
	clean, err := CleanRel(rel)
	if err != nil {
		return nil, err
	}
	parts := strings.Split(filepath.ToSlash(clean), "/")
	cur := ""
	for i, part := range parts {
		if cur == "" {
			cur = part
		} else {
			cur = cur + "/" + part
		}
		info, statErr := root.Lstat(filepath.FromSlash(cur))
		if statErr != nil {
			return nil, statErr
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("symlink not allowed at %s", cur)
		}
		if i < len(parts)-1 && !info.IsDir() {
			return nil, fmt.Errorf("expected directory at %s", cur)
		}
		if i == len(parts)-1 {
			if !info.Mode().IsRegular() {
				return nil, fmt.Errorf("%s is not a regular file", filepath.ToSlash(clean))
			}
			return info, nil
		}
	}
	return nil, fmt.Errorf("invalid path %q", rel)
}

// ErrTooLarge means the entire file did not fit in the caller's read budget.
var ErrTooLarge = errors.New("file exceeds read limit")

// ReadRegularNoSymlink reads at most limit bytes. A prefix is never a successful read.
func ReadRegularNoSymlink(root *os.Root, rel string, limit int64) ([]byte, error) {
	clean, err := CleanRel(rel)
	if err != nil {
		return nil, err
	}
	before, err := StatRegularNoSymlink(root, rel)
	if err != nil {
		return nil, err
	}
	if before.Size() > limit {
		return nil, ErrTooLarge
	}
	f, err := root.Open(clean)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	opened, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !opened.Mode().IsRegular() || !os.SameFile(before, opened) {
		return nil, fmt.Errorf("%s changed while opening", rel)
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, ErrTooLarge
	}
	return data, nil
}

// WriteFileAtomic safely writes data to rel inside root using a unique temporary file
// created with O_CREATE|O_EXCL followed by Chmod and atomic Rename.
// It rejects symlinks on both ancestor directories and the leaf path, and refuses overwriting directories.
func WriteFileAtomic(root *os.Root, rel string, data []byte, perm os.FileMode) error {
	clean, err := CleanRel(rel)
	if err != nil {
		return err
	}
	slashRel := filepath.ToSlash(clean)

	if err := RejectAncestorSymlinks(root, clean); err != nil {
		return err
	}
	if info, statErr := root.Lstat(clean); statErr == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to overwrite symlink at %s", slashRel)
		}
		if info.IsDir() {
			return fmt.Errorf("refusing to overwrite directory at %s", slashRel)
		}
	} else if !errors.Is(statErr, fs.ErrNotExist) {
		return fmt.Errorf("stat %s: %w", slashRel, statErr)
	}

	parent := filepath.Dir(clean)
	if parent != "." {
		if err := root.MkdirAll(parent, 0o750); err != nil {
			return fmt.Errorf("create parent dir for %s: %w", slashRel, err)
		}
	}

	tmpRel, tmpFile, err := createUniqueTemp(root, parent, filepath.Base(clean), perm)
	if err != nil {
		return fmt.Errorf("create temp file for %s: %w", slashRel, err)
	}
	if err := writeCloseTemp(tmpFile, data, perm); err != nil {
		_ = root.Remove(tmpRel)
		return fmt.Errorf("write %s: %w", slashRel, err)
	}
	if err := root.Rename(tmpRel, clean); err != nil {
		_ = root.Remove(tmpRel)
		return fmt.Errorf("rename temp file to %s: %w", slashRel, err)
	}
	return nil
}

func createUniqueTemp(root *os.Root, parent, base string, perm os.FileMode) (string, *os.File, error) {
	const maxAttempts = 8
	var rnd [8]byte
	for range maxAttempts {
		if _, err := rand.Read(rnd[:]); err != nil {
			return "", nil, fmt.Errorf("generate temp suffix: %w", err)
		}
		name := ".sator-tmp-" + base + "-" + hex.EncodeToString(rnd[:])
		tmpRel := name
		if parent != "." {
			tmpRel = filepath.Join(parent, name)
		}
		f, err := root.OpenFile(tmpRel, os.O_CREATE|os.O_EXCL|os.O_WRONLY, perm)
		if err != nil {
			if errors.Is(err, fs.ErrExist) {
				continue
			}
			return "", nil, err
		}
		return tmpRel, f, nil
	}
	return "", nil, errors.New("exhausted unique temporary filename attempts")
}

func writeCloseTemp(f *os.File, data []byte, perm os.FileMode) error {
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Chmod(perm); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
