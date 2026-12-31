<!-- faber:requirements v8 en -->

# Requirements — keep web builds clean

- **Track** standard (compact)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated the full Sator spec cycle and its required permissions in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:e8c24876ef9d1a0e869bc92612035cea15154f34d1acd9f7ec2414e81e70f346
     bound sha256:87c175cb55b3f06d9ab4d3220920e03ae484afd0042bdb41719ef3fabb49b6a7 -->

## 1. Problem and Scope (Including Out of Scope)

Vite writes into `internal/ui/dist`, replacing a generated HTML page that Git can track. The starter ignores `web/dist` instead. The suggested first commit can include the bundle. Running a service can serve an old page while `make clean` leaves that build behind.

- G-01: A fresh Go web service builds from source and keeps generated assets out of version control.
- NG-01: Leave existing repositories, standalone TypeScript and Go starters without a web UI alone.

## 2. Requirements (FR / NFR)

- FR-01 (G-01): Let Go compile from a clean checkout before building the frontend. Keep the npm lockfile eligible for version control and ignore built assets.
- FR-02 (G-01): Build the actual SPA before running or shipping a web service. Clean the bundle without breaking the next Go build.
- NFR-01 (G-01): Preserve native tooling, localized starter guidance and the non-web workflow.

## 3. Acceptance Criteria

- AC-01 (FR-01): Only a placeholder enters Git under the output directory
  - Given a freshly generated web service
  - When its Go module is tidied and its packages tested before a web build
  - Then Go can embed the directory
  - When the SPA is built and the project staged
  - Then Git includes the lockfile and only a placeholder under the output directory

- AC-02 (FR-02): Rebuild before use and remove stale assets
  - Given a web service with a built bundle and an obsolete asset
  - When the developer cleans and tests the service
  - Then both the old page and the obsolete asset are gone and Go tests pass
  - When the developer runs or builds the service
  - Then the web build precedes Go and produces a nonempty page and compiled assets

- AC-03 (NFR-01): Keep the workflow specific to the selected stack
  - Given Go web starters in English and Portuguese and a Go project without a web UI
  - When Sator renders the files and next steps
  - Then the web guides describe the new lifecycle without a redundant first build
  - And the other project needs no web files or web build

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01 (FR-01, FR-02, NFR-01): **Docs** — Update the Go web recipe, agent guidance and generated quickstart.

- RISK-01: Emptying the Vite output may erase the only file Go can embed.
  - Check (AC-01, AC-02): Exercise a fresh starter before build, after build and after cleanup.
