---
name: loop
description: 'Execute one approved plan phase autonomously, prove it with a mutation-checked gate, commit locally, and stop. Resolve an explicit plan path, else .claude/plan/*.md, else PLAN.md. Disk state survives context clears. Use for unattended/resumable multi-phase work, finding the next planned phase, or bootstrapping from an existing roadmap. For one-shot work without a plan, implement directly and use commit.'
---

# 10x Loop

The plan and repo hold all resumable state. No phase advances without executed verification evidence.

## The plan file

Before work, load `../_shared/references/plan-format.md` for resolution, fields, eligibility, claims, retries, ids and log. Resolve once (explicit path, else `.claude/plan/*.md`, else root `PLAN.md`) and state the one resolved path before editing. Several private plans carrying `todo`: stop and ask, never choose by mtime or alphabet. None: Bootstrap.

Private `.claude/` plans stay uncommitted: write their durable status after the commit exists, citing its change-id. A tracked `PLAN.md` status update goes in the phase commit.

## Invariants

- One phase per turn, then stop. Only explicit `--chain N` or `--chain all` relaxes this, with bounded consent.
- Never publish: no push, tag, or `make release`, even to fix CI.
- Modify only the phase's named files, except step 3's three exceptions. Record outside defects as new `todo` phases, never fix them inline. No incidental toolchain, dependency or architecture changes; step 4's maintenance phase is the one sanctioned bump.
- Add a direct dependency only when the phase names it; unplanned ones halt for the user's decision. Never expose external dependency types in exported domain signatures.
- No stub, mock, skip, threshold reduction or assertion deletion to reach green. Blocked verification halts with `blocked` status.
- Two gate failures on one diagnosis, or three in all, exhaust the budget. Persist each failure with its diagnosis in `Attempts`, never reset on context clear or session change. Per the shared claim contract, a failure leaves `doing` and `Claimed-by` and stops the turn, unless step 4 repairs or reroutes it in-turn; exhaustion sets `blocked`, quotes failing output and clears claim fields. Hard stops block immediately. Before a second attempt on a recorded diagnosis, write in `Attempts` the premise both fixes assume and quote one command whose output would differ were it false; that check never resets the budget.
- Concurrent sessions require one isolated jj workspace each. Before concurrent work, load `../_shared/references/concurrency.md`; claims isolate phases, not working copies.

## Loop turn

### 0. Open the turn on a fresh change

Before touching files, run:

```sh
jj log -r @ --no-graph -T 'if(description, "described", "undescribed")'
jj diff -r @ --stat
```

Described `@`: `jj new`, even if empty. Undescribed non-empty: decide from the plan:

- Every file within the scope (step 3 exceptions included) of one `doing` phase with `Attempts` set: its unfinished attempt. Resume it, straight to step 4 on the existing diff, when this conversation still holds its claim token or step 1's acquire reclaims it as stale; otherwise stop and say when the claim goes stale. Never rerun step 2 on it: acceptance passing on the leftover diff is not "already satisfied".
- No file within any `doing` phase's scope: `jj new @-` sets the change aside as an undescribed sibling, which jj refuses to push. Report its change-id and that its files left the working copy (`jj restore --from <id>` restores them), then continue.
- Anything else (files of several phases, or of a phase claimed live by another session): stop and report the leftover files.

Otherwise proceed only with empty, undescribed `@`; new edits would silently amend prior work.

### 1. Read state

Read the resolved plan. First return to `todo` every `blocked` phase whose `Blocked-by` phases are all `verified`: drop `Blocked-by` and log `<id> | todo | - | unblocked by <ids> | <refs>`. Then take the first `todo` in file order whose `Depends on` are all `verified`, stating dependency skips; if none, stop naming blockers, including any `backlog` dependency that needs promotion. Stale `doing` recovery follows the loaded claim contract (including its stale window, overrides and legacy claims).

Never invent a phase, label or acceptance criterion. A requested phase absent from the plan is a stop.

Before other work, acquire. No harness exposes a session id and no environment variable holds one: build it from a short label plus the current timestamp and keep it fixed all turn:

```sh
session="loop-$(date +%s)"
token=$(../_shared/references/claim.sh acquire <plan> <phase-id> "$session")
```

Non-zero: lost race; yield to the next eligible phase, editing no other file. On success keep the opaque token all turn for renew/verify; claim release and stale reclaim use the shared protocol, never a hand-written claim. Quote the selected id and its verbatim acceptance command from the plan.

