<!-- faber:review v8 en -->

# Review — distinguish import diagrams

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**Named maps build together and a stale title preserves independent import findings**

- **Verdict** approved · [EVAL-001](#eval-001)
- **Reviewed** 2026-12-31 on 0ec16c1
- **Limit** I tested on Linux with synthetic modules, a fresh starter and a disposable copy of one portal. I did not repeat the full module inventory from [EV-001](execution.md#ev-001) or test other portal compilers.

### Findings

No findings.

### Criteria

- **Passed** AC-01–AC-03

## 2. Evaluations

### EVAL-001

**Named maps build together and a stale title preserves independent import findings**

- **Verdict** approved
- **Reviewed** 2026-12-31 on 0ec16c1
- **Limit** I tested on Linux with synthetic modules, a fresh starter and a disposable copy of one portal. I did not repeat the full module inventory from [EV-001](execution.md#ev-001) or test other portal compilers.

<!-- faber:reviewed content sha256:410d120eac783d0b4c8695a6810063b3477d0a712875fa891f833cebf2cc8a3b after EV-001 -->

#### Criteria

- **Passed** AC-01: I compared 18 Markdown and JSON previews against `1cca84a` with an empty `PATH` and module fetching disabled. In `en`, `pt` and `pt-BR`, only the named titles changed. The default stayed plain. Full paths distinguished shared basenames, case variants and an explicit overview. Linux file watches detected no destination opens. A 128-byte selector also passed 640 claims at the graph limits.
- **Passed** AC-02: Both modes checked plain, qualified and repaired pages. I moved a page, verified the failure and restored the correct title and command. In 252 mismatches, including an empty path, `title_page` identified line 11 of the selected CRLF file. The stale arrow still pointed to line 15 and exact review found the omitted import on line 2 of the source. Neither output disclosed the marker I placed in the suffix. A file watch detected no opens of the other file. Conflicting legends, duplicate maps, nested diagrams and unrelated titles yielded zero claims.
- **Passed** AC-03: In a disposable portal, the old preview reproduced the duplicate title error. The new preview passed 34 checks alongside 43 on the overview. Rebuilding produced 153 files and all eight native tests passed. Using `agent-browser`, I followed the sidebar, enlarged each distinct image and returned to the overview. The day-two guide explains renaming, module scope and site checks. I repeated its commands in a fresh starter, then added an import that only the detail review caught.

#### Checks

I read `1cca84a..0ec16c1` and reran `TestImportPageTitles`, `TestImportTitleReview`, `TestDiagramSelection` and `TestPageCommand` with `scripts/go-test-nonempty.sh`. All matched and passed. They guard localized titles, simultaneous drift, ambiguity and diagnostic leakage. `make ci-full release-check` passed with 90.5% coverage and 19 clean self-check claims. `make test-portal`, all five targets of `make fuzz FUZZ_TIME=3s`, `faber docs check` and `git diff --check` passed.
