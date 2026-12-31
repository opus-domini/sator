package check

import (
	"errors"
	"fmt"
	"go/version"
	"io/fs"
	"os"
	"regexp"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"golang.org/x/mod/modfile"

	"github.com/opus-domini/sator/internal/safefs"
)

const miseFile = "mise.toml"

var release = regexp.MustCompile(`^[0-9]+\.[0-9]+(\.[0-9]+)?$`)

// Accept only stable numeric versions. go/version also accepts custom
// toolchains, which are outside this comparison.
func stable(v string) bool {
	return len(v) <= 64 && release.MatchString(v) && version.IsValid("go"+v)
}

func checkToolchain(root *os.Root, directive *modfile.Go) Result {
	result := newResult("go.toolchain")
	if directive == nil || !stable(directive.Version) || version.Compare("go"+directive.Version, "go1.21") < 0 {
		return result.withGap(NoCoverage, Gap{Code: "no_minimum", Path: "go.mod", Message: "No supported stable Go minimum to compare."})
	}

	data, err := safefs.ReadRegularNoSymlink(root, miseFile, maxFileBytes)
	if errors.Is(err, fs.ErrNotExist) {
		return result.withGap(NoCoverage, Gap{Code: "no_mise", Path: miseFile, Message: "No root mise.toml to check."})
	}
	if err != nil {
		return result.withGap(Incomplete, readGap(miseFile, err))
	}

	// Exact keys matter. A struct decoder can match fields case-insensitively.
	// Never include the parser error in the report: it may quote private data.
	var config map[string]any
	if err := toml.Unmarshal(data, &config); err != nil {
		return result.withGap(Incomplete, Gap{Code: "invalid_mise", Path: miseFile, Message: "Cannot parse mise.toml. Check the TOML syntax."})
	}
	tools, _ := config["tools"].(map[string]any)
	pin, _ := tools["go"].(string)
	if !stable(pin) || strings.Count(pin, ".") != 2 {
		return result.withGap(NoCoverage, Gap{Code: "no_pin", Path: miseFile, Message: "No exact X.Y.Z string in tools.go."})
	}
	result.Checked = 1
	if version.Compare("go"+pin, "go"+directive.Version) < 0 {
		result.Status = Findings
		result.Findings = append(result.Findings, Finding{
			Path: "go.mod", Line: directive.Syntax.Start.Line, Pinned: pin, Minimum: directive.Version,
			Message: fmt.Sprintf("mise.toml pins Go %s below the module minimum of %s.", pin, directive.Version),
			Hint:    "Set tools.go in mise.toml to a release that meets the minimum, then verify the build.",
		})
	}
	return result
}