### 2. Confirm the phase is still real

Read scoped files and run acceptance before implementation. Already passing: close as `verified`, log "already satisfied", run step 6's token check and state cleanup, stop without code changes.

For an exported symbol rename, signature change or move, load `../_shared/references/lsp-navigation.md`; run `findReferences` (or function `incomingCalls`) before editing. Confront every site with `Scope`. Outside sites: stop, widen the plan scope or add a `todo` for the missing files; never start a known-incomplete diff. Grep alone cannot verify a common name; absent a language server, produce the prescribed fallback list and label the conclusion `UNVERIFIED:`.

### 3. Implement

Implement only the phase. For bugfixes, first write the test named by `Accept:` reproducing `Repro:` and quote an actual failing assertion before fixing. `no tests to run` or `undefined: TestX` proves no bug. This reproduction is the only test the loop writes itself; broader strategy, coverage and non-bugfix suites go to `tester-agent` using `testing`.

Large work follows user routing (`coder-agent`: non-trivial Go/TypeScript; `fixer-agent`: fully specified mechanical edits). Write each brief per `../_shared/references/delegation.md`. Delegate claims are not evidence; run the gate yourself.

`jj diff --stat` must contain only scoped files, with exactly these exceptions:

- `docs/ux.md` when the phase touches its declared `ui_paths`, to record the screen/component contract.
- The adjacent test covering a scoped source file, never a new test package.
- A new source file beside a scoped one (same package or directory) when a file-length or size limit forces a split: code moves, nothing new is exported, and the phase entry records the file.

Before the gate, lint the changed packages (`make lint`, else `golangci-lint run --new-from-rev=@-`) and fix its findings: most first gate failures are lint on new code.

### 4. Verification gate

First renew: `../_shared/references/claim.sh renew <plan> <phase-id> "$token"`. Non-zero: claim lost; stop and report, never gate another session's phase.

Every applicable item must produce real output:

1. **Clean before measuring.** Remove stale artifacts before counts/benchmarks (`go clean -cache` where relevant, stale `.pyc`, regenerate goldens for comparison only).
2. Run acceptance, then the full repo check: `make ci`, else `make fulltest`, else project test+lint. Quote actual output, never predicted runs. Full checks run once here; red/green iteration uses targeted tests and short `make test`.
3. Test-backed acceptance: deliberately break the fix, run the test, confirm red; restore, confirm green; quote both. A green mutation is vacuous. `jj diff` must show no deliberate breakage left.
4. Any `SKIP` is red; name the test and reason. Run `../_shared/references/floor-guard.sh -r @` and quote its output: exit 0 passes. Exit 1 lists a lowered bar (suppression, skip, stub, net-removed tests or assertions, loosened threshold): undo the move and meet the bar instead, except a finding the phase's own steps name (deleting an obsolete test), quoted with that step. Exit 2 is red, never a pass.
5. Goldens must remain byte-identical. Drift: report and set `blocked`, never regenerate it away.
6. Diff touching the migration directory: replay the whole chain onto an empty volume and restart the stack; quote successful output from both. Failure is a hard `blocked` stop, even if the full check/fresh build passed; never wave through a reordering.
7. Inspect `jj diff go.mod go.sum` or the ecosystem manifest: a dependency diff not named by phase scope is a hard `blocked` stop; report the added module. The promotion check below must exit 0 and print nothing.
8. Prefix `UNVERIFIED:` to every claim not backed by a command run this turn.
9. Run `../steering/references/verify-plan.sh` on the resolved plan. All `Refs` must resolve; deprecated/superseded ADR refs hard-stop. Resolve UX with `eval "$(../_shared/references/resolve-paths.sh)"`, never assume `docs/ux.md` (foreign repos use `.claude/project/ux.md`). If `$UX` exists and scope intersects its `ui_paths`, require `UX:<screen-id>` or `UX:system` and run `../steering/references/verify-ux.sh "$UX"`, exit 0. Absent `$UX` skips only this UX half.

Promotion check: with `go.mod`, run `references/promotion-check.sh` from the module root, passing the gate's build tags (e.g. `-tags embed`). It lists modules the module's own packages and tests import directly but go.mod does not declare direct (one reached only through a dependency is legitimately indirect). Exit 1 prints offenders; exit 2: go failed.

