<!-- faber:execution v8 en -->

# Execution — review after handoff

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:5022f4214932736e3fa227295cd31c5fa654d0eade13c07935ab1fd00e367cf9
     plan.md sha256:04978cd56648bc8f8e692359ff094bd5fe4995a15be1eebe5007b44bfb90f99d -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Verify the feature diagram and teach adoption | 8 of 8 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Verify the feature diagram and teach adoption

- [x] M01.TASK01 (IMP-01): Extend the Go example, its README and the first feature guide together · [EV-001](#ev-001)
- [x] M01.TASK02 (IMP-02): Update Day 2, internals and Go starter guides with executable proof · [EV-001](#ev-001)
- [x] M01.TASK03: Exercise existing-module adoption in `internal/cli` and languages in `internal/templates` · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01): Run `make example` and compare the three new arrows with `go list` · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-02): Run `make test-example` with reversed, missing and restored map controls · [EV-001](#ev-001)
- [x] M01.VAL03 (AC-03): Run `make ci-fast` and check both languages in fresh generated services · [EV-001](#ev-001)
- [x] M01.VAL04 (AC-04): Run native CI without either CLI and verify all existing example mutations · [EV-001](#ev-001)
- [x] M01.CLOSE01: `make ci-fast`, `make test-portal`, shell lint and `git diff --check` pass · [EV-001](#ev-001)

### FINAL: Final Validation

- [x] FINAL01: Run `make ci-full` after the final change and verify that incomplete examples fail · [EV-001](#ev-001)
- [x] FINAL02: Inspect the rendered guides, read both starter languages and verify limits against the CLI · [EV-001](#ev-001)

## 2. Evidence

### EV-001

**The worked service verifies ten imports and the adoption guide starts from one**

- **Recorded** 2026-12-31 on a83f0ce, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: `make example` verified ten arrows with zero findings. `go list` confirmed internal/flags in the imports of internal/api, internal/cli and internal/storage/sqlite.
- **Passed** M01.VAL02: `make test-example` caught the reversed edge on line 29 with internal/api and internal/flags. Removing the overview gave zero checked arrows and exit 1 while the pin passed. Restoration matched the clean report byte for byte.
- **Passed** M01.VAL03: `make ci-fast` exercised the guide's hand-written module with PATH empty and the reversed arrow. Five fresh services with English, Portuguese and mixed language selections passed both checks, portal initialization and `faber docs check`.
- **Passed** M01.VAL04: The kept example passed `make ci-fast` at 80.5% with an isolated PATH, no Sator or Faber and GOPROXY=off. `make test-example` rejected the inclusive deadline, renamed response key and forbidden HTTP import.
- **Passed** M01.CLOSE01: `make ci-fast` passed in the full gate. `make test-portal`, `shellcheck examples/flag-service/run.sh` and `git diff --check` passed.
- **Passed** FINAL01: `make ci-full` passed with 88.6% coverage. In a disposable checkout, dropping each of the three arrows from the guide separately failed `make test-example` with the missing caller.
- **Passed** FINAL02: Read the English and Portuguese starter guides. Inspected Day 2, first feature and internals at 1366 by 768. The copied map rendered with two nodes and one edge in a generated portal. Its hand-written module built offline and reported exactly one checked arrow.
