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
- [x] M01.TASK04 (IMP-01): Update the generated guides and `docs/stacks/go-recipes.md` · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01): Use `make test-generated` to test a clean module and inspect the staged paths · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-02): Use `make test-generated` to check order, assets, cleanup and rebuild · [EV-001](#ev-001)
- [x] M01.VAL03 (AC-03): Run `make ci-fast` with localized rendering, next steps and non-web checks · [EV-001](#ev-001)
- [x] M01.CLOSE01: `make ci-fast` and `git diff --check` pass on the final starter changes · [EV-001](#ev-001)

### FINAL: Final Validation

- [x] FINAL01: Verify all criteria against the final revision · [EV-001](#ev-001)
- [x] FINAL02: Verify that the documentation and the open risks match the result · [EV-001](#ev-001)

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
