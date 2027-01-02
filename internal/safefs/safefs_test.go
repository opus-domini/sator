package safefs_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"

	"github.com/opus-domini/sator/internal/safefs"
)

func TestOpenDirAndCleanRel(t *testing.T) {
	dir := t.TempDir()
	abs, root, err := safefs.OpenDir(dir)
	if err != nil {
		t.Fatalf("OpenDir: %v", err)
	}
	defer root.Close()
	if abs == "" {
		t.Fatal("expected non-empty absolute path")
	}

	missing := filepath.Join(dir, "missing")
	_, _, err = safefs.OpenDir(missing)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("OpenDir(missing) err = %v, want fs.ErrNotExist", err)
	}
	if n := strings.Count(err.Error(), missing); n != 1 {
		t.Fatalf("OpenDir(missing) error names the path %d times, want 1: %q", n, err.Error())
	}
	plain := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(plain, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, err = safefs.OpenDir(plain)
	if e, ok := errors.AsType[*fs.PathError](err); !ok || e.Path != plain || !errors.Is(err, syscall.ENOTDIR) {
		t.Fatalf("OpenDir(file) must identify the file and cause: %v", err)
	}

	for _, bad := range []string{"", " ", "./ ", ".", "..", "../escape", "/abs/path", `dir\file`} {
		if _, err := safefs.CleanRel(bad); err == nil {
			t.Errorf("CleanRel(%q) succeeded, want error", bad)
		}
	}
	got, err := safefs.CleanRel("a/b/c.txt")
	if err != nil || filepath.ToSlash(got) != "a/b/c.txt" {
		t.Fatalf("CleanRel valid path: got=%q err=%v", got, err)
	}
}

func TestOpenDirUnopenableDirectoryNamesPathOnce(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("requires POSIX permission checks for a non-root user")
	}
	locked := filepath.Join(t.TempDir(), "locked")
	if err := os.Mkdir(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })

	_, _, err := safefs.OpenDir(locked)
	if !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("OpenDir(locked) err = %v, want fs.ErrPermission", err)
	}
	if !strings.HasPrefix(err.Error(), "open confined root: ") {
		t.Fatalf("OpenDir(locked) error must state the failed operation: %q", err.Error())
	}
	if n := strings.Count(err.Error(), locked); n != 1 {
		t.Fatalf("OpenDir(locked) error names the path %d times, want 1: %q", n, err.Error())
	}
}

