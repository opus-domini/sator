<!-- faber:requirements v8 en -->

# Requirements — review after handoff

- **Track** standard (compact)
- **Status** approved
- **Decided by** Codex (delegated by Hugo Andrade)
- **Date** 2026-12-31
- **Source** Hugo delegated the full Sator spec cycle and its required permissions in the 2026-12-31 conversation

<!-- faber:approval
     reviewed sha256:1c3058dde1b284f290ec1475d7d7ab74c3b7bff26a0c79ffa6fe0226ff54097e
     bound sha256:c96e56d2f1d349823dab4610c1af59366c75741999ea902c9158aefb186e1df1 -->

## 1. Problem and Scope (Including Out of Scope)

The example service adds a domain used by three packages. Its seven original solid arrows still pass after the feature is added, because the overview omits every new relationship. The existing lesson proves expiry, response keys and the lint boundary. It never shows how to review a change to the documented architecture. A team starting with its own module also needs a concrete example of the expected evidence.

- G-01: Show how to add a useful claim and distinguish a changed dependency from a missing review.
- G-02: Make an optional review discoverable after generation and usable in a hand-written module.
- NG-01: Do not require Sator in application builds, change another team's files, demand exhaustive diagrams or alter the TypeScript service.

## 2. Requirements (FR / NFR)

- FR-01 (G-01): Extend the Go lesson's overview with the real CLI, HTTP and SQLite imports of the new domain. Exercise the exact documented additions.
- FR-02 (G-01): Show a reversed import arrow and a missing overview as different failures with a healthy pin. Prove recovery and preserve the existing application mutations.
- FR-03 (G-02): Explain the optional workflow in English and Portuguese Go starter guides. Provide a tested minimal example for an existing module and explain which claims still need human judgment.
- NFR-01 (G-01, G-02): Keep inspection in Sator's own lesson harness. Preserve independent application builds, linting and tests without Sator or Faber.

## 3. Acceptance Criteria

- AC-01 (FR-01): Verify the new relationships
  - Given a fresh flag service with the feature wired in
  - When the guide's additions enter the overview
  - Then all three new solid arrows agree with production imports
  - And the selected review checks ten arrows with no gaps or findings

- AC-02 (FR-02): Prove the lesson catches two distinct mistakes
  - Given the extended service and a working Go pin
  - When the HTTP to domain arrow is reversed
  - Then the review exits 1 with the two specific packages in the finding
  - When the overview is absent
  - Then the selected check exits 1 for no coverage while the pin check passes
  - And restoring the overview recovers the original clean result

- AC-03 (FR-03): Start from an existing module
  - Given an existing Go module without a Sator or Faber history
  - When a maintainer copies the minimal map from the guide
  - Then the selected review verifies its real arrow and catches a reversal
  - And both starter languages describe optional review and the limits of a clean result

- AC-04 (NFR-01, FR-02): Keep the application independent
  - Given the service with the extended map
  - When its native checks run without Sator or Faber
  - Then they pass and the lesson still detects the deadline, response key and import violations

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01 (FR-01, FR-02): **Code** — Extend the flag-service lesson and verify its controls.
- IMP-02 (FR-03, NFR-01): **Docs** — Update the feature, adoption and generated Go guides and test the examples.

- RISK-01: A demonstration might pass for the wrong reason or diverge from the published snippet.
  - Check (AC-01, AC-02, AC-03): Run the actual documented snippets with precise negative controls.
