# Security policy

## Security model

- **Confined filesystem writes.** Sator writes every generated file through `internal/safefs` using `os.OpenRoot` anchored at the target directory. It walks ancestor directories with `Lstat` to reject symlinks, refuses to overwrite leaf symlinks or directories, creates `crypto/rand`-suffixed temporary files with `O_CREATE|O_EXCL`, applies explicit permissions and renames atomically. Generate under a trusted parent directory and avoid concurrent edits to the target tree.
- **Target protection and partial-batch behavior.** Sator refuses a non-empty target directory unless `--force` is passed. It always refuses a directory that already uses Faber (holds `.faber.json`), so a generated project is never regenerated in place, and it always refuses cross-stack `--force` overwrites (Go over `package.json`, TypeScript over `go.mod`). Review planned paths with `--dry-run --json` first. Individual files are published atomically, so an interrupted write or failed `faber init` can leave earlier files on disk; inspect the target directory before retrying.
- **Execution and `PATH` trust.** Sator transmits no telemetry and never checks for updates over the network. On `--dry-run`, it probes `faber -C . version --json` read-only. On real generation, it runs `git init` (unless `--git-init=false`) and `faber init` from `PATH`. Always use a trusted `PATH` and review generated scripts and dependencies before building. When previewing docs locally with `make docs-serve` or `faber docs serve`, the server binds loopback only; browsers execute portal scripts and load pinned CDN assets.
- **Releases.** The release workflow gates publication on mainline push CI for the exact merge commit, generates per-archive SPDX JSON SBOMs with `syft` and signs the SHA-256 checksums manifest with keyless Sigstore `cosign` via GitHub Actions OIDC. The installer verifies the archive SHA-256 digest against the release checksums; follow the [verification guide](docs/internals/releasing.md#verify-a-downloaded-release) to authenticate the Sigstore signature separately.

## Supported versions

Security fixes land on `main` and ship in the next release. Because Sator generates applications once and hands them off ([ADR 0001](docs/internals/adr/0001-starter-ownership.md)), teams own previously generated repositories and apply relevant template security fixes themselves.

| Version | Supported |
|---|---|
| Latest release | Yes |
| Earlier releases | No. Upgrade to the latest release. |

## Reporting a vulnerability

Please **do not** report security vulnerabilities through public GitHub issues, pull requests or discussions.

Report vulnerabilities privately using GitHub Security Advisories:

- **Advisory form:** https://github.com/opus-domini/sator/security/advisories/new

To help triage and fix the issue quickly, please include:

1. The output of `sator version --json`, plus your operating system and architecture.
2. Clear reproduction steps in a disposable directory or a minimal proof of concept (for example, a symlink traversal path in `safefs`, template injection/escaping flaw, installer verification bug or starter vulnerability). Redact secrets and private paths.
3. Your assessment of potential impact and any suggested remediation.

We will acknowledge your report, investigate and validate the impact, prepare a fix and coordinate disclosure through the GitHub Security Advisory once a patch is ready.
