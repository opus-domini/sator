<!-- faber:research v8 en -->

# Research — show Go review candidates in CI

- **Examined** 2027-01-01 on a5a3fe2

## 1. Answer

**When import counts stay the same, what can the pull request summary tell the reviewer?**

Show the changed Go packages and a few unchanged packages that import them. A trial merge of this branch over c96b09f showed no changed import pairs and eleven verified arrows on each side. Yet thirteen non-test Go files changed in `internal/check`, `internal/cli` and `internal/safefs`. Both `cmd/sator` and `internal/scaffold` import changed packages.

- **Limit** The reviewer gets a place to start. An edit can be just a comment, an import can span incompatible build variants and an unchanged package may never use a changed function.
- **Limit** There is a cost to scanning the same two trees twice. In the local history replay the second query took a median of 42 ms and less than one second in the slowest comparison. Hosted runners may differ.

## 2. Recommendations and Open Points

- REC-01 (REF-01, REF-02): **Adopt** — Add a separate, advisory list to the existing job
  - The two inputs already exist during the report. Keep each CLI question independent. Only the pull request job needs both answers together.

- REC-02 (REF-02, REF-03): **Adopt** — Keep the first three package names and indicate omitted counts
  - Among the 278 historical comparisons with production edits, 82 changed more than three packages. Another list could be even longer. In 148 comparisons more than three unchanged packages imported changed code. Follow the existing display convention and leave locations and full lists to the local command.

- REC-03 (REF-01, REF-03): **Keep** — Preserve usable evidence on failure
  - An unusable second report should leave a new diagram contradiction visible. Treat missing candidate evidence separately from an empty result.

## 3. Sources

- REF-01: Compared tracked copies of c96b09f and a local two-parent merge with a5a3fe2 on 2027-01-01. Ran `.github/scripts/review-imports.sh` and compared its summary with `sator affected --json` on those copies.
- REF-02: [Production edit replay](../01-trace-affected-go-packages/execution.md#ev-003) on 2027-01-01. Counted entries in `changed` and `importers` across 881 comparable pairs and measured wall time per local invocation. First-parent comparisons cannot show what people would decide in a live review.
- REF-03: `.github/workflows/ci.yml`, `.github/scripts/review-imports.sh`, `scripts/test-pr-review.sh` and the [earlier evaluations](../01-summarize-go-reviews-in-ci/review.md) at a5a3fe2. The existing report precedes the required checks and allows bounded package names but excludes arbitrary filenames and module text.
