<!-- faber:execution v8 en -->

# Execution — discover go import coverage

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:b40b3bb508b2cb3d8611cadb020ba33cccc574259598122980bf9048d47126f0
     plan.md sha256:b5eaa6647bf4ea28bb91e4132f2ce2bb802921f3ef1e15c75b769115bb0cfbc2 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Discover module imports and their representation on one page | 7 of 7 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Discover module imports and their representation on one page

- [x] M01.TASK01 (IMP-01): Implement and test inspection in `internal/check/{inspect,inspect_test}.go` · [EV-001](#ev-001)
- [x] M01.TASK02 (IMP-02): Register and test the command and guidance in `internal/cli/` · [EV-003](#ev-003)
- [x] M01.TASK03 (IMP-03): Update the README, docs landing page, Day-2 guide, CLI reference and architecture pages · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01, AC-02): Run `TestInspect` with the nonempty test runner · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-03): Run `TestInspectBoundaries` and `TestInspectCommand` through the nonempty test runner · [EV-001](#ev-001)
- [x] M01.VAL03 (AC-01, AC-02, AC-04): Run `TestInspectCommand` and exercise the built binary with an empty PATH · [EV-003](#ev-003)
- [x] M01.CLOSE01: `make ci-fast` and `git diff --check` pass · [EV-003](#ev-003)

### FINAL: Final Validation

- [x] FINAL01: Verify all eleven local modules with the built binary · [EV-003](#ev-003)
- [x] FINAL02: Run `make test-portal` and inspect the rendered guide and CLI reference · [EV-003](#ev-003)

## 2. Evidence

### EV-001

**Discover packages and distinguish depicted imports from checked claims**

- **Recorded** 2027-01-01 on 76988f2, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01: TestInspect passed via scripts/go-test-nonempty.sh. A variant repeated a root import, an isolated leaf stayed visible and an unscanned target contributed an outgoing pair. Duplicate and stale arrows yielded three checks and one depicted pair.
- **Passed** M01.VAL02: TestInspectBoundaries and TestInspectCommand each ran once with the nonempty runner. Verified missing, unresolved and symlink pages, a broken unrelated source, cancellation, invalid selectors, JSON nulls, failed output and distinct usage and operational errors.
- **Passed** M01.VAL03: TestInspectCommand and the built CLI ran with an empty PATH. Stale claims exited 0 in inspect and 1 in check. A 2,048-package module offered a preview up to 255 destinations, withheld it at 256, 513 and 2,047, and refused one more package without emitting rows.
- **Passed** M01.CLOSE01: make ci-fast passed with 91.9% coverage and 19 exact checks. Restored the one-arrow help hint after TestCheckOnly and TestCheckToolchainCoverage failed, then split the proof table by package after TestDocsReferences failed. git diff --check passed.
- **Passed** FINAL01: With the built binary, two identical JSON runs and a text run per local module matched an independent Go import inventory on 345 packages and 1,396 pairs. Verified the two diagrams separately, all 24 suggested commands and eleven temporary exact trial maps. No changes to target projects.
- **Passed** FINAL02: make test-portal and faber docs check passed. Read the rendered Day-2 guide, CLI reference and both architecture pages via agent-browser. TestDocumentedWorkflow compared the full generated module output to the guide.

### EV-002

**Give a useful action when no diagram can fit**

- **Recorded** 2027-01-01 on e2b3ab3
- **Reopened** M01.TASK02, M01.VAL03 ([REV-001](review.md#rev-001)): A module without any scanned destinations or page and too many targets for a preview printed an empty heading.
- **Also reopened** M01.CLOSE01, FINAL01, FINAL02

### EV-003

**Cover the preview limit even with no scanned destination**

- **Recorded** 2027-01-01 on e2b3ab3, uncommitted
- **Repairs** [EV-002](#ev-002)
- **Done** M01.TASK02 ([REV-001](review.md#rev-001))
- **Passed** M01.VAL03 ([REV-001](review.md#rev-001)): TestInspectCommand failed on the empty action list before the repair and passed afterward via the nonempty runner. A lone source with 256 unscanned targets points to the one-arrow help example. With one target it offers a working map and uses singular labels.
- **Passed** M01.CLOSE01 ([REV-001](review.md#rev-001)): make ci-fast, git diff --check and faber docs check passed after the CLI repair.
- **Passed** FINAL01 ([REV-001](review.md#rev-001)): Repeated both output modes, the 24 commands and eleven exact pages across the eleven modules. The independent counts still matched. Repeated the 2,048-package map limits and refused an extra package.
- **Passed** FINAL02 ([REV-001](review.md#rev-001)): make test-portal passed. Reopened the Day-2 guide, CLI reference and architecture pages in agent-browser and checked the rendered table and counts.
