package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/opus-domini/sator/internal/check"
)

func TestPageCommand(t *testing.T) {
	t.Chdir(t.TempDir())
	runCLIForDoc(t, exitOK, "new", "orders", "--api", "--storage")
	t.Setenv("PATH", "")
	const page = "docs/architecture/api.v1.md"
	const review = "check --page " + page + " --exact internal/api"
	before := string(stackRead(t, "orders", overviewPath))
	md, stderr := runCLIForDoc(t, exitOK, "map", "orders", "--page", page, "--from", "internal/api", "--lang", "pt")
	if stderr != "" || !strings.Contains(md, "accTitle: Dependências em Go — "+page+"\n") || !strings.Contains(md, "`sator "+review+"`") {
		t.Fatalf("missing page or language: %q, %q", md, stderr)
	}
	raw, stderr := runCLIForDoc(t, exitOK, "map", "--from=internal/api", "--page="+page, "--lang=pt-BR", "orders", "--json")
	var preview check.ImportMap
	if err := json.Unmarshal([]byte(raw), &preview); err != nil || preview.Page != page || preview.Markdown != md || stderr != "" {
		t.Fatalf("unexpected preview: %q, %q, %v", raw, stderr, err)
	}
	missing, _ := checkJSON(t, exitGeneric, "check", "orders", "--page", page, "--json")
	if missing.Status != check.NoCoverage || len(missing.Checks) != 1 ||
		len(missing.Checks[0].Gaps) != 1 || missing.Checks[0].Gaps[0].Path != page {
		t.Fatal(missing)
	}
	out, stderr := runCLIForDoc(t, exitGeneric, "check", "--page="+page, "orders")
	if stderr != "" || !strings.Contains(out, "sator map --from <package> --page "+page) || strings.Contains(out, overviewPath) {
		t.Fatalf("wrong page recovery: %q, %q", out, stderr)
	}
	out, stderr = runCLIForDoc(t, exitGeneric, "check", "orders", "--page", page, "--exact", "internal/health", "--exact", "internal/api")
	if stderr != "" || !strings.Contains(out, "'sator map --from internal/api --from internal/health --page "+page+"' from the module root") {
		t.Fatalf("lost exact selection: %q %q", out, stderr)
	}
	t.Chdir("orders")
	if err := os.WriteFile(page, []byte(md), 0o600); err != nil {
		t.Fatal(err)
	}
	args := strings.Fields(review)
	clean, report := checkJSON(t, exitOK, append(args, "--json")...)
	if len(clean.Checks) != 1 || clean.Checks[0].Checked != 3 || clean.Checks[0].Page != page {
		t.Fatal(report)
	}
	out, stderr = runCLIForDoc(t, exitOK, args...)
	if stderr != "" || !strings.Contains(out, page) || !strings.Contains(out, "Exact outgoing imports: internal/api") {
		t.Fatalf("invisible selection: %q, %q", out, stderr)
	}
	moved := strings.Replace(md, page, "../PRIVATE.md", 1)
	if err := os.WriteFile(page, []byte(moved), 0o600); err != nil {
		t.Fatal(err)
	}
	invalid, data := checkJSON(t, exitGeneric, append(args, "--json")...)
	gaps := invalid.Checks[0].Gaps
	if invalid.Status != check.Incomplete || len(gaps) != 1 || gaps[0].Code != "title_page" ||
		gaps[0].Path != page || gaps[0].Line != 3 || invalid.Checks[0].Checked != 3 || strings.Contains(data, "PRIVATE") {
		t.Fatalf("wrong title evidence: %s", data)
	}
	out, stderr = runCLIForDoc(t, exitGeneric, args...)
	if stderr != "" || !strings.Contains(out, page+":3 ") || !strings.Contains(out, "accTitle") || strings.Contains(out, "PRIVATE") {
		t.Fatalf("wrong title diagnostic: %q, %q", out, stderr)
	}
	changed := strings.Replace(md, "P1 --> P2", "P1 --> P1", 1)
	if err := os.WriteFile(page, []byte(changed), 0o600); err != nil {
		t.Fatal(err)
	}
	lines, _, _ := strings.Cut(changed, "P1 --> P1")
	out, stderr = runCLIForDoc(t, exitGeneric, "check", "--page", page, "--only", check.DirectImportID)
	if stderr != "" || !strings.Contains(out, fmt.Sprintf("%s:%d ", page, 1+strings.Count(lines, "\n"))) || strings.Contains(out, overviewPath) {
		t.Fatalf("wrong arrow location: %q, %q", out, stderr)
	}
	testMixedPage(t, page, changed, 1+strings.Count(lines, "\n"), args)
	summary, _ := checkJSON(t, exitOK, "check", "--json")
	if len(summary.Checks) != 2 || summary.Checks[0].Checked != 5 || string(stackRead(t, ".", overviewPath)) != before ||
		string(stackRead(t, ".", page)) != changed {
		t.Fatal("default review or page contents changed", summary)
	}
}

