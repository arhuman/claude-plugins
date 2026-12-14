# Plan format (contract v1)

The authoritative plan-file shape, consumed by `loop` (executes phases) and
`steering` (writes and audits them). Neither keeps a copy: a format described
in two places drifts in two directions.

## Contents

- File resolution
- Shape
- Fields
- `Refs`
- Status
- Claiming a phase
- Phase ids
- Ordering
- Bugfix phases
- Log
- Validity

## File resolution

Resolved once per turn, in this order; state the result before any work:

1. An explicit path passed to the command.
2. `.claude/plan/*.md`, the default home: private working context, gitignored.
3. `PLAN.md` at the repo root, for a plan the repo should carry.

Step 2 finding several files carrying a `todo` phase: stop and ask, never pick
by mtime or alphabetical order.

## Shape

```markdown
# Plan: <project or feature>

Status legend: todo | backlog | doing | verified | blocked

## P1 - <one-line goal>
- Scope: <files or packages this phase may touch>
- New deps: <module paths this phase may add, each naming the function it provides, or none>
- Depends on: <phase ids, or none>
- Refs: <requirement / use case / ADR / screen / issue ids, or none>
- Accept: `<runnable command that decides this phase>`
- Status: todo

## Log
<phase-id> | <status> | <change-id> | <what changed>
```

## Fields

| Field | Required | Meaning |
|---|---|---|
| `Scope` | yes | The only files this phase may modify; a defect found outside becomes a new phase. |
| `New deps` | yes | Module paths it may add, each naming the product function it provides. Default `none`. |
| `Depends on` | yes | Phase ids that must be `verified` first, or `none`. |
| `Refs` | yes | What justifies the phase; `none` is legal. |
| `Repro` | bugfix only | The observed behaviour, in plain language. |
| `Accept` | yes | A command that decides the phase, in backticks. |
| `Status` | yes | One of the legend values. |
| `Claimed-by` | no | `<session-id>@<ISO-8601 timestamp>`, only while `Status: doing`; absent means unclaimed (see Claiming a phase). |
| `Blocked-by` | no | Only while `Status: blocked`: phase ids that must be `verified` before it runs again; the loop then returns it to `todo`. A phase blocked by anything else needs a person. |
| `Attempts` | no | Gate failures under the current claim: the count, then one diagnosis each, e.g. `2 (gocyclo in refreshShares; TestHomeLinksSample)`. Absent means zero; cleared at `verified` or `blocked`. |

Readers ignore an unknown `- Key: value` line, keeping the format
forward-compatible: a plan written against a later contract still runs.

## `Refs`

Comma-separated typed references; the prefix is the type:

| Form | Target | Resolved by `check` |
|---|---|---|
| `R4` | Requirements table row, `.claude/project/prd.md` | yes, blocking |
| `UC-3` | Use cases table row, `.claude/project/usecases.md` | yes, blocking |
| `ADR-0007` | `docs/adr/0007-*.md` | yes, blocking |
| `UX:dashboard` | Screens table row, `docs/ux.md` | yes, blocking |
| `UX:system` | a cross-cutting UI change touching no single screen | yes, blocking |
| `GH-42` | a GitHub issue or discussion | no, always accepted |
| `none` | nothing justifies this phase | n/a, warned |

`GH-<n>` is deliberately never resolved: that needs a network call and a token,
making verification non-deterministic and useless offline. It ties a phase to
the outside request that caused it, a link otherwise living only in a comment
thread.

`none` warns, never blocks: forcing a refactoring phase to name a product
requirement yields not traceability but a fake PRD requirement, and the day
that happens the system is dead.

`UX:<id>` is mandatory when the phase's `Scope` intersects the `ui_paths`
declared in `docs/ux.md`: the only hard obligation, being the only one a script
can decide. `UX:system` is the escape hatch for a change touching every screen
(a token, a layout primitive): naming one screen would lie, naming forty is
unworkable, and without it UI refactoring becomes structurally impossible.

