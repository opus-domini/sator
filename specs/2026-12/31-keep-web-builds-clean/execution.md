<!-- faber:execution v8 en -->

# Execution — keep web builds clean

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:8d7503ff4219a55323babbb51f7a95710d1e32e99da5f73f319367175a0cbb58
     plan.md sha256:b75d0383d4ecaf8cba15aefe11b17b63d57bbcb96ee19a3e7947eafd46182393 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Keep embedded build output disposable | 8 of 8 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Keep embedded build output disposable

- [x] M01.TASK01: Change the web and base assets in `internal/templates` and the file map in `render.go` · [EV-001](#ev-001)
- [x] M01.TASK02: Remove the redundant build in `internal/scaffold/generator.go` and test next steps · [EV-001](#ev-001)
- [x] M01.TASK03: Cover rendering in `render_test.go` and the native lifecycle in `scripts/test-generated.sh` · [EV-001](#ev-001)
- [x] M01.TASK04 (IMP-01): Update the generated guides and `docs/stacks/go-recipes.md` · [EV-003](#ev-003)
- [x] M01.VAL01 (AC-01): Use `make test-generated` to test a clean module and inspect the staged paths · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-02): Use `make test-generated` to check order, assets, cleanup and rebuild · [EV-003](#ev-003)
- [x] M01.VAL03 (AC-03): Run `make ci-fast` with localized rendering, next steps and non-web checks · [EV-001](#ev-001)
- [x] M01.CLOSE01: `make ci-fast` and `git diff --check` pass on the final starter changes · [EV-003](#ev-003)

### FINAL: Final Validation

- [x] FINAL01: Verify all criteria against the final revision · [EV-003](#ev-003)
- [x] FINAL02: Verify that the documentation and the open risks match the result · [EV-003](#ev-003)

## 2. Evidence

### EV-001

**A web service keeps its first commit clean and rebuilds the SPA on demand**

- **Recorded** 2026-12-31 on 35abd50, uncommitted
- **Done** M01.TASK01–TASK04
- **Passed** M01.VAL01: `make test-generated` passed. The web module passed Go tests before npm ran. Git staged the lockfile, `web/public/.gitkeep` and only `.gitkeep` under `internal/ui/dist`.
- **Passed** M01.VAL02: `make test-generated` removed an obsolete asset and left exactly one placeholder after cleanup. Go tests passed again. The `make -n run` trace placed the SPA build before the daemon and `make build` recreated the page and JavaScript without staged-file drift.
- **Passed** M01.VAL03: `make ci-fast` passed with 86.8% coverage. Rendering checks covered English, Portuguese and non-web projects. Next steps included a single fast build.
- **Passed** M01.CLOSE01: `make ci-fast` reported zero lint issues. `git diff --check` passed and `git status --short` contained only this change.
- **Passed** FINAL01: On the last edits `make ci-fast` and `make test-generated` exited 0, including the standalone TypeScript project and Go controls.
- **Passed** FINAL02: `faber docs check --json` returned true. The rendered recipe describes cleanup and the architecture page matches the escape helpers. `make run` includes frontend build time.
- **Observed** M01.VAL01: On the previous starter, `make build-web` followed by `git add -A` staged both a generated index and an asset bundle. Both survived `make clean`.

### EV-002

**Recheck the full-stack layout against the actual build**

- **Recorded** 2026-12-31 on 54b5154
- **Reopened** M01.TASK04, M01.VAL02 ([REV-001](review.md#rev-001)): The Go layout still identifies the wrong web output directory. The lifecycle test did not compare the two guides with the built path.
- **Also reopened** M01.CLOSE01, FINAL01, FINAL02

### EV-003

**Go layout and recipe agree with the staged build**

- **Recorded** 2026-12-31 on 54b5154, uncommitted
- **Repairs** [EV-002](#ev-002)
- **Done** M01.TASK04 ([REV-001](review.md#rev-001))
- **Passed** M01.VAL02 ([REV-001](review.md#rev-001)): `make test-generated` rejected the old layout with the new assertion, then passed after correcting the path. The generated bundle, staging and rebuild use the directory named in both guides.
- **Passed** M01.CLOSE01 ([REV-001](review.md#rev-001)): `make ci-fast` passed with 86.8% coverage and zero lint issues. `git diff --check` passed.
- **Passed** FINAL01 ([REV-001](review.md#rev-001)): `make test-generated` and `make ci-fast` passed after the fix. All three acceptance scenarios ran.
- **Passed** FINAL02 ([REV-001](review.md#rev-001)): `faber docs check --json` passed. The rendered Go layout and recipe both showed `internal/ui/dist` at laptop width. The web build cost remains.
