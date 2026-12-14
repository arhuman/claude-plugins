---
name: steering
description: 'Own steering documents and the execution plan: initialize PRD/tech/ADR/UX scaffolds, add or promote phases, report status, route rules, and check consistency. Use to bootstrap a project chantier or maintain its contracts. Never executes phases (use loop) or grades code quality (use built-in /code-review).'
---

# 10x Plan

Own documents and plans; never execute phases.

## The document set

| Artifact (owned path) | Holds | Owned repo | Foreign repo |
|---|---|---|---|
| `.claude/project/prd.md` | Requirements, unique stable `R1..Rn` ids | private | same |
| `.claude/project/usecases.md` | User use cases, unique stable `UC-<n>` ids | private | same |
| `.claude/project/tech.md` | Stack, conventions, reversible notes | private | same |
| `.claude/plan/<slug>.md` | Phases, statuses, log | private | same |
| `docs/adr/NNNN-slug.md` | Hard-to-reverse decisions | tracked | `.claude/project/decisions/NNNN-*.md` |
| `docs/ux.md` | Screens, components, state rules | tracked | `.claude/project/ux.md` |
| `CONTEXT.md` | Domain glossary only | tracked | `.claude/project/context.md` |
| root CONTRIBUTING.md, SECURITY.md | Governance | tracked, created if missing | never created |

Sole id authorities: the PRD Requirements table for requirements (what the product must do), `.claude/project/usecases.md` for use cases (what users try to do). Never create a parallel requirements/use-cases document or decision-numbering series. `verify-ux.sh` checks tracked contracts in CI on owned repos; `verify-plan.sh` reads private plan/PRD, is local-only, exits 0 when absent.

## Ownership: whose repo is this

Before every write, run `references/ownership.sh`; state `owned`/`foreign` and reason. First signal wins: explicit `PLAN_OWNERSHIP`, `10x-profile:` in CLAUDE.md/AGENTS.md, `gh` fork status, existing foreign governance (CODE_OF_CONDUCT.md, issue templates). No signal: owned. Conflicting signals: ask, never assume owned.

On foreign repos write no tracked artifact; all methodology context stays gitignored under `.claude/`. Explain that private UX notes lose shared, review-diffable contract status. Pass the resolved UX path to `verify-ux.sh`. Paths below assume owned; apply the Foreign repo column throughout.

## Formats

Before writing an artifact, load its canonical contract, never infer from examples: plan `../_shared/references/plan-format.md`, UX `../_shared/references/ux-contract.md`, ADR `references/ADR-FORMAT.md` (Contract v1), glossary `references/CONTEXT-FORMAT.md`.

## init

Create missing scaffolds only: never overwrite existing files, infer PRD content, or invent requirements, phases or screens.

1. Create `.claude/project/{prd.md,tech.md,usecases.md,issues/,archives/}`, `.claude/CHANGELOG.md`; owned only: absent root CONTRIBUTING.md/SECURITY.md. Create each from its `references/{prd,tech,usecases,changelog,contributing,security}.md` template. ADR directory: created lazily with the first ADR (`references/adr.md`), never empty.
2. Normalize bare Requirements ids to `R<n>` only with explicit agreement.
3. Detect UI: any `.html`, `.templ`, `.tmpl` or `.css` outside dependencies. If found, create the resolved UX contract from `references/ux.md`, surface recorded in `ui_paths`; ask if ambiguous. Else report "no UI detected".
4. Create `.claude/plan/<slug>.md` with title and status legend, no phases. Notify mnemos as below. Stop for approval.

Done: ownership/reason stated, plan/legend and conditional UX exist, `git status --porcelain` shows no `M` on `docs/` and no new tracked path on foreign repos; mnemos outcome reported only per its rules.

## status

Read-only. Load plan-format's resolution/eligibility rules (same as loop): explicit path, else `.claude/plan/*.md`, else `PLAN.md`; ask if several private `todo` plans. State resolved path. Report from the file only: counts by status, backlog included; first eligible `todo` in file order (all dependencies verified), named by title, never a bare id; blocked reasons; backlog dependencies; `must` requirements and use cases with no serving phase.

## add

Load plan-format and write exactly one phase:

| Invocation | Placement/status |
|---|---|
| `add "..."` | append, `todo` |
| `add --urgent "..."` | after last `verified`, before first `todo`, never before closed history |
| `add --backlog "..."` | append, `backlog` |
| `add --promote <id>` | existing `backlog` becomes `todo` |

Allocate new ids repo-wide: max+1 across `.claude/plan/*.md` and `.claude/project/archives/`, never per file. Id identifies; position ranks. Do not renumber old ids.

Require closed `Scope`, decidable `Accept`, resolved `Refs` and all canonical fields, no placeholders. Missing PRD requirement or goal no use case covers: challenge the intent through grill-me (below), then propose an `R<n>` or `UC-<n>` row and ask; never add silently. This verb also records out-of-scope loop discoveries.

- Default validation: run acceptance once, quote output; require a usable exit verdict (not command-not-found) failing on the current tree (a pass decides nothing yet: rewrite it). Green is allowed only for refactoring, stated in the phase.
- Before writing, prove it decides both ways. It can pass: never forbids what it requires elsewhere (a test name, pre-migration seed data, the correct value). Each condition can fail: show every conjunct red alone, and a matcher hitting only the text under test, not a request body or fixture already holding it. No syntax hides a failure: join conditions with `&&`, never `;`; no `!` negating a command that exits non-zero on the very defect it seeks (`! awk '...{exit 1}'`).
- Verdict from a matcher (`grep`, regex, `jq`) over another command's output: run that command alone and show the matcher fits its real output format (anchors, `ok` vs `PASS`, trailing timing). A never-matching matcher blocks the phase forever.
- Bugfix validation instead: non-empty `Repro`, test file in scope, `Accept` naming a test not yet doing its job; state which case: absent test (search returns none) or existing test passing despite the bug (wrong path). The loop must later prove a real assertion failure.

