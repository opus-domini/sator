//go:build unix

package check

import (
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestNeverOpenFIFO(t *testing.T) {
	t.Run("preview", func(t *testing.T) {
		root := newModule(t)
		write(t, root, "a/file.go", "package a\n")
		if err := syscall.Mkfifo(filepath.Join(root, "a/pipe.go"), 0o600); err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() {
			_, err := Preview(t.Context(), root, PreviewOptions{From: []string{"a"}})
			done <- err
		}()
		select {
		case err := <-done:
			if err == nil {
				t.Fatal("expected unreadable package")
			}
		case <-time.After(3 * time.Second):
			t.Fatal("blocked on named pipe")
		}
	})
	t.Run("page", func(t *testing.T) { checkFIFO(t, Options{Page: "selected.md"}, 1) })
	t.Run("combined", func(t *testing.T) { checkFIFO(t, Options{}, 2) })
	t.Run("selected", func(t *testing.T) { checkFIFO(t, Options{Exact: []string{"cmd/orders"}}, 1) })
}

func checkFIFO(t *testing.T, opts Options, checks int) {
	root := newModule(t)
	write(t, root, overview, overviewWith(simple))
	write(t, root, "cmd/orders/main.go", "package main\n")
	pipe := "cmd/orders/named.go"
	if opts.Page != "" {
		pipe = opts.Page
	}
	if err := syscall.Mkfifo(filepath.Join(root, pipe), 0o600); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	var report Report
	var runErr error
	go func() {
		report, runErr = Run(t.Context(), root, opts)
		close(done)
	}()
	select {
	case <-done:
		if runErr != nil || report.Status != Incomplete || len(report.Checks) != checks {
			t.Fatalf("expected incomplete review, got %+v, %v", report, runErr)
		}
		got := report.Checks[0]
		if len(got.Findings) != 0 || len(got.Gaps) != 1 || got.Gaps[0].Code != "unreadable" {
			t.Fatalf("expected one unreadable input without contradictions, got %+v", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("reading a named pipe blocked the review")
	}
}