**Phases serving a use case.** A phase whose `Refs` names a `UC-<n>` commits to
that use case's nominal flow: its `Accept:` must prove the journey end to end,
not a slice. A flow variant becomes its own phase citing the same `UC-<n>`, so
several phases commonly serve one use case. This convention on writing
`Accept:` is inherited by the loop unchanged; the phase format carries nothing
extra for it.

## Status

- **`todo`**: eligible once all its `Depends on` are `verified`.
- **`backlog`**: invisible to the loop until promoted. Carries "some day", which order alone cannot express: a phase merely pushed to the file's end still gets picked one evening, with nobody deciding.
- **`doing`**: claimed by exactly one loop turn via its `Claimed-by` field. A claim is a lease, not a lock: see Claiming a phase for stale claims.
- **`verified`**: closed, with a log line carrying a real change-id.
- **`blocked`**: the gate failed twice on the same diagnosis or three times in all, or a hard stop fired (drifted golden, unplanned dependency).

## Claiming a phase

Concurrency is file-based: no lock server, no daemon. `claim.sh` in this
directory owns the mechanism; the steps below are the contract it implements.

    token=$(claim.sh acquire <plan> <phase-id> <session-id>)   # exit 1: lost
    claim.sh renew   <plan> <phase-id> "$token"                # at gate start
    claim.sh verify  <plan> <phase-id> "$token"                # before closing
    claim.sh release <plan> <phase-id> "$token"                # back to todo

1. Select the first eligible `todo` phase (see Ordering).
2. `acquire` it. The read-modify-write runs under a mutex, so exactly one
   session can observe the phase as claimable; it prints an opaque **claim
   token** and writes `Claimed-by: <session-id>#<token>@<timestamp>`.
3. Non-zero exit: another session won the race. That is the protocol working,
   not an error: the loser has touched no other file, so it yields to step 1
   for the next eligible phase. Two sessions thus advance two different phases
   of one plan concurrently.
4. Implement and gate as normal, calling `renew` once at gate start (the long
   step) to refresh the lease.
5. On a gate failure, increment `Attempts` in place with its diagnosis, leave
   `Status: doing` and `Claimed-by` unchanged, and stop the turn (the loop may
   first repair a mechanical failure in-turn). At a second failure on the same
   diagnosis, or a third in all, instead set `Status: blocked` and clear both
   claim fields: kept on disk, the count survives a context clear and holds
   across sessions rather than granting each its own retry budget.
6. On success, `verify` the token **before** writing: only then set
   `Status: verified`, clear `Claimed-by` and `Attempts`, append the Log line.

**Why a token and a mutex, not a re-read.** Re-reading a written claim proves
only that nobody has overwritten you *yet*, not exclusivity: A and B both read
`todo`; A writes its claim, re-reads and proceeds; B then writes its own,
re-reads and proceeds; both implement the same phase. The mutex closes that
window by making the whole read-modify-write atomic. The token closes a second,
independent one: a session whose lease expired and was reclaimed would
otherwise still mark the phase `verified`, closing work another session now
owns; step 6's `verify` turns that silent corruption into a loud refusal.

**Stale-claim expiry.** A `doing` phase whose `Claimed-by` timestamp is older
than 2 hours is abandoned (a crashed session, a killed turn) and eligible again
like a `todo`; the reclaiming session appends one Log line
(`reclaimed from stale <session-id>@<timestamp>`) with its own claim. A
`Stale-claim-minutes: <n>` line under the plan's title overrides the window.
Two hours comfortably exceeds the slowest observed gate run yet recovers same-day from a crash;
`renew` at the gate extends it for a phase that genuinely runs longer.

A `doing` phase with no `Claimed-by` (left by a crash, or predating this
contract), or one carrying a bare `<session-id>@<timestamp>` with no `#<token>`
(predating it): treat it as stale rather than as claimable-by-anyone.

Sessions sharing one checkout share one jj working copy, which claiming does
not protect; physical isolation is `concurrency.md` in this directory.

## Phase ids