// Neither mistake involves the stale P1 --> P1 arrow. Exact review also
// locates the import that lost its arrow when the diagram was edited.
func testMixedPage(t *testing.T, page, changed string, line int, exact []string) {
	t.Helper()
	for _, edit := range []struct{ node, code string }{
		{"P2 --> UNKNOWN", "unknown_node"},
		{`P2("other")`, "ambiguous_node"},
	} {
		content := strings.Replace(changed, "  classDef entry", "  "+edit.node+"\n  classDef entry", 1)
		if err := os.WriteFile(page, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		for _, mode := range []struct {
			args     []string
			selected int
		}{
			{[]string{"check", "--page", page}, 0},
			{exact, 1},
		} {
			report, raw := checkJSON(t, exitGeneric, append(mode.args, "--json")...)
			got := report.Checks[0]
			if report.Status != check.Incomplete || got.Status != check.Incomplete || len(got.Gaps) != 1 ||
				got.Gaps[0].Code != edit.code || got.Gaps[0].Path != page || got.Gaps[0].Line != line+2 ||
				len(got.Exact) != mode.selected || got.Checked != 2+mode.selected || len(got.Findings) != 1+mode.selected ||
				got.Findings[0].Path != page || got.Findings[0].Line != line {
				t.Fatalf("lost page evidence: %s", raw)
			}
			text, stderr := runCLIForDoc(t, exitGeneric, mode.args...)
			if stderr != "" || !strings.Contains(text, got.Gaps[0].Message) || !strings.Contains(text, got.Findings[0].Message) ||
				!strings.Contains(text, fmt.Sprintf("%s:%d ", page, line)) || !strings.Contains(text, fmt.Sprintf("%s:%d ", page, line+2)) {
				t.Fatalf("missing independent evidence: %q %q", text, stderr)
			}
			if mode.selected == 1 && (got.Findings[1].Path != "internal/api/dto.go" || got.Findings[1].Line != 4 ||
				!strings.Contains(text, "internal/api/dto.go:4 ")) {
				t.Fatalf("missing import site: %q %q", text, raw)
			}
		}
		if string(stackRead(t, ".", page)) != content {
			t.Fatal("review changed the named page")
		}
	}
	if err := os.WriteFile(page, []byte(changed), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestPageSelection(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, command := range [][]string{{"check"}, {"map", "--from", "."}} {
		for _, flags := range [][]string{
			{"--page"}, {"--page="}, {"--page", "overview.md", "--page=overview.md"},
			{"--page=", "--page", "other.md"}, {"--page", "one.md", "--page", "two.md"},
			{"--page", "../PRIVATE.md"}, {"--page", "docs/PRIVATE;other.md"},
			{"--page=docs/PRIVATE$var.md"}, {"--page", "docs/PRIVATE\nfile.md"},
		} {
			args := append(append([]string{}, command...), "absent")
			args = append(args, flags...)
			raw, stderr := runCLIForDoc(t, exitUsage, append(args, "--json")...)
			var env cliErrorEnvelope
			if err := json.Unmarshal([]byte(raw), &env); err != nil || env.Error.ExitCode != 64 || stderr != "" ||
				env.Error.Code != "usage_error" || !strings.Contains(raw, "--page") || strings.Contains(raw, "PRIVATE") {
				t.Fatalf("%q: %q %q", args, raw, stderr)
			}
		}
		out, stderr := runCLIForDoc(t, exitOK, command[0], "--help")
		if stderr != "" || !strings.Contains(out, "--page") || !strings.Contains(out, ".md") {
			t.Fatalf("missing page help: %q %q", out, stderr)
		}
		out, _ = runCLIForDoc(t, exitOK, "__complete", command[0], "--page", "orders.md", "--pa")
		if strings.Contains(out, "--page") {
			t.Fatalf("repeated page offered: %q", out)
		}
	}
	for _, args := range [][]string{{"--only", check.ToolchainID}, {"--exact", ".", "--only=go.toolchain"}} {
		out, stderr := runCLIForDoc(t, exitUsage, append([]string{"check", "absent", "--page=x.md"}, args...)...)
		if out != "" || !strings.Contains(stderr, "--page") {
			t.Fatalf("missing conflict: %q %q", out, stderr)
		}
	}
}
