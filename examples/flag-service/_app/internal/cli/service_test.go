package cli

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// TestFlagService exercises both commands as a user would, without a --db override.
func TestFlagService(t *testing.T) {
	dir := t.TempDir()
	seed(t, filepath.Join(dir, "flag-service.db"))
	build := exec.CommandContext(t.Context(), "make", "build", "BIN_DIR="+dir)
	build.Dir = "../.."
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	binary := filepath.Join(dir, "flag-service")
	lookup := exec.CommandContext(ctx, binary, "flag", "always", "--json")
	lookup.Dir = dir
	out, err := lookup.CombinedOutput()
	if err != nil {
		t.Fatalf("flag: %v\n%s", err, out)
	}
	assertDecision(t, "cli", out, true)

	lc := net.ListenConfig{}
	listener, err := lc.Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	server := exec.CommandContext(ctx, binary, "serve", "--addr", addr)
	server.Dir = dir
	server.Stderr = os.Stderr
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := server.Process.Signal(os.Interrupt); err != nil {
			t.Error(err)
		}
		if err := server.Wait(); err != nil {
			t.Errorf("serve: %v", err)
		}
	}()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+addr+"/api/v1/flags/always", nil)
	if err != nil {
		t.Fatal(err)
	}
	for {
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				t.Fatal(err)
			}
			time.Sleep(20 * time.Millisecond)
			continue
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("HTTP %d: %s (%v)", resp.StatusCode, body, err)
		}
		assertDecision(t, "http", body, true)
		return
	}
}
