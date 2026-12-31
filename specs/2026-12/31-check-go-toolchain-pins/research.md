<!-- faber:research v8 en -->

# Research — check Go toolchain pins

- **Examined** 2026-12-31 on bf24dfd

## 1. Answer

**When is a difference between a Go module and its mise pin worth a finding?**

An exact Go release below the module's stated minimum is actionable. Three projects raised their minimum and later caught up the pin. One snapshot used a newer release that already satisfied the module. A rule that demands exact equality would report that working combination.

- **Limit** These are local histories and isolated toolchain controls. We did not measure actual build failures or developer time.
- **Limit** Other mise files, inherited settings and automatic Go toolchain selection can change what runs.

## 2. Recommendations and Open Points

- REC-01 (REF-01, REF-02, REF-03): **Adopt** — Compare the root mise Go pin against the module minimum
  - Five of 182 comparable snapshots had a lower pin. All three independent episodes ended when the repository updated its pin.
  - Against: Automatic toolchain selection may still build the code. Identify the two declarations and leave the effective runtime out of the verdict.

- REC-02 (REF-01, REF-02): **Reject** — Do not require exact equality or enforce Sator's own version
  - A later patch passed the local control. The module author chooses the supported minimum.

- REC-03 (REF-01): **Defer** — Leave selectors and inherited tool configuration to mise
  - The reproduced cases all used a string naming one specific release.

## 3. Sources

- REF-01: Local Git history survey on 2026-12-31. Counts are anonymized because the sample includes private projects.
- REF-02: Offline test on 2026-12-31 with the Go distributions for Linux amd64 listed below, a scratch module and no project code.
- REF-03: Go 1.27.5 source, `src/cmd/go/internal/gover/version.go` (`GoStrictVersion`) and `src/go/version/version.go` (`Compare`). Sator writes both declarations in `internal/templates/assets/base/`.

## 4. Evidence

For each of eleven local repositories with a root `go.mod`, selected up to 120 first-parent revisions that changed `go.mod` or `mise.toml`. Read the two files at each revision. Python's TOML parser and a numeric tuple comparison gave the independent expectation. Ten repositories had at least one comparable pair. A second consecutive revision with the same lower pin belongs to the same episode.

| Exact pin relative to minimum | Snapshots | Distinct projects |
|---|---:|---:|
| Equal | 176 | 10 |
| Higher | 1 | 1 |
| Lower | 5 | 3 |

The lower pins lasted roughly 80 seconds, nine and a half hours and almost eight days between recorded commits. These durations describe repository history only.

With `go 1.26.5` in a scratch module, `go list -mod=readonly -m` returned 1 under Go 1.26.4 and 0 under both Go 1.26.5 and Go 1.26.6. The control used `GOTOOLCHAIN=local`, `GOWORK=off`, `GOPROXY=off` and `GOENV=off`. Sator itself must never invoke any of these tools.
