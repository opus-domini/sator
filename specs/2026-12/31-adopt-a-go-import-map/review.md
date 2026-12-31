<!-- faber:review v8 en -->

# Review — adopt a go import map

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**A harmless paragraph can erase every verified import**

- **Verdict** blocked · [EVAL-001](#eval-001)
- **Reviewed** 2026-12-31 on fcaaee9
- **Limit** I ran on Linux with synthetic modules and fresh starters. I did not rerun the private source survey or its historical corpus in [EV-001](execution.md#ev-001).

### Findings

- [ ] [REV-001](#rev-001) (blocker): The command prefix rejects explanatory prose as a competing mapping

### Criteria

- **Failed** AC-01 ([REV-001](#rev-001)): Both short maps checked the real import and located the reversal on line 7. Unmapped public nodes and conflicting legends failed correctly. Adding the unrelated paragraph alone prevented the same explicit import from being checked.
- **Failed** AC-04 ([REV-001](#rev-001)): All 128 generated variants passed. The 135 synthetic reports matched the previous JSON and exit codes byte for byte, but both additional full maps with harmless prose changed from clean to incomplete. Inspection left the synthetic trees unchanged and refused source and overview symlinks.
- **Passed** AC-02, AC-03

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
