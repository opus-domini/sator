---
name: faber-implement
description: Executes an approved specs/{YYYY-MM}/{DD}-{slug}/plan.md milestone by milestone on a dedicated branch, requiring real evidence for every checkbox, the project's checks, post-review remediation, and explicit authorization for Git writes. Use when a plan is approved for implementation or when remediating findings from review.md.
---

# Faber Implement

Execute an approved `plan.md` as a living checklist and delivery contract. Never treat the plan as a loose suggestion, and never check off an item without verifiable evidence.

Before storing anything under `.work/`, confirm that Git ignores it, and stop if it does not. `.work/notes/` belongs to the person: never read it as input or write to it.

## Ground rules

Follow the user's instructions first, then repository policy, then the approved plan and these defaults. Separate permission to implement from permission to commit, publish, install or change a running service.

When invoking this skill:

- read `AGENTS.md` and `.faber.json` when present, `specs/README.md`, `plan.md`, and the referenced `spec.md` completely before editing code;
- follow the project's conventions for code, comments, user-facing text and commit messages, and write `plan.md` evidence in the language configured in the project instructions or `.faber.json` (`project.specs_lang`; default `en`);
- check the current branch and `git status --short`; create or resume the branch specified in the plan (never discard, `reset`, or `stash` preexisting user changes);
- execute one milestone at a time in dependency order;
- honor all architectural boundaries declared by the project, style conventions, and public contracts;
- write behavioral tests alongside every change (see the rule below); never comment out, skip or weaken an assertion to make a build pass;
- mark `[x]` only after real evidence exists and was produced after the last edit;
- keep each milestone independently reviewable. Only commit when the user explicitly authorizes it, including review fixes;
- store logs, coverage profiles, scratch scripts, benchmarks, and previews in gitignored `.work/tmp/`, never at the repository root; never read `.work/tmp/previews/` as requirements or copy prototype HTML/CSS into production code, and never stage `.work/`, secrets, binary media or HTML previews in `specs/`, or unrelated files;
- never push, amend a closed milestone, open a PR or deploy without explicit instruction.

## Tests must be able to fail

- Write tests that prove observable invariants, contracts, error paths, negative cases, and real edge cases.
- Include adversarial inputs and edge cases for parsers and validators. Use the project’s own fuzzing or property-test tools when available.
- Never write test theater: tests that exist only to raise line coverage. That means no call whose result is discarded, no test that only reads a field back, and no mock that merely mirrors the implementation.

## When to use a `git worktree`

Work on the standard local branch when only one task is active. Create a sibling worktree outside the repository root at `../.worktrees/<repo>/<slug>` only when one of these four cases applies. Never create it inside the repository: it dirties the working tree and pollutes test discovery and linters.

1. **Parallel execution:** multiple agents or independent workstreams editing the same repository concurrently.
2. **Baseline comparison:** side-by-side benchmarking or regression diagnosis against the default branch.
3. **Urgent hotfix or review with a dirty tree:** switching to another branch without disturbing work in progress.
4. **Clean verification:** building or auditing on a clean checkout without touching local state.

```bash
git worktree add ../.worktrees/<repo>/<slug> -b <branch> <base>
# ... validated work ...
git worktree remove ../.worktrees/<repo>/<slug>
```

## Before the first edit

For formal work run `faber status <id> --json` and `faber plan show <id>`. Compare the plan digest, open items and prior scope to the actual checkout. An unfamiliar document requires human reading. Keep the fast track available for a bounded fix.

1. Read `plan.md` to the end. Recover the scope and design decisions from the existing conversation, PR or records. Compare the approved revision or identified working diff with current files, including additions. Reuse valid authority. A plan alone does not establish approval. If a required decision is missing, pause only the affected work and identify what remains undecided.
2. Verify the starting revision. In a new repository without a first commit, record the initial tree and follow local policy for work on an unborn branch. Never create a baseline commit without authorization.
3. Verify the target branch in the plan; if currently on the default branch and the plan requires a feature branch, create it before the first edit.
4. Resolve the commands in the plan against the project instructions, test runner and CI. Treat missing commands as verification gaps.
5. Check for drift. Correct incidental facts in the plan with a reason and stable IDs. If behavior, ownership or a boundary changes materially, pause that work for the affected scope or design decision. Preserve unrelated progress.

