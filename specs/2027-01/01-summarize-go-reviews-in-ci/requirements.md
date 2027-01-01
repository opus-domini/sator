<!-- faber:requirements v8 en -->

# Requirements — summarize Go reviews in CI

- **Track** standard (compact)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2027-01-01
- **Source** Hugo delegated the full Sator spec cycle in chat and authorized this roadmap on 2027-01-01

<!-- faber:approval
     reviewed sha256:b64ee67a179b7418e02661901fb73f97eaa3b0bfd2614f4ec0857f815870e9d2
     bound sha256:a0e8b8cf79275d0c4875813a18abd32c2b42bb5e316a698f79c003f157b8286d -->

## 1. Problem and Scope (Including Out of Scope)

[Local review](../01-review-go-import-changes/requirements.md) can show a new import even when a selective diagram passes. A maintainer should be able to see that evidence on a Sator pull request without fetching either revision or reading a full JSON report.

- G-01: Give a reviewer a concise, reproducible account of the proposed merge.
- G-02: Evaluate the workflow with real changes before using it to require a policy.
- NG-01: No comments, write permissions, automatic corrections, new architectural policy, automatic blocking on review outcomes, generated CI changes or new CLI formats.

## 2. Requirements (FR / NFR)

- FR-01 (G-01): Compare tracked trees for the PR base and proposed merge after verifying both parents against the event. Consume `sator review --json` on a successful local build. Keep version selection outside the inspection engine.
- FR-02 (G-01): Show a bounded GitHub Actions job summary that distinguishes source changes, overview findings and lost coverage. Identify import-only reviews and explicitly report an unavailable comparison.
- FR-03 (G-02): Document how to use the report with the [path queries](../01-explain-go-import-paths/requirements.md) and how to measure review value in two projects. Separate retrospective evidence from human adoption.
- NFR-01 (G-01, G-02): Preserve existing CI gates. Keep the report read-only and advisory. Do not interpolate arbitrary filenames, error messages, module names or other uncontrolled text into Markdown. Use only temporary snapshots and clean them up.

## 3. Acceptance Criteria

- AC-01 (FR-01, NFR-01): Compare the intended trees
  - Given two named event commits and their proposed merge
  - When the checkout also contains unrelated changes
  - Then only the archived base and merge trees contribute
  - And missing history, a mismatched event or unreadable source cannot produce a successful verdict

- AC-02 (FR-02, NFR-01): Distinguish the review outcomes
  - Given import changes, new and inherited findings, withdrawn arrows or an absent overview
  - When CI reads the comparison
  - Then the summary distinguishes each outcome without blocking the pull request
  - And lost evidence never appears as a clean review or a repair
  - And hostile filenames, truncated or invalid output and changes beyond the display limit cannot escape into the summary

- AC-03 (FR-03, NFR-01): Make adoption measurable
  - Constraint: Verify the local recipe and at least ten retrospective comparisons on two Go projects. Document review triage and the need for live observations. Preserve starter independence and existing CI jobs.

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01 (FR-01, FR-02, NFR-01): **CI** — Add a read-only report to Sator's pull request job.
- IMP-02 (FR-01, FR-02, NFR-01): **Tests** — Exercise real Git trees and the built binary from a Makefile target.
- IMP-03 (FR-03): **Docs** — Explain the report, controls and day-to-day use.

- RISK-01: A green job can conceal incomplete evidence.
  - Mitigation (FR-02): Distinguish unavailable and incomplete reviews from a completed review with no new findings.
  - Check (AC-01, AC-02): Break the history input, the source and the overview independently.
