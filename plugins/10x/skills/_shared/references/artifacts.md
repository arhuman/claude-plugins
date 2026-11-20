# Artifact registry

Every file a 10x component writes or reads in a target project outside its
source tree: writer, readers, format spec, lifecycle. Cite a path pattern from
here, never restate it, so no two components drift to different spellings.

## Table

| Path pattern | Writer | Reader | Format spec | Lifecycle |
|---|---|---|---|---|
| `.claude/plan/<slug>.md` or `PLAN.md` | steering, loop (bootstrap, status advance) | loop, steering, /handoff | `plan-format.md` | Durable; archived to `.claude/project/archives/` by `plan done` |
| `.claude/project/archives/<plan>.md` | steering (`done`) | steering (phase-id allocation), `verify-plan.sh` | frozen `plan-format.md` shape | Permanent archive |
| `<plan>.claimlock/` | _shared (`claim.sh`, called by loop) | `claim.sh` only | directory as mutex, `plan-format.md` | Transient (ms); broken after 60s as crash residue |
| `.claude/plan/<slug>.decisions.tsv` | loop (`--chain` only) | humans, the cross-vendor reviewer | `../../loop/references/chaining.md` | Append-only while the plan lives, gitignored |
| `.claude/project/prd.md` | steering (`init`) | `verify-plan.sh` (R-refs), humans | `steering/references/prd.md` | Durable steering doc |
| `.claude/project/usecases.md` | steering (`init`; rows enter only via explicit approval in `add` or manual edit) | steering (`add`, `status`, `check`), `verify-plan.sh` (UC-refs), humans | `steering/references/usecases.md` | Durable steering doc |
| `.claude/project/tech.md` | steering (`init`, `rule`) | humans, /tellme tier 1 | `steering/references/tech.md` | Durable steering doc |
| `docs/ux.md` (foreign repo: `.claude/project/ux.md`) | steering (`init`, `rule`), loop (new screen rows) | loop gate, /design-handoff, `verify-ux.sh` | `ux-contract.md` | Durable, tracked. Both spellings resolve via `resolve-paths.sh`; never hardcode either |
| `docs/adr/NNNN-<slug>.md` | steering (`rule`) | loop (Refs), `verify-adr.sh` | `../../steering/references/ADR-FORMAT.md` | Durable; superseded, never deleted |
| `CONTEXT.md` (foreign repo: `.claude/project/context.md`) | steering (`rule`) | steering (`rule`) | `../../steering/references/CONTEXT-FORMAT.md` | Durable domain glossary |
| `.claude/handoff.md` | /handoff (write mode) | /handoff (`--resume`) | inline in `commands/handoff.md` | Ephemeral, one per repo, rewritten in place, gitignored |
| `.claude/doc/conform-<repo>.md` | /check-conform, /make-conform, conform-agent (via `diagnose-steps.md`) | humans | `../../conform/references/conformance-report.md` | Per-run snapshot, never re-read |
| `.claude/doc/probe-proposal-<slug>.md` | /propose-probe | humans (approval gate) | `../../conform/references/probe-proposal.md` | Draft until approved into `standard.yml` |
| `.claude/doc/design-brief-<scope>.md` | /design-handoff (brief mode) | external generator, humans | `../../design-system/references/design-handoff.md` | One per brief, never re-read by the plugin |
| `.claude/doc/<task-resume>.md` (+ `-gemini`/`-openai`/`-deepseek` siblings) | /evaluate | humans | inline in `commands/evaluate.md` | One per question; slug per collision rule |
| `.claude/doc/test-report-<slug>.md` | testing, tester-agent | humans | `../../testing/references/test-reports.md` | Snapshot per test campaign |
| `.claude/doc/simplify-<repo>.md` (or `-<scope-slug>` suffix) | simplify-agent | humans | inline in `agents/simplify-agent.md` | Per-run snapshot, never re-read |
| `<css-dir>/.audit-ui-baseline` | /audit-ui (`baseline`) | `audit-ui.sh` (ratchet) | `../../design-system/references/quality-guards.md` | Durable ratchet floor |
| `CLAUDE.md` / `AGENTS.md` stamp (`10x-standard:`, `10x-profile:`) | nobody automated (hand-written; see Known gap) | `conform.sh`, `ownership.sh` | `../../conform/SKILL.md` repo-stamp section | Durable declaration |
| `CHANGELOG.md` `[Unreleased]` (tracked, repo root) | commit (feat/fix/perf) | release tooling | Keep a Changelog | Durable; promoted at release. Not the private `.claude/CHANGELOG.md` working log |

## Slug and collision rule

Use a table artifact's fixed prefix (`conform-<repo>`, `probe-proposal-<slug>`,
`design-brief-<scope>`, `test-report-<slug>`) as is. Choose a freeform slug
(`<task-resume>`) once, state it back before writing, and never reuse an
existing file's slug for different content.

## Re-read contract

Most `.claude/doc/` artifacts are diagnostic snapshots: written once per run,
read by a human, never re-read by a component. 10x favors rediagnosis over
stale-cache risk (conform re-runs the probes rather than trust last week's
report). A Reader cell naming a component or script is a real coupling: change
those paths with care and update this table in the same commit.

## Known gap

No 10x component writes the `10x-standard:` / `10x-profile:` stamp: it is set
by hand (or by the repo's scaffolder) and only read by tooling. Do not hunt
for a writer.