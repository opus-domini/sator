<!-- faber:requirements v8 en -->

# Requirements — quote Go module directory errors

- **Track** standard (compact)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2027-01-01
- **Source** Hugo authorized Codex in chat on 2027-01-01 to decide and run each Faber cycle using local project reviews

<!-- faber:approval
     reviewed sha256:7a1ccf1183f2eaaed5855956fd614f05e8366d97bf725c4b63a1c86760d58b67
     bound sha256:bb5166e81b2d1d18203b6cae6577e9ca3787f904eeabb6aac132b09532473013 -->

## 1. Problem and Scope (Including Out of Scope)

A diagnostic can put a control character from the selected directory directly on the terminal. The [earlier finding](../01-trace-affected-go-packages/review.md#rev-002) showed that correcting the common cause changes the messages of several commands. This scope explicitly covers those messages.

- G-01: Make a failed module open readable, safe and consistent across Go inspections.
- G-02: Keep useful causes, operational status and successful results.
- NG-01: Leave filesystem access, module selection, generated applications and other errors unchanged.

## 2. Requirements (FR / NFR)

- FR-01 (G-01): For a missing, inaccessible or non-directory module root, show the selected directory once, quoted with controls and invalid bytes escaped. Do not append an absolute path derived from the current directory. Include the failing side in a comparison. See [REC-01](research.md).
- FR-02 (G-01, G-02): Apply the same rule to `check`, `inspect`, `map`, `review`, `why`, `impact` and `affected`. Preserve exit 1, empty human stdout and the single operational error JSON envelope on stdout with no stderr. See [REC-02](research.md).
- NFR-01 (G-02): Preserve the underlying filesystem cause and successful outputs. Keep the directory policy in the shared opener and remove full-message quoting in `affected`.

## 3. Acceptance Criteria

- AC-01 (FR-01, FR-02): Identify failing roots once
  - Given regular files, absent paths and paths through a file, with ordinary and unusual names
  - When selecting them in each command, on both sides where available
  - Then the human message stays on one line, matches the decoded JSON message and identifies the selected path once
  - And the streams, failing side and operational exit remain correct

- AC-02 (FR-01, NFR-01): Keep causes useful
  - Given a missing path, a non-directory and a directory whose permissions deny opening
  - When the filesystem and the module opener report the error
  - Then the caller can still match the cause where the operating system enforces it
  - And successful queries still return the same evidence in both formats

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01 (FR-01, NFR-01): **Opening** — Preserve the filesystem reason and format the directory at the module boundary.
- IMP-02 (FR-02, NFR-01): **CLI** — Exercise all callers and remove command-specific error rendering.
- IMP-03 (FR-02): **Docs** — Describe the operational message and stable machine fields.

- RISK-01: A consumer may parse the old, duplicated error text.
  - Mitigation (FR-02): Document the use of the error code and exit status.
- RISK-02: Removing the path error also drops its useful cause.
  - Mitigation (NFR-01): Verify missing, inaccessible and non-directory failures through error matching.
