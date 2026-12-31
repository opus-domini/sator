<!-- faber:research v8 en -->

# Research — check Go import claims

- **Examined** 2026-12-31 on 6d8ad4f

## 1. Answer

**Which Go architecture claim can Sator verify after a team edits a starter?**

An explicitly documented direct import can be contradicted by source. The generated overview names packages and distinguishes solid arrows from wiring. In a project with a much larger diagram, two arrows survived a refactor that removed their imports. One still appeared in tests. A tool that checks the same graph for equality after handoff would also report legitimate omissions.

- **Limit** Only one evolved checkout in the sample retained this exact diagram. These are historical observations, not a measurement of developer adoption or time saved.

## 2. Recommendations and Open Points

- REC-01 (REF-01, REF-02): **Adopt** — Compare solid arrows with direct non-test imports
  - An overview with 45 direct claims had 45 supporting imports before the change and 43 after it. Both contradictions remained after 21 further edits of the page.
  - Against: A team may intentionally use other conventions. Require explicit semantics and identify every unverified scope.

- REC-02 (REF-01): **Keep** — Enforce complete graph equality only in the generator tests
  - The generator controls both sides of its comparison. A team can choose which relationships to illustrate after handoff.

- REC-03 (REF-02): **Defer** — Do not infer project-wide rules from the shape of one starter
  - An undocumented import may be intentional. Native lint settings and tests remain authoritative.

## 3. Sources

- REF-01: Sator source at 6d8ad4f, `internal/templates/assets/base/docs/architecture/overview.md.tmpl`, `TestRenderProjectArchitectureOverviewAllCombinations` and ADR 0001.
- REF-02: Local source and Git history inspection on 2026-12-31. Anonymized because the source project is private.

## 4. Evidence

Checked the sole titled Go import diagram against direct import strings in the source package at three revisions. Compared the last revision before a change in composition, the first revision after it and a later snapshot. Counted only plain solid arrows. A matching line in a test was recorded separately.

| Snapshot | Solid arrows | Supported | Test only | No direct import |
|---|---:|---:|---:|---:|
| Before the refactor | 45 | 45 | 0 | 0 |
| After the refactor | 45 | 43 | 1 | 1 |
| 483 first-parent commits later | 45 | 43 | 1 | 1 |

The two dashed relationships are outside the counts. The same two contradictions persisted. Repeated snapshots of them are not additional discoveries.