`P<n>`, unique **per repository**, not per plan file. A new phase takes max+1
over every id in `.claude/plan/*.md` **and** `.claude/project/archives/`:
archived plans consumed their numbers, and reusing one would collide with
commit messages and reserves still citing it. Like PRD requirement ids, a phase
id is stable for life, never renumbered or reused, so a bare `P<n>` in a commit
message or cross-plan reserve resolves with one grep long after its plan was
archived.

Two consequences, both deliberate:

- A new plan's first phase rarely starts at `P1`. The id identifies, it does
  not rank or count; position in the file carries the order (see Ordering).
- Plans written before this rule may hold duplicate ids across files. They are
  **not renumbered**: that would falsify the Log lines and commit messages
  citing them, costing more than the residual ambiguity. The rule binds new
  phases only; old collisions die as those plans reach `done` and are archived.
  `verify-plan.sh` warns on duplicates, never blocks: it cannot tell a
  grandfathered id from a misallocated one, and enforcement is allocation in
  `add`, not diagnosis.

## Ordering

**Position in the file is the priority.** The loop takes the first eligible
`todo` from the top; reordering means moving a block.

No priority field, deliberately. A field would impose a sort with three costs:
the file stops telling the truth about its order (you must sort mentally to
know what runs next); every plan reader and the loop must implement the same
sort, or one announces a phase the other does not take; and the default value
becomes a trap, a phase written without thinking about it landing at the
bottom. Position costs none of that: what you read is what happens.

New phases are appended. An urgent one is inserted **after the last `verified`
phase and before the first `todo`**, never at line 1, before closed history,
where the log would contradict the file. Ids thus stop being monotonic (`P12`
may precede `P4`), harmlessly (see Phase ids).

## Bugfix phases

A user-reported bug got past `make ci` by definition: no test covers it, or one
exercises the wrong path. So its `Accept:` names a test that does not yet do
its job, inverting the rule for feature phases.

```markdown
## P7 - Fix: the Blocked badge survives completion
- Scope: internal/web/badge.go, internal/web/badge_test.go
- New deps: none
- Depends on: none
- Refs: GH-42
- Repro: the badge stays visible after the prerequisite task completes (reported 2026-09-01)
- Accept: `go test ./internal/web -run TestBadgeClearsOnCompletion`
- Status: todo
```

`Repro:` is the only thing that exists at creation time. Without a reproduction there is no bug, only an impression.

**The false red is the trap.** Two unrelated ways to fail:

- `--- FAIL: TestX` (literal `go test` output): the test exists and the behaviour is wrong; a real red that catches the bug.
- `no tests to run`, `undefined: TestX`: the test does not exist. A false red, dangerous because it looks like a successful check.

A phase whose `Accept:` "fails" the second way proves nothing. Worse, if the
fix lands without the test, the command keeps returning non-zero: the phase
stays red forever, or someone writes an empty test to move on.

Hence the order, which the loop enforces:

1. Write the test reproducing `Repro:`, under the exact name `Accept:` promises.
2. Run it. It must produce a **real** `FAIL`, a failing assertion, not a missing test.
3. Fix.
4. Re-run, green.
5. Mutation check, as for any test-backed phase.

Step 2 is the primary guarantee, stronger than the mutation check: its "before"
is the real bug, not an artificial break.

## Log

One line per event, appended, never rewritten:

```
<phase-id> | <status> | <change-id> | <what changed> | <refs>
```

A `.claude/` plan is written to disk only, after the commit exists, so it
carries the real change-id; a tracked `PLAN.md` status update goes in the phase
commit.

## Validity

Every phase must satisfy all of these (`verify-plan.sh` checks them):

- an `Accept:` that is genuinely runnable in this repo;
- a `New deps` line (`none`, or module paths each naming their function);
- a `Refs` line (`none` counts);
- no `<...>` or `{{...}}` placeholder;
- a status from the legend;
- `Depends on` naming existing phases, without a cycle.

An acceptance criterion no command can decide is not an acceptance criterion:
rewrite it until a command settles it, or split it until one can.
