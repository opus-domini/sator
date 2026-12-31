<!-- faber:review v8 en -->

# Review — adopt a go import map

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**Explanatory paragraphs preserve imports and competing legends still fail**

- **Verdict** approved · [EVAL-002](#eval-002)
- **Reviewed** 2026-12-31 on bf28765
- **Limit** I tested on Linux with synthetic modules and fresh starters. I did not repeat the private survey or its historical corpus.

### Findings

- [x] [REV-001](#rev-001) (blocker): The command prefix rejects explanatory prose as a competing mapping · resolved in [EVAL-002](#eval-002)

### Criteria

- **Passed** AC-01–AC-04

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-002](#eval-002) Explanatory paragraphs preserve imports and competing legends still fail | 2026-12-31 on bf28765 | approved | — |
| [EVAL-001](#eval-001) A harmless paragraph can erase every verified import | 2026-12-31 on fcaaee9 | blocked | 1 |

## 2. Evaluations

### EVAL-001

**A harmless paragraph can erase every verified import**

- **Verdict** blocked
- **Reviewed** 2026-12-31 on fcaaee9
- **Limit** I ran on Linux with synthetic modules and fresh starters. I did not rerun the private source survey or its historical corpus in [EV-001](execution.md#ev-001).

<!-- faber:reviewed content sha256:0fb54c3e6dbcaaea248fe80973b34ccebc6091c4df2bef61852fff093d881994 after EV-001 -->

#### Findings

##### REV-001

**The command prefix rejects explanatory prose as a competing mapping**

- **Severity** blocker
- **Where** `internal/check/diagram.go:129–137`

I ran `sator new orders --api --storage` in English and Brazilian Portuguese. Each overview passed with four checked imports. I placed `Other packages below the HTTP layer are omitted.` or `Os demais pacotes abaixo de HTTP foram omitidos.` in the next paragraph after its legend. Neither sentence names a command or changes a directory. With that same file, `3a05648` checked all four and exited 0. `fcaaee9` returned `unknown_mapping`, checked zero and exited 1. Replacing the opening with `Some` or `Alguns` restored the original JSON. The substring search also rejected the one-arrow example with the same prose.

- **Fix** Recognize a second command mapping by its mapping syntax in each language. Exercise these benign paragraphs after full and short legends while retaining the conflicting command, public package and arrow controls.

#### Criteria

- **Failed** AC-01 ([REV-001](#rev-001)): Both short maps checked the real import and located the reversal on line 7. Unmapped public nodes and conflicting legends failed correctly. Adding the unrelated paragraph alone prevented the same explicit import from being checked.
- **Failed** AC-04 ([REV-001](#rev-001)): All 128 generated variants passed. The 135 synthetic reports matched the previous JSON and exit codes byte for byte, but both additional full maps with harmless prose changed from clean to incomplete. Inspection left the synthetic trees unchanged and refused source and overview symlinks.
- **Passed** AC-02: The offline help included the exact guide block. In a handwritten module with an empty PATH and no public tree, toolchain config or Faber files, the arrow passed, reversed and passed again. Missing and unrelated overviews pointed to help in human output only.
- **Passed** AC-03: Across 135 combinations of maps, pins and selectors, just the six clean combined reports with a single covered check qualified the first line. Both sole checks were represented. All other headlines matched their expected unqualified form.

#### Checks

I read `git diff 3a05648..fcaaee9` and the approved records, then ran `make ci-full` (88.8% coverage), `make fuzz` (five targets, 15 seconds each), `make test-portal` and `git diff --check 3a05648..HEAD` in a detached worktree. All passed. The non-empty wrapper ran the eight focused tests from [EV-001](execution.md#ev-001). I compared both binaries with an empty PATH and checked file lists, contents and modification times around each synthetic review. Thirty additional bilingual parser cases covered CRLF, reversal, unknown paths, missing mappings and conflicting legends. I followed the rendered reference link to the guide at 1366 by 768. Separate guide mutations to the arrow and the headline each failed `make docs-check`, which passed after restoration.

### EVAL-002

**Explanatory paragraphs preserve imports and competing legends still fail**

- **Verdict** approved
- **Reviewed** 2026-12-31 on bf28765
- **Limit** I tested on Linux with synthetic modules and fresh starters. I did not repeat the private survey or its historical corpus.

<!-- faber:reviewed content sha256:9a3f2ccde8856fc79b7135a816d2f8bab2ebed9cf2d1135e5b53bf5b90327045 after EV-003 -->

#### Findings

- **Resolved** [REV-001](#rev-001): I reproduced the four `TestLegendExplanations` failures on `fcaaee9` and reran the test successfully on `bf28765` after [EV-003](execution.md#ev-003). With the paragraphs from [EVAL-001](#eval-001), fresh English and Portuguese starters retained four checked imports and both short maps retained one. The repair requires a command path and the mapping verb before treating the phrase as a second mapping.

#### Criteria

- **Passed** AC-01: All 60 benign continuations passed, including references to the command itself. All 120 competing commands, public mappings and arrow definitions returned `unknown_mapping` with zero claims. Both languages rejected unused and forward public declarations without a mapping. Reversing a short map with CRLF reported the missing import on line 7.
- **Passed** AC-02: With an empty PATH, the verbatim help and guide example checked one real import in a handwritten module. Reversing and restoring the arrow restored the original report. Only human output pointed to help for missing or unrelated diagrams.
- **Passed** AC-03: Of 180 combined and selected reports, the 12 clean combined reviews with just one covered check named it on the first line. Every other headline stayed unqualified.
- **Passed** AC-04: All 128 generated cases passed. The 180 JSON outputs and exits matched `3a05648`, including explanations that used to trigger [REV-001](#rev-001). Paths, sizes and modification times stayed unchanged during the comparison. The checker refused overview and source symlinks and accepted exactly 2 MiB while refusing one extra byte.

#### Checks

I compared `fcaaee9..bf28765` and the evidence since [EVAL-001](#eval-001). In a detached worktree, `make ci-full` passed with 88.8% coverage, as did all five `make fuzz` targets at 15 seconds each, `make test-portal`, nine focused tests through the non-empty wrapper and `git diff --check 3a05648..HEAD`. I ran binaries built at all three revisions on identical inputs. I followed the rendered reference link to the guide at 1366 by 768. Changing the documented arrow and removing the coverage qualifier each failed `make docs-check` independently. Restoring the guide made it pass.
