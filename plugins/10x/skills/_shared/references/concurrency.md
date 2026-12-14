# Concurrency: jj workspaces and plan-file claims

Two independent mechanisms, two independent failure modes:

- The claim protocol (`plan-format.md`, Claiming a phase) stops two sessions
  from implementing the same phase.
- jj workspace isolation (this file) stops two sessions on correctly claimed,
  different phases from corrupting each other's working-copy state.

Neither substitutes for the other. In jj the working copy `@` is a real commit,
one per workspace; a repo has exactly one workspace by default. Two sessions
in one directory, even on claimed phases, share one `@`: their edits land in the
same uncommitted change, indistinguishable once both have written, and `jj split`
cannot untangle overlapping paths afterwards. commit's stop rule ("changes you
did not make this session") is the safety net there, not a substitute for
avoiding it.

## Contents

- Setup, once per concurrent session
- Landing work
- Cleanup
- What this deliberately does not add
- What differs under OpenCode (checked 2026-09-28, P21)

## Setup, once per concurrent session

```
jj workspace add ../<repo>-<slug>
cd ../<repo>-<slug>
```

The workspace lives in a sibling directory named for its session or phase
(`repo-loop-p7/`), never nested in the main checkout: nesting defeats the
isolation and confuses tools that walk the tree for `.jj`. Each workspace has its
own `@`; all share one underlying repo, so commits, bookmarks, and files at
unchanged paths are the same everywhere.

Secondary workspaces are jj-only even when the main checkout is colocated:
run git-side inspection (`git log`, `git status`) from the main workspace,
everything else through `jj`.

## Landing work

A workspace never pushes or merges into another. Its commit lands in the shared
repo, visible at once from every workspace via `jj log`, with no sync step.
Exactly two things remain shared and mutable:

- **The plan file**: one file, same content everywhere once committed state
  converges; the claim protocol covers it entirely. A plan under `.claude/` is
  per-checkout (gitignored), so concurrent sessions driving one plan should use
  one plan file via the main checkout's path, or accept that each workspace sees
  its own copy.
- **`CHANGELOG.md` `[Unreleased]`**: two sessions each appending an entry in
  their own commit produce sibling commits; rebasing one onto the other can
  conflict on the inserted lines. Resolve that ordinary two-line-insert conflict
  by keeping both entries, never dropping one. No special tooling.

## Cleanup

```
jj workspace forget <name>
```

Forget removes the repo's record of the workspace, not the directory (delete it
separately). A forgotten workspace's landed commits are unaffected.

## What this deliberately does not add

No lock server, daemon, or auto-provisioning script: the mechanism stays
prose-and-jj-native (two commands to set up, one to clean up, the claim protocol
does the rest). Add a thin helper script only if manual setup proves a real
adoption barrier. `scripts/test-claim.sh` (P21) is not such a script: it proves
the mutex/token protocol against a toy plan, sequentially, exercising the same
compare-and-swap code path as a genuine race (`mkdir` is atomic; a backgrounded
two-process race, checked by hand while writing it, confirmed the same
exactly-one-wins result) without the flakiness of timing two real processes in CI.

## What differs under OpenCode (checked 2026-09-28, P21)

A two-phase toy plan (`.claude/plan/toy.md`) in a scratch project, driven by
`opencode run --dir <toy> --command 10x-loop`:

- **`.claude/plan/` is reachable.** It is a plain directory; neither harness
  treats `.claude/` specially. `opencode run --dir` resolves paths relative to
  the given directory as Claude Code does relative to its working directory, so
  plan resolution needs no harness-specific handling.
- **The session id has no harness-provided source, under either harness.**
  `loop/SKILL.md` referenced `"$SESSION"` as an environment variable; neither
  Claude Code nor OpenCode exposes one to the model. Fixed in this phase: the
  skill now says to construct one (`loop-$(date +%s)`). Not an OpenCode-only gap
  but a doc gap latent under both harnesses; running the loop for real under
  OpenCode surfaced it, because a fresh session with no prior convention has
  nothing to imitate.
- **Which step the OpenCode agent could not perform: none, mechanically.**
  The loop got no further than model dispatch: this installation's bound
  models (`opencode.json`, from `scripts/opencode-models.json` and the local
  `10x-models.json` override) resolved to a provider id the account could not
  reach (`Insufficient account funds` on the first model that did resolve; the
  agent's own default tier resolved to a stale id, `openai/gpt-5.5:latest`,
  matching none of the override file's `openai/gpt-5.6-*` tiers, itself worth a
  look outside this phase). No loop step, hook, or claim operation failed; the
  run never reached them. Recorded, not fixed: a local account/model binding
  issue, not a defect in `claim.sh`, `loop/SKILL.md`, or the install path, and
  this phase's Steps fix only `claim.sh` and session-id issues; everything else
  becomes a new phase.
- Incidental environment note, not a 10x defect: a plain shell `cd` into a
  scratch directory outside this repo did not persist across tool calls in this
  session (the harness resets its cwd), so the OpenCode run above used
  `opencode run --dir` explicitly rather than a prior `cd`. Worth knowing if a
  future loop turn drives OpenCode from a scratch checkout.
