# ADR 0003 — Confined atomic writes for generated trees

- **Status:** Accepted
- **Date:** 2026-12-13

## 1. Context

A scaffolder creates dozens of nested files, scripts and CI definitions inside a user-selected directory, sometimes with `--force` against an existing checkout. Naive `os.WriteFile` calls can follow symlinks outside the target directory, leave truncated files on I/O failure or overwrite an unrelated stack by mistake.

## 2. Decision

Confine all writes inside `internal/safefs` using Go's `os.OpenRoot` anchored at the target directory:

- Walk every ancestor directory with `root.Lstat` and reject symlinked directories or non-directory ancestors before creating subdirectories.
- Reject overwriting leaf symlinks or directories.
- Write each file to a `crypto/rand`-suffixed temporary file created with `O_CREATE|O_EXCL`, apply explicit permissions via `f.Chmod` and publish it via `root.Rename`.
- Before writing under `--force`, reject cross-stack targets (a Go scaffold over `package.json` or a TypeScript scaffold over `go.mod`).

## 3. Alternatives considered

- Checking `filepath.Clean` against string prefixes is vulnerable to symlink traversal inside the target tree.
- Staging the entire tree into a temporary directory and renaming the root fails across mount points and does not work for `--force` updates in an existing directory.

## 4. Consequences

Sator cannot escape the chosen destination directory through symlinks and never leaves half-written individual files. Because files are published one by one inside the target, an interrupted batch can still leave completed earlier writes on disk; users inspect or clean the target directory before retrying.

[How Sator works](../architecture.md) · [ADR Index](./)
