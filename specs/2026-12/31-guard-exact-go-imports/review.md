<!-- faber:review v8 en -->

# Review — guard exact go imports

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**Diagnostics name the module root and keep its path in the report**

- **Verdict** approved · [EVAL-003](#eval-003)
- **Reviewed** 2026-12-31 on 5759b43
- **Limit** I used stable Linux fixtures. I did not repeat the private inventory in [EV-005](execution.md#ev-005) or simulate concurrent filesystem changes.

### Findings

- [x] [REV-001](#rev-001) (blocker): Deleting one selected node hides an unrelated stale arrow · resolved in [EVAL-002](#eval-002)
- [x] [REV-002](#rev-002) (blocker): One unrepresentable target erases a proven omission in a fully readable source · resolved in [EVAL-002](#eval-002)
- [x] [REV-003](#rev-003) (minor): The root marker runs into the final period of the omission message · resolved in [EVAL-003](#eval-003)

### Criteria

- **Passed** AC-01–AC-05

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-003](#eval-003) Diagnostics name the module root and keep its path in the report | 2026-12-31 on 5759b43 | approved | — |
| [EVAL-002](#eval-002) Independent findings now survive both repairs, with one root label to clarify | 2026-12-31 on 4da4cec | approved | 1 |
| [EVAL-001](#eval-001) A missing node and an unsupported destination each hide independent findings | 2026-12-31 on 0d022d8 | blocked | 2 |

## 2. Evaluations

### EVAL-001

**A missing node and an unsupported destination each hide independent findings**

- **Verdict** blocked
- **Reviewed** 2026-12-31 on 0d022d8
- **Limit** I reviewed a stable Linux checkout and local fixtures. I did not simulate a filesystem changing during inspection or repeat the private inventory.

<!-- faber:reviewed content sha256:28bf7e3b2b9c5e9aef89140bd1ea46ba097819074661cf624b1879af1de02378 after EV-001 -->

#### Findings

##### REV-001

**Deleting one selected node hides an unrelated stale arrow**

- **Severity** blocker
- **Where** `internal/check/diagram.go:193-194,232-233` and `internal/check/imports.go:37-42`

With literal nodes A, B and C for a, b and c, I selected a and b. Only a imported c. The review flagged `B --> C` on line 7 and verified `A --> C` on line 8. Blanking the declaration of A left `unknown_node`, zero checks and zero findings in both languages. Duplicating the ID of A instead had the same effect with `ambiguous_node`. Removing the dangling arrow restored the finding on line 7. Neither the endpoints of that arrow nor the source of b changed.

- **Fix** In an exact review, isolate missing or duplicate IDs when the legend and the rest of the map are unambiguous. Keep independent arrows and selections, leave affected sets incomplete and never infer an omission from an unresolved edge. Test both mutations alongside a stale arrow.

##### REV-002

**One unrepresentable target erases a proven omission in a fully readable source**

- **Severity** blocker
- **Where** `internal/check/exact.go:64-71,90-93`

In both literal layouts, `--exact=cmd/a` reported a missing root import on physical line 2. Adding another production file importing a real package with a 129-byte name left only an `unsupported_import` gap. The module compiled offline. Removing that second file restored the root finding. A separate control lost a short target whether the long one sorted first or last. All source files were readable and the two pairs fit the budget.

- **Fix** Keep the gap and leave the incomplete set uncounted. Preserve provable omissions for representable targets from the fully parsed source, charging them to the shared limit. Test an unsupported target on either side of a supported omission.

#### Criteria

- **Failed** AC-02 ([REV-002](#rev-002)): The root omission disappeared in a compilable module with another destination outside the label grammar. Duplicate imports, a line directive, tests, similar prefixes, unsafe paths and mixed legends behaved as expected in the other controls.
- **Failed** AC-03 ([REV-001](#rev-001)): A selected node removed without removing its arrow cleared the independent evidence. The declared leaf, first import, missing map, duplicate alias under a different ID and unreadable package controls behaved as expected.
- **Passed** AC-01: On the Sator copy, deleting one repeated arrow left ten true summary claims and produced one selected omission on physical line 15. Restoring it restored the report. Reversing selectors kept the order stable, and ordinary and exact reviews both reported the stale arrow in a supported map.
- **Passed** AC-04: With an empty PATH, 21 malformed selections against an absent root returned 64 in both modes. JSON decoded once with empty stderr. Valid selections reached the operational error or the expected report and ignored a named pipe in place of the toolchain file.
- **Passed** AC-05: A directory with 10,000 entries supplied both its arrow and its exact claim, then another source hit the shared limit. All 256 selectors worked. Exactly 512 omissions fit and a 513th caused a gap. Symlinks, nested modules, a source pipe, cancellation and the byte limit supplied no false completion. File digests and modification times stayed unchanged during the copy checks.

#### Checks

I read the changes from `fc61e78^` through `0d022d8` and verified both delegated approvals. The nonempty runner passed `TestExactImports`, `TestNeverOpenFIFO`, `TestCheckExact` and `TestCheckExactUsage`. A temporary Git boundary kept the ignored workspace from interfering with scaffold fixtures after an initial setup failure. `make test-short`, `make ci-fast` (89.1% coverage, zero lint issues), `make test-portal`, `faber adr check 0006`, `faber docs check` and `git diff --check` passed. The compiled mutation controls above checked statuses, counts, line numbers, output and restoration.

### EVAL-002

**Independent findings now survive both repairs, with one root label to clarify**

- **Verdict** approved
- **Reviewed** 2026-12-31 on 4da4cec
- **Limit** I ran local Linux fixtures on a stable checkout. I did not reproduce the private survey in [EV-003](execution.md#ev-003) or concurrent filesystem changes.

<!-- faber:reviewed content sha256:ec3bef11c58e44242af5ae037586cf9982b155e9aa974ebe5b89b14db492b373 after EV-003 -->

#### Findings

- **Resolved** [REV-001](#rev-001): I repeated the deletion and duplicate ID controls from [EV-002](execution.md#ev-002) against the [EV-003](execution.md#ev-003) repair. Both languages retained the stale line 7 arrow and two evaluated claims. Unresolved destinations caused gaps without speculative omissions. The ordinary review still rejected the ambiguous map.
- **Resolved** [REV-002](#rev-002): I rebuilt the synthetic module offline and repeated the [EV-003](execution.md#ev-003) controls. A 129-byte destination before or after the short name retained the supported omission and the gap. A root omission also kept its physical line 2. The affected set counted zero and its findings consumed the shared budget.

##### REV-003

**The root marker runs into the final period of the omission message**

- **Severity** minor
- **Where** `internal/check/exact.go:106`

Selecting the module root produced the sentence `Undocumented direct import of c in ..` in the terminal. The two dots can be read as the parent directory. The scope, structured fields and file location were correct.

- **Fix** Use a distinct phrase such as “the module root” for the root marker in the sentence and retain `.` in the structured paths. Check the displayed message for a root source.

#### Criteria

- **Passed** AC-01: Removing one repeated import arrow on a Sator copy retained ten true summary arrows, produced one omission only for the selected source and restored the original result after reversal. Swapping selectors left the output stable. Both modes retained an independent stale arrow on a supported map.
- **Passed** AC-02: Both literal legends recovered the same first physical root import despite duplicates and a line directive. Test imports and a similar prefix did not count. Mixed mappings and unsafe labels failed. Starter shorthand remained unchanged.
- **Passed** AC-03: I exercised 48 combinations of endpoint errors, declaration order and language, including three declarations for a single ID. Each kept the independent stale finding. The leaf, first import, missing map, alias and unreadable package controls also passed.
- **Passed** AC-04: An empty PATH sufficed. I verified 21 invalid argument lists in both modes against a missing directory, each returning 64 with a single document in JSON mode. A valid selection ignored a toolchain pipe. A 128-byte selector and 256 distinct selectors passed validation.
- **Passed** AC-05: Aggregate sets with 511 through 514 omissions, including an unsupported destination, preserved at most 512 unique findings and left incomplete sets uncounted. The 10,000-entry boundary, byte limit, source pipe, symlinks, nested module and cancellation all passed. Copy checks preserved file digests and modification times.

#### Checks

I read [EV-002](execution.md#ev-002) and [EV-003](execution.md#ev-003) and compared `0d022d8..4da4cec`. I reran `TestExactImports`, `TestDiagramSelection`, `TestNeverOpenFIFO`, `TestCheckExact` and `TestCheckExactUsage` through the nonempty runner. `make test-short`, `make ci-fast` (89.2% coverage, zero lint issues), `make test-portal`, `faber adr check 0006`, `faber docs check` and `git diff --check` passed. Independent compiled CLI tests asserted status, exact counts, restored findings and rejection of a 513th diagram arrow.

### EVAL-003

**Diagnostics name the module root and keep its path in the report**

- **Verdict** approved
- **Reviewed** 2026-12-31 on 5759b43
- **Limit** I used stable Linux fixtures. I did not repeat the private inventory in [EV-005](execution.md#ev-005) or simulate concurrent filesystem changes.

<!-- faber:reviewed content sha256:dcdec38ecdf3400b7f905675709f3c1d20fdc7371bae8d7d5cc7adc5cfd3c0a8 after EV-005 -->

#### Findings

- **Resolved** [REV-003](#rev-003): I reproduced `Undocumented direct import of c in ..` on `4da4cec`. With the [EV-005](execution.md#ev-005) repair, both literal legends yielded `Undocumented direct import of c in the module root.` on physical line 4. The terminal and JSON also named the root as a destination and in the missing node diagnostic. The `exact`, `from` and `to` fields retained `.`.

#### Criteria

- **Passed** AC-01: Removing `CHECK --> SAFEFS` left ten true summary arrows and one selected omission at `internal/check/check.go:15`. Restoring it recovered the original report. Reversing three selectors kept the output stable, and both modes kept two stale arrows.
- **Passed** AC-02: English and Portuguese maps with two commands gave the same source and target paths, overview lines and physical import lines. Duplicates, test files, a similar module prefix and a line directive did not distort the findings. The parser tests rejected unsafe labels and conflicting legends and verified starter shorthand.
- **Passed** AC-03: The declared leaf passed until its first module import. Missing and duplicate root nodes retained the independent stale arrow and command omission. Unreadable source and a missing map prevented success, including the CLI control with a valid toolchain pin.
- **Passed** AC-04: Eight invalid argument lists against an absent directory returned 64 in both output modes. Each JSON error decoded once. Valid selections ignored a toolchain pipe with an empty PATH. The CLI tests also exercised the matching check, argument order and excess selectors.
- **Passed** AC-05: The source tests rejected partial evidence for symlinks, a pipe, a nested module and exhausted budgets. Cancellation returned an error and incomplete sets shared the 512 omission limit. File hashes and modification times stayed unchanged across the compiled comparisons.

#### Checks

I verified the delegated approvals and reviewed `4da4cec..5759b43` against [EV-004](execution.md#ev-004) and [EV-005](execution.md#ev-005). The nonempty runner passed `TestExactImports`, `TestDiagramSelection`, `TestNeverOpenFIFO`, `TestCheckExact` and `TestCheckExactUsage`. A Go overlay ran the new test against `4da4cec` and failed only the root diagnostic subtest. I compared both binaries offline, checking status, text and every JSON field outside the message changes. `make test-short`, `make ci-fast` (89.3% coverage, zero lint issues), `make test-portal`, `faber adr check 0006`, `faber docs check` and `git diff --check` passed.
