<!-- faber:plan v8 en -->

# Plan — summarize Go reviews in CI

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2027-01-01
- **Source** Hugo delegated the full Sator spec cycle in chat and authorized this roadmap on 2027-01-01

<!-- faber:approval
     reviewed sha256:95780a98a64f6694362abf743909d2f052dacc3a97a62b771e4aa1d6f5c08a15
     scope sha256:53d16adb3d7c8ce75b0bd471ebba9b98f79bdbdac38d5c961c0d297ae81ce172
     bound sha256:61730788e4165261b98f7af6572344e2aed94748b40477cec6aa24ea68b8ded5 -->

## 1. Summary and Goal

Put a small advisory report in the Sator pull request job. Use the same JSON that a maintainer can inspect on a workstation.

## 2. Decisions and Parts

### Parts

- **Selection** — The workflow supplies the event IDs. A Bash helper checks the proposed merge and its two ordered parents before extracting tracked files.
- **Reporting** — The helper consumes the JSON from the locally built CLI with jq. It emits fixed labels, validated counts and a bounded sample of package pairs. The workflow handles an unavailable result explicitly.
- **Evidence** — A disposable repository supplies real merge objects and a fixture for each important outcome.

### Decisions

#### DEC-01

**Compare the target branch with the proposed merge**

- **Affects** FR-01, FR-02, NFR-01
- **Decided by** Agent

Check out the merge to a depth of two and require the event's parent identities. Read snapshots independently of any generated files in the runner. Keep all Git and Markdown handling outside the CLI.

**Alternative** Comparing the two tips can attribute unrelated mainline changes to the contributor. Reviewing a dirty CI directory can count files produced by previous steps.

#### DEC-02

**Keep the verdict advisory during evaluation**

- **Affects** FR-02, FR-03, NFR-01, RISK-01
- **Decided by** Agent

Keep the existing tests and exact self-check. Test the helper itself as software. A failure to obtain a review means the summary must explicitly say so. Show the gap to the reader and never copy raw diagnostics into Markdown.

**Alternative** Automatically blocking on every import or announcing a clean review for an unrecognized result would both obscure the evidence. Live reviewers should decide which findings merit policy.

## 3. Strategy and Order

- **Branch** `feat/review-go-architecture` at `3251871`

Exercise a proposed merge locally, integrate the result with CI and explain the evidence needed for wider adoption.

### Open risks

- The pull request builds its own binary. This is feedback for contributors. It is unsuitable as independent attestation.
- Historical runs can show omissions and changed pairs. Only people reviewing current changes can judge whether the feedback helps them.

## 4. Milestones

### M01: Summarize a proposed merge

#### M01 Tasks

- M01.TASK01 (IMP-01): Update `.github/workflows/ci.yml` and add `.github/scripts/review-imports.sh`
- M01.TASK02 (IMP-02): Test snapshot selection and summary rendering in `scripts/test-pr-review.sh` and `Makefile`
- M01.TASK03 (IMP-03): Document usage in the Day-2 guide, architecture page and repository command list

#### M01 Validations

- M01.VAL01 (AC-01, AC-02): Exercise the helper with `make test-pr-review`
  - Use the binary on synthetic merge commits. Control unrelated files, parent order, source failure, regressions, coverage, bounded output, unsafe names and invalid reports. Run ShellCheck and actionlint on the changed scripts and workflow.
- M01.VAL02 (AC-03): Run the documented review on real archives
  - Compare the JSON with source evidence for ten integrated pull requests across two modules. Verify the local recipe, `make docs-check` and `faber docs check`. Keep identifying details of the second project out of public evidence.

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast` and `git diff --check` pass

## 5. Final Validation

### Before the merge

- FINAL01: Run `make ci-full release-check` and `make test-portal` and inspect the rendered guide
- FINAL02: Check tracked branch snapshots and run Faber structural checks on the four specs
