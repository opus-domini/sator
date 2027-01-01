<!-- faber:execution v8 en -->

# Execution — explain go import paths

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:d8b39fe86eabf74db270463413abae940802e4368f5a151ec318dee6b2047d9e
     plan.md sha256:f484c3dacb00b90338145be807d0da82538b4b366370aceaef62f7019b8541f6 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Explain directed imports and trace importers | 7 of 7 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Explain directed imports and trace importers

- [x] M01.TASK01 (IMP-01): Implement the two queries and verify them in `internal/check/paths.go` and `paths_test.go` · [EV-001](#ev-001)
- [x] M01.TASK02 (IMP-02): Add both commands in `internal/cli/{cli,paths,paths_test}.go` · [EV-003](#ev-003)
- [x] M01.TASK03 (IMP-03): Update the README, `docs/README.md`, Day-2 guide, CLI reference and architecture test citations · [EV-003](#ev-003)
- [x] M01.VAL01 (AC-01, AC-02): Run `TestWhy` and `TestImpact` through the nonempty test runner · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-03): Run `TestPathBoundaries` with the nonempty runner · [EV-001](#ev-001)
- [x] M01.VAL03 (AC-03, AC-04): Run `TestPathCommands` through the nonempty runner and execute the guide examples with an empty PATH · [EV-003](#ev-003)
- [x] M01.CLOSE01: `make ci-fast` and `git diff --check` pass · [EV-003](#ev-003)

### FINAL: Final Validation

- [x] FINAL01: Compare paths and distances for all pairs in two modules with an independent calculation · [EV-003](#ev-003)
- [x] FINAL02: Run `make test-portal` and read the rendered explanation, guide and CLI reference · [EV-003](#ev-003)

## 2. Evidence

### EV-001

**Trace shortest imports and identify every upstream package**

- **Recorded** 2027-01-01 on 96b5850, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: The nonempty runner passed TestWhy and TestImpact. The tie chose a before b despite reversed source order. A cyclic diamond produced exactly two direct and four indirect importers, each with a decreasing chain of distances. make fuzz passed all targets, with over 920,000 executions of FuzzImportWalk.
- **Passed** M01.VAL02: TestPathBoundaries passed with the nonempty runner. Neither malformed tree yielded a partial answer. Unavailable targets, split endpoints, cancellation and malformed selectors failed. TestWhy found the Windows import on physical line 5 and ignored a test-only edge.
- **Passed** M01.VAL03: TestPathCommands passed with the nonempty runner. The guide commands with an empty PATH reported no path becoming indirect and one direct plus one indirect importer. The input files were unchanged. The JSON errors carried exits 1 or 64 as appropriate. make docs-check and faber docs check passed.
- **Passed** M01.CLOSE01: make ci-fast passed with 91.6% coverage and 19 exact self-check claims. git diff --check passed.
- **Passed** FINAL01: On tracked archives of two Go modules with 9 and 32 production packages, all 1,064 ordered pairs of distinct packages and 41 reverse lists agreed with independent source scans and Floyd-Warshall shortest paths, including the evidence locations. Three additional historical transitions covered an introduced route, a shortcut and dropped direct imports.
- **Passed** FINAL02: make test-portal passed. Read the rendered Day-2 example, CLI reference and architecture explanation in a local browser.

### EV-002

**Revisit option parsing before opening either module**

- **Recorded** 2027-01-01 on cfa0477
- **Reopened** M01.TASK02, M01.TASK03, M01.VAL03 ([REV-001](review.md#rev-001)): The parser treated a repeated --base as a directory and could answer a different question. Specify the spelling for literal paths beginning with two hyphens.
- **Also reopened** M01.CLOSE01, FINAL01, FINAL02

### EV-003

**Keep adjacent options separate from directory values**

- **Recorded** 2027-01-01 on cfa0477, uncommitted
- **Repairs** [EV-002](#ev-002)
- **Done** M01.TASK02, M01.TASK03 ([REV-001](review.md#rev-001))
- **Passed** M01.VAL03 ([REV-001](review.md#rev-001)): TestPathCommands first failed on the old parser. All four focused tests and TestReviewCommand now pass. Of 108 external cases for why and review including option-like directory names, 52 failed before the repair and none after. Adjacent options yield usage errors and explicit literal paths still resolve. The offline example, documentation checks and Faber navigation passed.
- **Passed** M01.CLOSE01 ([REV-001](review.md#rev-001)): make ci-fast passed with 91.6% coverage. git diff --check passed.
- **Passed** FINAL01 ([REV-001](review.md#rev-001)): Rechecked all 1,064 pairs and 41 reverse lists against Floyd-Warshall after the parser change. The additional historical transitions also matched.
- **Passed** FINAL02 ([REV-001](review.md#rev-001)): make test-portal passed. Reopened the rendered pages and confirmed the explicit ./--base example in the CLI reference.
