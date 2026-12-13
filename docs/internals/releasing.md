# Releasing Sator

This process publishes the generator. [Existing projects own their generated files](adr/0001-starter-ownership.md).

```mermaid
flowchart LR
  accTitle: From a release pull request to signed downloads
  accDescr: A maintainer reviews a release pull request. Publishing waits for successful CI on the merged commit. A tag identifies the source for the signed downloads.
  PR("Review version<br/>and changes"):::entry --> CI("Verify CI on the<br/>merged commit"):::gate
  CI --> TAG("Create tag<br/>and release"):::entry
  TAG --> DL("Package and sign<br/>downloads"):::done
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc
  classDef gate fill:#302d60,stroke:#a6a1ff,color:#f8fafc
  classDef done fill:#10433f,stroke:#3dd9ae,color:#f8fafc
```

## Review the candidate

1. Use Conventional Commits. [Prepare Release PR](https://github.com/opus-domini/sator/actions/workflows/release-pr.yml) keeps the proposed version, manifest and changelog together.
2. Inspect the release notes and generated output. Run `make ci-full release-check`. For local packages and SPDX inventories, install GoReleaser and Syft and run `make release-snapshot`. This replaces `dist/` locally.
3. Wait for both required PR checks. Merge the Release Please PR with its `autorelease: pending` label intact.

## Verify the result

[Publish Release](https://github.com/opus-domini/sator/actions/workflows/release.yml) waits for a successful push CI run on the exact merge commit. Release Please creates the tag and release. GoReleaser builds four archives and an SPDX inventory per archive. Cosign signs the SHA-256 list using GitHub Actions identity.

Compare the tag with the merged commit, [verify the signature and archive](../getting-started/installation.md#verify-the-signature), then check `sator version --json` and generate both starters.

## Recover an interrupted publication

Check the failed job first. If the merge is valid and CI passed, run **Publish Release** manually on `main` using the full current `main` SHA for `release_sha`. The workflow resolves the release commit from the manifest and rejects an existing tag that points elsewhere. Verify the downloads again. Ship code changes under a new version.
