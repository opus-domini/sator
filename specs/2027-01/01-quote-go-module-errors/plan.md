<!-- faber:plan v8 en -->

# Plan — quote Go module directory errors

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2027-01-01
- **Source** Hugo authorized Codex in chat on 2027-01-01 to decide and run each Faber cycle using local project reviews

<!-- faber:approval
     reviewed sha256:d06a2330175308ed2f3494436b8b8177972aca5e54b4d70c62635ae8d60b19c5
     scope sha256:7274af47ddf4822dfc0f7a78a0f5524247ffa90f3b391c4560b8eedfffecf48c
     bound sha256:ebebf49b529451662421a498873534af281873a322518ccfd56ec43b6502d423 -->

## 1. Summary and Goal

Keep failed directory selections readable and safe across all seven queries. Preserve the cause and the machine contract.

## 2. Decisions and Parts

### Parts

- **Filesystem** — Return a structured path error for an existing regular file.
- **Module** — Quote the directory as supplied, omitting the repeated absolute path in the operating system's error.
- **Presentation** — Pass through the resulting diagnostic once in every command.

### Decisions

#### DEC-01

**Keep the cause and use one directory label**

- **Affects** FR-01, FR-02, NFR-01, RISK-01, RISK-02
- **Decided by** Agent

Use a standard path error with a non-directory cause in the filesystem helper. At module opening extract a path error's cause before wrapping it alongside the selected name. This implements [REC-01](research.md). Reuse the earlier shared change tested during the consumer query evaluation. Remove that command's local escaping and apply [REC-02](research.md) to all callers.

**Alternative** Sanitizing only the final stream leaves repeated paths and different content in the JSON message. Quoting the entire error can also interfere with readable context.

## 3. Strategy and Order

- **Branch** `feat/go-review-adoption` at `4c9602b`

Reproduce the unsafe diagnostics before changing the implementation. Test error matching independently of how the CLI prints the error.

### Open risks

- Some operating systems disallow unusual names. Use the full corpus on Linux and exercise supported filenames elsewhere.

## 4. Milestones

### M01: Name module roots once and preserve the cause

#### M01 Tasks

- M01.TASK01 (IMP-01): Update `internal/safefs/safefs.go` and `internal/check/check.go` and their tests
- M01.TASK02 (IMP-02): Move the failed-open cases from `internal/cli/affected_test.go` into a shared test
  - Remove the extra rendering in `affected.go`
- M01.TASK03 (IMP-03): Document operational error messages in `docs/reference/cli.md`

#### M01 Validations

- M01.VAL01 (AC-01): Run `TestInspectionDirectoryErrors` through the nonempty runner before and after the correction
  - **Fails if** a command echoes raw controls or additional paths, loses a side, splits a message, mixes streams or changes exit codes.
- M01.VAL02 (AC-02): Run `TestOpenModuleErrors` and `TestOpenDirAndCleanRel`
  - Include `TestOpenDirUnopenableDirectoryNamesPathOnce`. Use the nonempty runner for each.
  - **Fails if** a cause no longer matches, an inaccessible root opens or a regular file is accepted as a directory.

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast`, `make test-pr-review` and `git diff --check` pass

## 5. Final Validation

### Before the merge

- FINAL01: Compare successful human and JSON results with the previous build for all seven commands
  - Exercise invalid names on Linux as well.
- FINAL02: Run `faber docs check` and read the rendered error reference
