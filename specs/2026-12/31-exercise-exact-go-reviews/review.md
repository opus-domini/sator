<!-- faber:review v8 en -->

# Review — exercise exact go reviews

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**The self-check detects all thirteen omissions and the feature lesson explains the three new imports**

- **Verdict** approved · [EVAL-001](#eval-001)
- **Reviewed** 2026-12-31 on 147005a
- **Limit** Local Linux checks at `147005a`. Browser inspection of the retained English example used a 1366 by 768 viewport after `faber docs init`.

### Findings

- [ ] [REV-001](#rev-001) (suggestion): The example test overlooks a broken line continuation in its printed command

### Criteria

- **Passed** AC-01–AC-03

## 2. Evaluations

### EVAL-001

**The self-check detects all thirteen omissions and the feature lesson explains the three new imports**

- **Verdict** approved
- **Reviewed** 2026-12-31 on 147005a
- **Limit** Local Linux checks at `147005a`. Browser inspection of the retained English example used a 1366 by 768 viewport after `faber docs init`.

<!-- faber:reviewed content sha256:bf5bc8bc561671ccfd2c02c890100c971cf5e4efb70bce73c45e7c294d02fa20 after EV-001 -->

#### Findings

##### REV-001

**The example test overlooks a broken line continuation in its printed command**

- **Severity** suggestion
- **Where** `examples/flag-service/run.sh:52–59,86`

I removed the continuation backslash that the harness adds after `--exact internal/flags` in a disposable copy. Both `make example` and `make test-example` still passed because the reader collects arguments line by line. Bash checked only fifteen claims and exited 127. The current unmodified command passes all eighteen.

- **Fix** Check the continuation on each nonfinal line and reject extra tokens before passing the selections as an argument array. Keep Markdown out of shell evaluation.

#### Criteria

- **Passed** AC-01: The local dependencies of `cmd/sator` matched all eight selected packages and eleven arrows. I removed each arrow separately, then added one import to each leaf in turn. Each `make self-check` failed with the expected source file, physical line and missing target. All thirteen restorations reproduced the full clean report byte for byte.
- **Passed** AC-02: I ran the two printed commands with only the built Sator on PATH. Before the edit the eight arrows passed and the six selections exposed exactly three imports in `flags.go`, at API line 9, CLI line 10 and SQLite line 10. After the edit the seven selections matched all production directories, with eighteen checks, no findings and no gaps. The reviews left the files unchanged.
- **Passed** AC-03: Native lint and the eleven arrows accepted the client import. Exact review located `internal/flags/client.go:3` and independently detected the import in a different file at line 5. Removing it restored the clean report. The forbidden CLI child and HTTP imports, inclusive expiry, renamed key, reversed arrow and missing map each triggered their own diagnostic.

#### Checks

I inspected `0d1cee6..147005a` and repeated [EV-001](execution.md#ev-001) in a detached checkout. `make ci-fast` passed with 90.2% coverage, including all four documentation checks. `make test-generated`, `make example test-example`, `make test-portal`, ShellCheck, `faber check`, `faber docs check` and `git diff --check` passed. The retained application passed its own `make ci-fast` with `GOPROXY=off`, a local toolchain and neither generator on PATH. I checked both map previews and verified all seven nodes, eleven arrows and seven selections in the browser, including three incoming arrows to `flags`.
