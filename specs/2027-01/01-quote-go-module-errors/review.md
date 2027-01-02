<!-- faber:review v8 en -->

# Review — quote go module errors

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**All seven Go inspections quote the failing root once and preserve its cause**

- **Verdict** approved · [EVAL-001](#eval-001)
- **Reviewed** 2027-01-01 on a5a3fe2
- **Limit** I ran the binaries as a non-root Linux amd64 user. I cross-compiled for Linux arm64 and both macOS architectures without executing those builds.

### Findings

No findings.

### Criteria

- **Passed** AC-01, AC-02

## 2. Evaluations

### EVAL-001

**All seven Go inspections quote the failing root once and preserve its cause**

- **Verdict** approved
- **Reviewed** 2027-01-01 on a5a3fe2
- **Limit** I ran the binaries as a non-root Linux amd64 user. I cross-compiled for Linux arm64 and both macOS architectures without executing those builds.

<!-- faber:reviewed content sha256:518aeacecc2687362c9f9f76fbd577b441b7de7046eb8bb3727d575e8e905793 after EV-001 -->

#### Criteria

- **Passed** AC-01: I tested 627 failed selections in both formats, including both sides of all three comparisons. Each exited 1. Text produced one stderr line and empty stdout. JSON produced one `operational_error` on stdout with the same decoded message and empty stderr. The message named the selected root once, including controls, invalid bytes and relative paths.
- **Passed** AC-02: The filesystem and module tests matched missing paths, regular files and denied access with `errors.Is`. Across all seven commands, 22 successful outputs matched `4c9602b` byte for byte. Sixteen unrelated `affected` error outputs also matched.

#### Checks

I read the full `4c9602b..a5a3fe2` diff and traced all callers of `openModule`. I used `scripts/go-test-nonempty.sh` with a Go test overlay on the earlier code. `TestInspectionDirectoryErrors` rejected 231 diagnostics. `TestOpenModuleErrors` and `TestOpenDirAndCleanRel` both detected the missing non-directory cause. All three and `TestOpenDirUnopenableDirectoryNamesPathOnce` passed on the reviewed tree without skips.

In a detached worktree I used `make build` for both revisions and compared process output and exit status. The failure cases included paths through files, denied directories, links, long names and Unicode separators. All 143 missing-root controls on the earlier binary failed the new message check.

`make ci-fast` passed with 92.4% coverage and 19 direct imports checked. `make test-pr-review`, `git diff --check`, `faber docs check` and `make test-portal` passed. I read the rendered error envelope and both proof rows in `agent-browser`.
