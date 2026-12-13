# Security policy

## Report privately

Use [GitHub private vulnerability reporting](https://github.com/opus-domini/sator/security/advisories/new). Keep exploit details, credentials and private repository data out of public issues and pull requests.

Include the output of `sator version --json`, your OS and architecture, the affected starter or installer, reproduction steps using a disposable directory and the impact you observed. Redact secrets and private paths.

## Supported versions

We address issues on `main` and ship fixes in a new release. Use the latest release. Teams own previously generated applications and need to apply relevant fixes to those repositories themselves.

## Scope and trust

- Generate into a new directory under a trusted parent. Review the files with `--dry-run --json`. Passing `--force` can replace files in an existing directory. Sator writes individual files atomically, so a failed run can still leave partial output.
- Sator runs Git by default to initialize the project and runs the installed Faber CLI only with `--with-faber`. Use a trusted `PATH`. Review generated scripts and dependencies before building.
- The installer checks the downloaded archive against the SHA-256 list from the same release. [Verify the signature](docs/getting-started/installation.md#verify-the-signature) to authenticate that list separately. Each archive has a matching SPDX software bill of materials.
