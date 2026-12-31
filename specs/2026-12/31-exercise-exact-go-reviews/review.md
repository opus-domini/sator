<!-- faber:review v8 en -->

# Review — exercise exact go reviews

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**The example rejects truncated commands and preserves every valid argument**

- **Verdict** approved · [EVAL-002](#eval-002)
- **Reviewed** 2026-12-31 on c054b65
- **Limit** Local Linux checks using Bash and the English example at 1366 by 768. I carried the repository mutations from [EVAL-001](#eval-001).
- **Limit** Local Linux checks at `147005a`. Browser inspection of the retained English example used a 1366 by 768 viewport after `faber docs init`. · [EVAL-001](#eval-001)

### Findings

- [x] [REV-001](#rev-001) (suggestion): The example test overlooks a broken line continuation in its printed command · resolved in [EVAL-002](#eval-002)

### Criteria

- **Passed** AC-01 · [EVAL-001](#eval-001)
- **Passed** AC-02, AC-03

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-002](#eval-002) The example rejects truncated commands and preserves every valid argument | 2026-12-31 on c054b65 | approved | — |
| [EVAL-001](#eval-001) The self-check detects all thirteen omissions and the feature lesson explains the three new imports | 2026-12-31 on 147005a | approved | 1 |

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

### EVAL-002

**The example rejects truncated commands and preserves every valid argument**

- **Verdict** approved
- **Reviewed** 2026-12-31 on c054b65
- **Limit** Local Linux checks using Bash and the English example at 1366 by 768. I carried the repository mutations from [EVAL-001](#eval-001).

<!-- faber:reviewed content sha256:af6822e75d6230556814b44b4249cf400bbf111b52676ac4b9b31e53e5f8891e after EV-003 -->

#### Findings

- **Resolved** [REV-001](#rev-001): The previous reader accepted the missing continuation after `internal/flags`. With [EV-003](execution.md#ev-003), the same edit stopped both example targets with the incomplete command diagnostic. I captured the arguments passed by the new reader. Both valid selections arrived intact. All 36 malformed variants stopped before the binary ran, including each deleted continuation, whitespace after a backslash, missing fences and extra tokens.

#### Criteria

- **Passed** AC-02: With only the built Sator on PATH, the original and updated commands reproduced the reports byte for byte. The eight original arrows passed and the first command identified the three imports at API line 9, CLI line 10 and SQLite line 10. The updated command checked eleven arrows and seven packages. A syntactically complete command missing the last selector checked seventeen claims and failed the harness count.
- **Passed** AC-03: `make test-example` accepted the sibling through lint and ordinary review, reported the missing import at `internal/flags/client.go:3` in exact mode and recovered the original report. The expiry, JSON key, reversed arrow, missing map, HTTP and CLI child controls all passed.
- **Carried** AC-01 from [EVAL-001](#eval-001): I compared `147005a..c054b65`. Only the example reader and spec records changed. The Makefile, module, production sources and repository diagram were untouched. The clean self-check again verified nineteen claims.

#### Checks

I reran `make example test-example`, `make ci-fast` with 90.2% coverage, `make test-generated`, `make test-portal`, ShellCheck, `faber check`, `faber docs check` and `git diff --check` in a detached checkout. The retained service passed its own fast gate offline with neither generator on PATH. After `faber docs init`, the browser showed seven nodes, eleven arrows including the three into `flags`, and all six continuations.
