# Chaining (`--chain N` or `--chain all`)

Explicit `--chain N` permits at most N phases. `--chain all` runs every eligible `todo` phase, including phases recorded during the run.

A phase recorded during the run joins the chain when all of these hold: it was recorded in the same plan, its dependencies are `verified`, its Scope stays inside paths the plan's phases already touch, and its body states no test-contract change (an assertion or expected value to change, or a test to delete). Otherwise it stays `todo` and the final report lists it for the user. Under `--chain N`, recorded phases count toward N.

Each phase runs in a fresh general-purpose subagent, so the chain replaces the manual context clear between turns. The parent never implements a phase itself. Give each subagent the resolved plan path and phase id, and tell it to load `loop` and run exactly one turn (steps 0-6) for that phase, then report the change-id, final status and quoted gate output. The brief follows `../../_shared/references/delegation.md`, with the phase's `Accept:` command as its done predicate.

Subagent reports are not evidence. Before chaining the next phase, the parent checks on disk: the plan entry is `verified` with the reported change-id, `jj log -r <change-id>` shows that commit, `@` is empty and undescribed, and the phase's acceptance command, rerun by the parent, exits 0 (quote it). Any mismatch stops the chain.

- Stop at N or the first gate failure, `blocked` phase, or phase with unverified dependencies. Never skip red to advance the chain. Exception: a phase blocked by a restoring phase step 4 just recorded continues the chain with that phase, then with the unblocked one; both count toward N, including under `--chain all`.
- One phase, one commit: no squash or combined message.
- Persist the plan after each phase, so interruption leaves single-turn-equivalent state.
- Final report lists every closed phase with its quoted evidence, not only the last.

Done only when the bound/first non-green stop, per-phase commits, parent-rerun acceptance, evidence, durable plan state, the audited decision trail and the `Attention` section all hold.

## Decision trail

The plan Log records each phase's outcome; it cannot record why a chained run chose what it chose. Each chained subagent's report therefore also lists its decisions (a fork taken, a pivot, a revert, a mechanical gate repair), one line each with why and an evidence pointer (change-id, `file:line`, command). The parent appends them to `.claude/plan/<slug>.decisions.tsv`, `<slug>` being the plan file's basename (`PLAN` for `PLAN.md`), with the header `ts	phase	decision	why	evidence	result`. Cells stay single-line; evidence is a pointer, never prose. Append-only: a wrong row is superseded by a new row, never edited.

Before the final report:

1. Audit the trail. Every row's evidence resolves (`jj log -r <id>`, the `file:line` exists) and every `Attempts` entry and gate repair of the chain has a row. Add the missing rows and supersede the wrong ones.
2. Get it reviewed by another vendor. Send the TSV, the plan Log and `jj log` of the chain to PAL `chat` on a model from another vendor than the session's (`listmodels` first, per `../../_shared/references/pal-routing.md`). Ask what deserves the operator's attention: weak or missing evidence, verification claimed but not run, choices that look risky in hindsight. Not a redo of the work.
3. End the final report with an `Attention` section: `reviewed by <model>` on its own line, then each flag pointing at a row or phase. "No flags" is a valid content; with PAL unavailable, say so in place of the model line.

Adapted from the `show-me-your-work` skill of cursor/plugins pstack (MIT).