func TestWriteFileAtomicAndReadRegularNoSymlink(t *testing.T) {
	dir := t.TempDir()
	_, root, err := safefs.OpenDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	if err := safefs.WriteFileAtomic(root, "nested/script.sh", []byte("#!/bin/sh\necho hi\n"), 0o755); err != nil {
		t.Fatalf("WriteFileAtomic: %v", err)
	}
	info, err := safefs.StatRegularNoSymlink(root, "nested/script.sh")
	if err != nil {
		t.Fatalf("StatRegularNoSymlink: %v", err)
	}
	if info.Mode().Perm()&0o111 == 0 {
		t.Fatalf("expected executable permission, got %v", info.Mode())
	}

	data, err := safefs.ReadRegularNoSymlink(root, "nested/script.sh", 1024)
	if err != nil || !strings.Contains(string(data), "echo hi") {
		t.Fatalf("ReadRegularNoSymlink: data=%q err=%v", string(data), err)
	}

	// Ensure no temporary files remain in nested/.
	entries, err := os.ReadDir(filepath.Join(dir, "nested"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "script.sh" {
		t.Fatalf("unexpected temp files left behind: %+v", entries)
	}

	// Overwriting an existing file atomically replaces its contents.
	if err := safefs.WriteFileAtomic(root, "nested/script.sh", []byte("#!/bin/sh\necho v2\n"), 0o755); err != nil {
		t.Fatalf("WriteFileAtomic overwrite: %v", err)
	}
	data, err = safefs.ReadRegularNoSymlink(root, "nested/script.sh", 1024)
	if err != nil || !strings.Contains(string(data), "echo v2") {
		t.Fatalf("expected updated content, got %q err=%v", string(data), err)
	}
}

func TestBoundedRead(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "input"), []byte("abc"), 0o600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if data, err := safefs.ReadRegularNoSymlink(root, "input", 3); err != nil || string(data) != "abc" {
		t.Fatalf("exact read limit: got %q, %v", data, err)
	}
	if data, err := safefs.ReadRegularNoSymlink(root, "input", 2); !errors.Is(err, safefs.ErrTooLarge) || data != nil {
		t.Fatalf("a truncated prefix must never succeed: got %q, %v", data, err)
	}
}

func TestSymlinkAndDirectoryDefenses(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.txt")
	if err := os.WriteFile(outside, []byte("untouched"), 0o600); err != nil {
		t.Fatal(err)
	}
	externalDir := t.TempDir()

	_, root, err := safefs.OpenDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	// Leaf symlink must be rejected on read and write.
	if err := os.Symlink(outside, filepath.Join(dir, "leaf-link")); err != nil {
		t.Fatal(err)
	}
	if _, err := safefs.ReadRegularNoSymlink(root, "leaf-link", 1024); err == nil {
		t.Fatal("expected ReadRegularNoSymlink to reject leaf symlink")
	}
	if err := safefs.WriteFileAtomic(root, "leaf-link", []byte("evil"), 0o644); err == nil {
		t.Fatal("expected WriteFileAtomic to reject leaf symlink")
	}

	// Ancestor directory symlink must be rejected on read and write.
	if err := os.Symlink(externalDir, filepath.Join(dir, "symdir")); err != nil {
		t.Fatal(err)
	}
	if err := safefs.RejectAncestorSymlinks(root, "symdir/file.txt"); err == nil {
		t.Fatal("expected RejectAncestorSymlinks to reject symlink ancestor")
	}
	if err := safefs.WriteFileAtomic(root, "symdir/file.txt", []byte("evil"), 0o644); err == nil {
		t.Fatal("expected WriteFileAtomic to reject symlink ancestor")
	}
	if _, err := safefs.StatRegularNoSymlink(root, "symdir/file.txt"); err == nil {
		t.Fatal("expected StatRegularNoSymlink to reject symlink ancestor")
	}

	// Directory at target path must be rejected.
	if err := os.MkdirAll(filepath.Join(dir, "adir"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := safefs.WriteFileAtomic(root, "adir", []byte("x"), 0o644); err == nil {
		t.Fatal("expected WriteFileAtomic to refuse overwriting directory")
	}
	if _, err := safefs.StatRegularNoSymlink(root, "adir"); err == nil {
		t.Fatal("expected StatRegularNoSymlink to reject directory")
	}

	// Regular file where ancestor dir is expected must be rejected.
	if err := os.WriteFile(filepath.Join(dir, "plain"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := safefs.RejectAncestorSymlinks(root, "plain/child.txt"); err == nil {
		t.Fatal("expected RejectAncestorSymlinks to reject regular file ancestor")
	}

	got, err := os.ReadFile(outside)
	if err != nil || string(got) != "untouched" {
		t.Fatalf("external file modified: %v %q", err, string(got))
	}
}

func FuzzCleanRel(f *testing.F) {
	seeds := []string{
		"",
		" ",
		".",
		"..",
		"../escape",
		"/abs/path",
		`dir\file`,
		"a/b/c.txt",
		"a/../b",
		"a/../../b",
		"./a/b",
		"docs/architecture/overview.md",
		"internal/storage/sqlite/store.go",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, input string) {
		got, err := safefs.CleanRel(input)
		if err != nil {
			return
		}
		if got == "" || got == "." || got == ".." {
			t.Fatalf("CleanRel(%q) returned unsafe path %q", input, got)
		}
		if filepath.IsAbs(got) || strings.HasPrefix(got, ".."+string(filepath.Separator)) || strings.Contains(got, `\`) {
			t.Fatalf("CleanRel(%q) leaked unsafe path %q", input, got)
		}
		again, err := safefs.CleanRel(filepath.ToSlash(got))
		if err != nil || again != got {
			t.Fatalf("CleanRel not idempotent: CleanRel(%q)=%q, CleanRel(%q)=(%q, %v)", input, got, filepath.ToSlash(got), again, err)
		}
	})
}