## Work one milestone at a time

For each milestone (`M01`, `M02`, ...):

1. **Implement tasks:** execute each task in order, keeping the codebase buildable and cohesive. Never put disposable scripts or ad-hoc benchmarks among the project's own scripts.
2. **Run validations:**
   - run the checks named in the plan. For a focused test, verify that a matching case passed. Zero matches, skips and successful runner startup do not establish a pass;
   - verify each acceptance scenario. When parsers or validators change, use the repository’s fuzz or property tests if present, otherwise identify the applicable check or record the gap.
3. **Close the milestone:**
   - inspect `git diff --check` and `git status --short`;
   - update checkboxes and concise evidence in `plan.md` (if a validation fails or code is reverted, uncheck back to `[ ]`);
   - run the project’s fast checks after the last edit. Capture the real exit status, tested revision or diff and any failures. Keep logs under `.work/tmp/`;
   - record the phase, tested revision (or explicitly identify an uncommitted diff), exact command, outcome and remaining conditions. CI requires evidence for that revision. Installation needs a running version check. For observation, record the window and qualifying workload;
   - when authorized, stage only the milestone's files including `plan.md` and commit them following the project's convention. Otherwise leave the work unstaged and continue once the needed checks pass. Keep later operational checks open.

## Record evidence after verification

For a recognized plan, select only items actually verified in one milestone. Use the digest of the plan from status. The tested revision identifies a distinct code snapshot.

```sh
faber plan record "$id" --done M01.TASK01,M01.VAL01 --expect "$digest" --phase local --revision "$tested" --evidence "$command_and_result"
```

Use `--dry-run` to inspect the edit. Use `--reopen` instead of `--done` with a reason when evidence is invalidated. Include a previously checked closure when reopening its work. Refresh status after conflicts. Never retry by substituting a fresh digest without inspecting the intervening changes. The CLI records a claim and never executes the supplied text. Review final integrated checks directly in Markdown and run `faber plan check <id>`.

## Session handoff

In the existing plan, conversation or PR, identify the authorized scope and design revision, branch and current diff, checked commands and results, unresolved conditions and next permitted action. Keep private discussion out of public records. On resumption compare that record to the tree. Recheck evidence invalidated by edits.

## Fix review findings

When `specs/{YYYY-MM}/{DD}-{slug}/review.md` returns `CHANGES_REQUESTED` or `BLOCKED`:

1. Read `review.md` completely and list all `BLOCKER` and `MAJOR` findings (`REV-*`).
2. Fix findings on the **same initiative branch** without rewriting history (never run `git commit --amend` on already closed milestones).
3. Add or strengthen tests covering every fixed finding.
4. Repeat the failing check, the project’s fast checks and the integrated checks when the fixes are done.
5. If explicitly authorized, commit the fixes following the project's convention and name the findings each commit resolves, for example `fix(review): reject the inclusive cutoff (REV-001)`. Then hand back for another `faber-review` pass, which appends a `## Re-evaluation` section to `review.md`.

## Final integrated check

After closing the final milestone:

1. Re-read `plan.md` to the end and verify implementation requirements. Report skipped or missing checks. Leave deployment and observation conditions unchecked until separately verified.
2. Run the integrated checks defined by the project and record the result.
3. Inspect `git diff --check` and `git status --short`. Verify authorized commits using `git log --oneline`.
4. Explicitly recommend the next step: run `faber-review` (ideally in a clean, independent context) and `faber-docs` if applicable.

## Final response

Summarize the branch, verified milestones, actual commands and outcomes, outstanding conditions, working tree state and publication status. Distinguish local evidence from remote CI, installation and a running service.