No `go.mod`: skip it; manually check the ecosystem's direct-dependency list or mark `UNVERIFIED:`. An errored command printing nothing is not a pass. Never directly import a package present only transitively. Functional depth is bounded to 1; structural dependency depth is unbounded. Apply the same ownership rule to support code: a package supporting another must not be imported by a third; enforce with `internal/<owner>/internal/` placement.

**Gate failure.** Record it in `Attempts`, then classify before stopping:

- **Mechanical**: every finding comes from a lint, format or size check (golangci-lint style or complexity rules, gofmt, file or function length) and points into a file the phase diff touches. Record `mechanical: <rule>`, repair now with a behavior-preserving change (extract a helper, rename, split a test into subtests, split a file under step 3's exception), and rerun the whole gate, mutation included. Never mechanical: security findings (gosec), failing tests, goldens, migrations, dependency diffs, floor-guard findings.
- **Unrelated**: note `@`'s change-id, `jj new @-`, rerun only the failing check, then `jj edit` back to the phase change. Passing on the parent: the phase caused it; apply the retry rule. Failing there too: it predates the phase:
  - A govulncheck finding fixed by a later patch release of the same Go minor version, or by a patch release of the affected module that the report names: this rule pre-approves a maintenance phase. Record `P<n> - chore: bump <toolchain|module> to <version>` before this phase, Scope `go.mod`, `go.sum` and the CI files pinning Go, Accept the failing check. Set the phase change aside with `jj new @-`, run the maintenance phase through steps 1-6 in this turn, `jj rebase -s <phase change> -d <maintenance change>`, `jj edit` the phase change and rerun its gate. The pre-existing failure does not count against the phase.
  - Anything else: record a `todo` phase that restores the check, placed before this one; set this phase `blocked` with `Blocked-by: <that id>`, quote the failing output, clear the claim fields and stop.
- Otherwise: stop under the retry rule.

**Done when:** every applicable item passed with quoted output and the diff contains only intended changes.

### 5. Commit

Load and apply `commit` in full: it owns jj mechanics, message composition, `--stdin` heredocs, hook-failure stop and tracked changelog obligations. One phase is one atomic commit; split independently committable changes per that skill.

Finish with `jj new`, never merely describe. Done only when `commit`'s checks pass and `jj log -r @ --no-graph -T description` is empty with a fresh empty working change.

### 6. Advance state and stop

Before any closing plan write:

```sh
../_shared/references/claim.sh verify <plan> <phase-id> "$token"
```

Non-zero: stop and report; the commit is safe, but the plan entry now belongs to another claimant, so do not close it.

On success set `verified`, clear `Claimed-by` and `Attempts`, append:

```text
<phase-id> | verified | <commit change-id> | <one-line what> | <refs>
```

Carry phase refs and a real change-id; commit or write the plan per The plan file. Leave step 5's fresh working change.

Stop and report the closed phase, evidence, next `todo` and newly recorded phases. Name every phase id with its title (`P52 (rate-limit bucket)`), never a bare id.

## Chaining (`--chain N` or `--chain all`)

Only when explicitly passed, load `references/chaining.md`. All core steps and gates still run per phase, each in a fresh subagent.

## Bootstrap (no plan file yet)

Use steering's `/10x:plan init` for the context scaffold, conditional UX contract and empty plan. Loop executes phases, not their source documents.

Without steering, mine existing plans, `.claude/project/`, `docs/adr/`, TODOs, failing tests and conformance findings; invent no roadmap. Write `.claude/plan/<slug>.md` unless an explicit path was given; tracked `PLAN.md` only on user request. Commit a tracked plan alone.

Per the loaded plan format, `New deps` names each product function (default `none`) and bugfix phases carry `Repro`. A dependency must answer which required product function disappears without it: "only stops compiling" is structural, stays with its owner; "none" is removed. Rewrite or split criteria until a command decides them.

Done only with no `<...>`/`{{...}}` placeholders, every required field filled (`none` is legal), runnable acceptance per phase, `verify-plan.sh` exit 0, path reported and tracking rules obeyed. Either way, stop for approval; never implement in the creation turn.

## PLAN.md template

Before creating a plan, load the canonical Shape, Fields, Phase ids, `Refs`, Bugfix phases and Log sections of `../_shared/references/plan-format.md`; copy that format, fill placeholders, use the five-column Log above. `Refs: none` warns rather than blocks; do not invent requirements for traceability.

## MUST NOT

Never bypass Invariants or a point-of-action stop above; step 4's maintenance phase is approved by its own rule.