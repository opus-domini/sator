<!-- faber:review v8 en -->

# Review — check go toolchain pins

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**Lower Go pins are reported even when architecture evidence is missing**

- **Verdict** approved · [EVAL-001](#eval-001)
- **Reviewed** 2026-12-31 on 886a406
- **Limit** The checks ran on Linux amd64 against stable files. I did not test concurrent edits or other platforms.
- **Limit** I replayed copies of the historical samples from [EV-001](execution.md#ev-001). I did not reconstruct the sample selection or measure adoption.

### Findings

No findings.

### Criteria

- **Passed** AC-01–AC-03

## 2. Evaluations

### EVAL-001

**Lower Go pins are reported even when architecture evidence is missing**

- **Verdict** approved
- **Reviewed** 2026-12-31 on 886a406
- **Limit** The checks ran on Linux amd64 against stable files. I did not test concurrent edits or other platforms.
- **Limit** I replayed copies of the historical samples from [EV-001](execution.md#ev-001). I did not reconstruct the sample selection or measure adoption.

<!-- faber:reviewed content sha256:bbd163633b904769983fdf27c1c0935740771e6a91a2b32b26426694f016c562 after EV-001 -->

#### Criteria

- **Passed** AC-01: The lower pin named both releases, the directive line and how to update `tools.go`. Equal and newer pins passed with a different toolchain suggestion. Offline `go list -mod=readonly -m` with a 1.26.5 minimum agreed with the checker on Go 1.26.4, 1.26.5 and 1.26.6.
- **Passed** AC-02: I ran all 16 pairs of per-check statuses with an empty `PATH`. Text and JSON agreed on counts, gaps, findings and exits. Three pairs exited 0. Two skipped checks exited 1. Removing one source file left both an independent stale arrow and a lower pin visible in the incomplete report.
- **Passed** AC-03: Selectors, case variants, decoys and unsupported minimums gave no coverage. Malformed TOML, a directory, a FIFO and three symlinks gave incomplete results. A 2 MiB input passed and one extra byte failed. Tool traps stayed untouched and neither output stream exposed synthetic secret markers.

#### Checks

I read the changes from `bf24dfd` through `886a406` and reproduced the reviewed tree in a detached worktree. `make test-short`, `make ci-full`, `make test-portal` and `git diff --check bf24dfd` passed with 88.4% coverage and zero lint issues. Seven focused tests passed with `scripts/go-test-nonempty.sh` and no skips, including all 128 generated projects. The rendered guide and reference matched the actual text and JSON for a fresh API and storage project. Raising and restoring its minimum produced a finding and restored the clean report.

I exercised 234 version combinations and compared all 182 file pairs against separate TOML decoding and numeric comparisons. Exactly five pins were lower. Five offline runs on each of 18 snapshots returned identical JSON for each snapshot, with two distinct stale arrows and three distinct lower-pin cases. File digests and modification times stayed unchanged across both replays.
