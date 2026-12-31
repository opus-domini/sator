<!-- faber:review v8 en -->

# Review — keep go import maps readable

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**Six distinct outside destinations rotate the preview and preserve every import claim**

- **Verdict** approved · [EVAL-001](#eval-001)
- **Reviewed** 2026-12-31 on 822599a
- **Limit** I used synthetic Go modules on Linux. I did not repeat the full sample inventory from [EV-001](execution.md#ev-001).
- **Limit** I measured the local Docsify theme at two viewport widths. Other renderers, fonts and graph shapes can produce different dimensions.

### Findings

No findings.

### Criteria

- **Passed** AC-01–AC-03

## 2. Evaluations

### EVAL-001

**Six distinct outside destinations rotate the preview and preserve every import claim**

- **Verdict** approved
- **Reviewed** 2026-12-31 on 822599a
- **Limit** I used synthetic Go modules on Linux. I did not repeat the full sample inventory from [EV-001](execution.md#ev-001).
- **Limit** I measured the local Docsify theme at two viewport widths. Other renderers, fonts and graph shapes can produce different dimensions.

<!-- faber:reviewed content sha256:9f28d63fb8754776c34df1e4266be08a3eca0e457e8f1ccbf0725c107c704ce7 after EV-001 -->

#### Criteria

- **Passed** AC-01: I compared 39 Markdown and JSON previews against `54424f6` with an empty `PATH`. Five shared destinations stayed in TB despite internal arrows and repeated imports. Six switched to LR. The leaf stayed in TB. All six source orders in `en`, `pt` and `pt-BR` preserved node IDs, pairs and the first file and line.
- **Passed** AC-02: In 144 CLI checks, TB and LR gave identical ordinary and exact reports on clean and changed CRLF pages. Replacing an import exposed the stale arrow in both modes and the new source line in exact mode. Eight unsupported forms returned an error and zero checked claims. Both layouts passed 640 claims at 256 nodes and 512 arrows. One extra node or arrow prevented a preview.
- **Passed** AC-03: I rendered both binaries’ Markdown in `agent-browser` after fonts and transitions settled. The single target kept its 17 px label. At 12 destinations the minimum height rose from 8 to 17 px at 1366 px and from 3 to 15 px at 390 px. At 67 it rose from 2 to 17 px and from 1 to 9 px. The desktop drawing reached 4079 px tall. The CLI reference and day-two guide explain the cutoff, manual rotation, scrolling and scope.

#### Checks

I read `54424f6..822599a` and ran `TestImportMap`, `TestImportMapLayout` and `TestDiagramSelection` through `scripts/go-test-nonempty.sh` in a detached worktree. All matched and passed. They guard the leaf, graph budgets, shared-target cutoff, mutation reports and unsupported syntax. `make fuzz PKG_LIST=./internal/check FUZZ_TIME=2s` passed for `FuzzReadDiagram`. `make ci-fast` passed with 90.2% coverage, zero lint issues and 19 clean claims across eight packages. `make test-portal`, `faber docs check` and `git diff --check 54424f6..822599a` passed.
