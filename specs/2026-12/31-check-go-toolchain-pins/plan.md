<!-- faber:plan v8 en -->

# Plan — check Go toolchain pins

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated the full Sator spec cycle and its required permissions in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:b9198185cc49c4114b1b091f5ecca4398d65656dbbe53dc54f15920ea6773c62
     scope sha256:aef681bf83d94e2f3ce1a8666e5f05e2335e31cfd7534414a0dc075b4aca1cb1
     bound sha256:a12a84631eed485b0acdf8f928cc00eb95801689fb9a5e87ce8928f3a362a619 -->

## 1. Summary and Goal

Let a maintainer catch a Go minimum update that missed the local pin, without running project tools.

## 2. Decisions and Parts

### Parts

- **Inspection** — `internal/check` reads the module once. It reports import claims and a toolchain comparison independently.
- **Display** — `internal/cli` prints the per-check status, reason for missing evidence and exact corrections. It retains one JSON document and the existing exit contract.
- **Proof** — Test hand-written modules, generated projects and independent historical expectations. Compare synthetic controls with Go running offline.

### Decisions

#### DEC-01

**Use the module directive as the location of a lower pin finding**

- **Affects** FR-01, NFR-01
- **Decided by** Agent

Use the parsed `go` directive's source line and name the TOML file and key in the message. Decode TOML as data with exact case-sensitive keys. Compare stable releases using `go/version`. Support exact three-part string pins and stable two- or three-part minimums. This applies [REC-01](research.md) and respects [REC-02](research.md) and [REC-03](research.md).

**Alternative** Search for the pin text to supply a second line. Comments, other tables and multiline strings can contain the same text. That could direct someone to edit the wrong setting.

#### DEC-02

**Expose skipped checks separately**

- **Affects** FR-02, RISK-01
- **Decided by** Agent

Every report identifies both checks. A skipped check cannot provide a success or override an independent result. An unusable relevant file makes the report incomplete.

**Alternative** Require both inputs in every module. That would force a particular diagram or tool manager onto projects that use only one.

## 3. Strategy and Order

- **Branch** `feat/go-architecture-audit` at `bf24dfd`

Exercise the absence of a toolchain finding first. Add the comparison, combine statuses, update help and prove the examples in the same milestone to keep the documented output synchronized.

### Open risks

- A valid selector or inherited toolchain may supply a suitable effective release. Review only the two explicit declarations.
- The anonymized replay tests historical detection. It provides no evidence of routine adoption.

## 4. Milestones

### M01: Compare exact pins and expose the scope of both checks

#### M01 Tasks

- M01.TASK01 (IMP-01): Add TOML parsing to `internal/check`, `go.mod`, notices and the lint allowlist
- M01.TASK02: Combine results and cover the CLI, offline controls and bilingual generation matrix
- M01.TASK03 (IMP-02): Update the README, portal, CLI reference, Day 2 guide and proof table

#### M01 Validations

- M01.VAL01 (AC-01): Run `make test-short` on version controls and replay 182 file pairs offline
- M01.VAL02 (AC-02): Run `make ci-fast` on mixed reports and test both outputs with empty PATH
- M01.VAL03 (AC-03): Run `make test-short` on TOML, secrets, symlinks, selectors and size limits

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast`, `make test-portal` and `git diff --check` pass

## 5. Final Validation

### Local

- FINAL01: Run `make ci-full` and verify both checks across 18 snapshots from four projects
- FINAL02: Read the rendered reference and compare the example and limitations to real output