Done: one phase affected, collision-free id, no placeholders, refs resolve, type-appropriate validation output quoted.

## grill-me: challenging intent

Integrated mode of this skill; a standalone `grill-me` command is deliberately deferred (see Deferred in `references/usecases.md`). Before freezing any intent (proposing a `UC-<n>` row, `R<n>` row or phase), challenge it with targeted questions, one at a time, depth matching the answers: who is the persona and what triggers the journey; what hurts today and what the current workaround costs; what result the user expects and what proves the need is real.

Stop when remaining gaps are explicit assumptions; write only what survived the challenge. An obvious, already-evidenced intent takes zero questions, as in `rule`.
## rule

`/10x:plan rule "every data list exposes a sort on name"`

Short session, one outcome-changing question at a time, depth matching input. In order: check conflicts with rules/glossary; resolve ambiguity; if still unclear, propose destination with criterion; write a verifiable imperative; compute conformance debt. Never interrogate settled decisions. No conflict, obvious destination and imperative wording: write/report with zero questions. Stop when remaining gaps are explicit assumptions.

### Routing

| Destination | Criterion |
|---|---|
| UX `## Invariants` | consistency across features |
| UX other sections | what users see/do |
| ADR | hard to reverse, surprising without context, real trade-off: all three |
| tech.md | reversible technical convention, no notable trade-off |
| CONTEXT.md | domain term, not constraint |

Server-side sorting/pagination is technical/architectural; client-side reordering is UX. Ask if permanence/trade-off is unclear (e.g. cursor pagination: durable decision or house style). Domain terms require grill-me and the loaded CONTEXT format.

### rule in bulk: `--from`

`/10x:plan rule --from-code` or `/10x:plan rule --from <path-or-url>` proposes lines for explicit accept/edit/reject; never silently imports.

- **From code:** repository is authority on what exists. Discover screen templates and `blocks/NNN-*.css`; derive `used by` from template references; ask for the two intent columns. Propose repeated invariants with evidence files, naming every contradicting screen. Derive empty/error/loading state rules from templates; report disagreements and ask which governs.
- **From handoff:** source describes intended future, so code is not authority. Before writing, resolve conflicts with the current UX contract, recording any deliberate coexistence; then propose non-conflicting screens/components/patterns. Compute debt per replaced rule.
- Never import literal token values into UX: they belong in `tokens.css`; a genuinely new family gets a contract line pointing there.
- For a mid-project visual direction change, offer one ADR (never one per rule) before the rules: costly reversal, surprising coexistence, accepted transition trade-off.
- Never invent Direction: the user states it or it stays TODO; tables do not depend on it.

Done: each line explicitly accepted/edited/rejected; conflicts resolved or coexistence recorded; accepted rules carry today's `since`; no literal values; `verify-ux.sh` exits 0 on the resolved file.

### Conformance debt

Rules apply immediately to new work. Date each with `<!-- since YYYY-MM-DD -->` to tell older screens from violations. Compute existing nonconformance; propose `backlog` phases with explicit agreement, never bulk-generated.

Done: verifiable imperative, dated marker, destination and criterion stated, conflicts resolved/coexistence recorded, debt computed/proposed.

## done

1. Require every phase `verified`; else list remaining phases (blocked/backlog included) by status and stop without writes.
2. Add closing summary atop plan: closed phases/change-ids, served requirements from `Refs`, ADRs produced.
3. Archive to `.claude/project/archives/`, preserving filename.
4. Retire mnemos pointer per the conditions below.
5. Report backlog residue for the user to decide; never silently carry unpromoted work into the next plan.

Done: all closed or refusal names remaining phases; archive path reported; when integration applies, pointer no longer names archived file; residue listed.

## check

Diagnosis only, no writes. Run `references/verify-plan.sh` and `references/verify-ux.sh` with resolved paths, quoting outputs verbatim; relay ADR conformance through `references/verify-adr.sh`.

| Result | Cases |
|---|---|
| Blocking, mechanically decidable | unresolvable refs; deprecated/superseded ADR ref; missing UX ref on UI phase; missing screen/block contract row or corresponding file; literal UX value; dependency cycle or nonexistent dependency; invalid status |
| Warning only | `Refs: none`; unserved `must` requirement or use case; todo depending on backlog; stale `ui_path`; duplicate id across plans/archives (add enforces new ids; never renumber grandfathered ones) |
| Judgment warning, prefix `UNVERIFIED:` | scope contradicting accepted ADR; screens sharing dominant action; tension stated as feature rather than relief; fully verified requirement with unmeasured success criteria; phase carrying no `UC`/`ADR`/`GH` ref (serves no identified use case, cross-cutting requirement?) |

Done: both script outputs quoted, all judgments labelled, no files modified. Repair via `add`, `rule` or manual edits.

## mnemos notification

On plan creation/disappearance, maintain one note per project via `mnemos.remember` at `decisions/active-plan.md`, rewritten in place: path, project, and explicit authority that the plan arbitrates phases and tasks must not be duplicated in mnemos. Pointer only, never phase content; retire on archive.

Test in order: MCP tools available, project workspace exists, writing allowed. Any failure: write nothing, continue. Report success or attempted failure; absence is silent. No command depends on mnemos.

## MUST NOT

- Publish (push/tag/release) or write unapproved requirements/phases/screens/rules.
- Persist quality scores or make judgment blocking.
