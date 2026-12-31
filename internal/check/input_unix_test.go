//go:build unix

package check

import (
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestNeverOpenFIFO(t *testing.T) {
	root := newModule(t)
	write(t, root, overview, overviewWith(simple))
	write(t, root, "cmd/orders/main.go", "package main\n")
	if err := syscall.Mkfifo(filepath.Join(root, "cmd/orders/named.go"), 0o600); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	var report Report
	var runErr error
	go func() {
		report, runErr = Run(t.Context(), root, "")
		close(done)
	}()
	select {
	case <-done:
		if runErr != nil || report.Status != Incomplete || len(report.Checks) != 2 {
			t.Fatalf("expected incomplete review, got %+v, %v", report, runErr)
		}
		got := report.Checks[0]
		if len(got.Findings) != 0 || len(got.Gaps) != 1 || got.Gaps[0].Code != "unreadable" {
			t.Fatalf("expected one unreadable package without contradictions, got %+v", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("reading a named pipe blocked the review")
	}
}
