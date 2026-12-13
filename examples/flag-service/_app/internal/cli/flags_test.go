package cli

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/flag-service/internal/api"
	"example.com/flag-service/internal/storage/sqlite"
)

func seed(t *testing.T, path string) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	script, err := os.ReadFile("testdata/flags.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), string(script)); err != nil {
		t.Fatal(err)
	}
}

func assertDecision(t *testing.T, source string, body []byte, want bool) {
	t.Helper()
	// A struct would also accept "Active", which breaks case-sensitive clients.
	var result map[string]*bool
	if err := json.Unmarshal(body, &result); err != nil || result["active"] == nil || *result["active"] != want {
		t.Errorf("%s returned %q, want active=%v", source, body, want)
	}
}

func TestFlagDecisions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "demo.db")
	seed(t, path)
	store, err := sqlite.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	expiry := time.Date(2030, time.January, 1, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name string
		key  string
		at   time.Time
		want bool
	}{
		{"before", "checkout", expiry.Add(-time.Nanosecond), true},
		{"at", "checkout", expiry, false},
		{"after", "checkout", expiry.Add(time.Nanosecond), false},
		{"enabled", "always", expiry, true},
		{"disabled", "disabled", expiry, false},
		{"expired", "expired", expiry, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := func() time.Time { return tc.at }
			var out bytes.Buffer
			cmd := newFlagCmd(now)
			cmd.SetArgs([]string{tc.key, "--db", path, "--json"})
			cmd.SetOut(&out)
			if err := cmd.ExecuteContext(t.Context()); err != nil {
				t.Fatal(err)
			}
			srv := api.NewServer("", store)
			srv.RegisterFlags(store, now)
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/flags/"+tc.key, nil)
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("HTTP %d: %s", rec.Code, rec.Body)
			}
			assertDecision(t, "cli", out.Bytes(), tc.want)
			assertDecision(t, "http", rec.Body.Bytes(), tc.want)
		})
	}
}

func TestLookupFailure(t *testing.T) {
	for _, tc := range []struct {
		name    string
		code    int
		message string
	}{
		{"missing key", http.StatusNotFound, "flag not found"},
		{"missing table", http.StatusInternalServerError, "lookup failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "demo.db")
			if tc.code == http.StatusNotFound {
				seed(t, path)
			}
			store, err := sqlite.Open(t.Context(), path)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			srv := api.NewServer("", store)
			srv.RegisterFlags(store, time.Now)
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/flags/unknown", nil)
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, req)
			if rec.Code != tc.code || strings.TrimSpace(rec.Body.String()) != tc.message {
				t.Errorf("HTTP %d: %q", rec.Code, rec.Body.String())
			}
			var out, stderr bytes.Buffer
			code := execute(t.Context(), &out, &stderr, []string{"flag", "unknown", "--db", path, "--json"})
			var result cliErrorEnvelope
			if err := json.Unmarshal(out.Bytes(), &result); err != nil || result.OK || code != 1 ||
				result.Error.Message != tc.message || result.Error.ExitCode != 1 || stderr.Len() != 0 {
				t.Errorf("exit %d, stdout %q, stderr %q", code, out.String(), stderr.String())
			}
		})
	}
}
