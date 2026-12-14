# UX contract format (v1)

Authoritative shape of `docs/ux.md`, written and audited by `steering`; `design-system` requires its screen table and component registry but never says where.

## Contents

- Why the file exists
- Location and tracking
- Shape
- Frontmatter
- Sections
- Rules
- What `verify-ux.sh` checks
- Evolution

## Why the file exists

`design-system` guards CSS mechanically (twelve audits, a token contract, numeric ratchets): no feature adds a colour or spacing rhythm without touching `tokens.css`. The intent layer has no guard: that skill wants a per-project screen table ("required artifact", in "the project design-system skill or CLAUDE.md") and new UI concepts "declared in its registry or glossary in the same PR as its first use", yet no registry exists. So `audit-breakpoints` fails a build over a stray `768px` while a screen ships with no recorded purpose. This file is that registry: `CONTEXT.md` fixes domain language, `docs/ux.md` interface language.

## Location and tracking

`docs/ux.md`, beside `docs/adr/`. **Tracked**, unlike the plan and PRD: slow UI drift shows only in a diff ("does this PR add a component outside the registry" is a PR question); a contract nobody else can read is none; and CI sees no other steering document, `.claude/` being private.

Created lazily: a repo serving no interface has no `docs/ux.md`.

## Shape

```markdown
---
ui_paths: web/templates/**, web/css/**, internal/web/**
fragments: photo-grid.html, photo-card.html, upload-result.html
---

# UX contract

## Direction

One sentence of intent: what someone should remember about this product.
Dense and quiet, built for reading figures quickly, never a standing cockpit.

## Screens

| id | template | dominant action | tension relieved |
|----|----------|-----------------|------------------|
| statement.list | statements.html | open this month's statement | "I don't know where I stand" |
| statement.export | export.html | start the export | "I have to retype it by hand" |

## Components

| block | file | used by | states covered |
|-------|------|---------|----------------|
| b-button | blocks/030-button.css | statement.list, statement.export | default hover disabled loading |
| b-table | blocks/050-table.css | statement.list | default empty loading error |

## Invariants

- Create and edit render the same form partial. <!-- since 2026-07-20 -->
- A low-cardinality tag renders as a chip, never as free text. <!-- since 2026-08-05 -->

## State rules

- An empty state shows the sentinel and one sentence naming the next action, never a bare zero. <!-- since 2026-07-02 -->
- An error state names the failed action and carries a way out. <!-- since 2026-07-02 -->
- Loading shows a skeleton of the final shape, never a full-page spinner. <!-- since 2026-07-02 -->

## Interaction patterns

- Each screen carries one dominant action; the others are visually subordinate. <!-- since 2026-07-12 -->
- Every data list exposes a sort on name. <!-- since 2026-09-03 -->
- A mutation confirms with an auto-dismiss toast, never a blocking modal. <!-- since 2026-08-01 -->

## Token families

Colours, spacing, radii, fonts, durations and z-indices are declared in
`web/css/tokens.css`. This file names no value.
```

## Frontmatter

`ui_paths` (comma-separated globs) lets a script decide whether a phase touches the interface, making the loop's gate mechanically conditional.

`fragments` (optional comma-separated basenames) lists templates that are **not** screens: partials, and HTMX fragments rendered without the layout. Only the project knows which (does the handler compose it with the layout?), so it must be declared: filenames catch obvious cases only, and content is no signal, since in Go/HTMX every template, pages included, can open with `{{define}}`; keying on that excludes everything and silently disables the check, worse than the noise removed.

It also records at `init` whether the repo serves an interface, so it is never guessed.

## Sections

| Section | Holds | Verified |
|---|---|---|
| `Direction` | One or two sentences of intent | no, prose |
| `Screens` | id, template, dominant action, tension relieved | yes, against templates on disk |
| `Components` | block, file, used by, states covered | yes, against `blocks/NNN-*.css` |
| `Invariants`, `State rules`, `Interaction patterns` | one rule per line, dated (Invariants: what keeps features consistent) | conflicts detected by judgment |
| `Token families` | a pointer to `tokens.css`, no values | yes, no literal may appear |

**"Dominant action" and "tension relieved" carry the design intent**: a screen missing either is built, not designed. This `design-system` rule is why the table exists.

## Rules

**No literal values anywhere in the file** (no colour, `px`, `rem`): `tokens.css` owns values, this file points at it. Otherwise the contract becomes a stale stylesheet copy within six months, worse than none. Mechanised by grep.

**One rule per line, short, dated.** The `<!-- since YYYY-MM-DD -->` marker separates "breaks the rule" from "predates the rule", making conformance debt computable; without it the warning fires on everything forever and stops being read.

**No quality score is persisted.** An earlier version kept a per-screen Readability/Action/Relief grid: a script can check a score is *filled*, never *right*, so a constant passed the gate and got written, and every template typo fix forced a contract edit until the check was disabled. The grid stays in `design-system`, applied by a person looking at the screen.

## What `verify-ux.sh` checks

Modelled on `verify-adr.sh`: exit 1 on violation, 0 silently when `docs/ux.md` is absent.

1. **Every rendered template has a row in `## Screens`, and conversely.** Pure filesystem: template filenames vs table rows. Deliberately *not* "every served route": that needs a per-framework route parser, false-positives on dynamic routes, and ends up bypassed.
2. **Every `blocks/NNN-*.css` has a row in `## Components`, and conversely.** Catches a component quietly added in a phase.
3. **No literal value in the file.**
4. **Every declared `ui_path` exists on disk.** A stale path silently disables the gate, worse than no gate.

## Evolution

Three regimes, handled differently.

**Mechanical, by the loop, per phase.** A phase creating a screen or CSS block adds a row, per the diff; `verify-ux.sh` blocks otherwise. Only *modifying* a template writes nothing: only creations and deletions touch the inventory, so small fixes never become contract edits.

**By decision, outside any phase.** `/10x:plan rule`: a cross-cutting rule ("every data list exposes a sort on name") applies to everything after and may invalidate what precedes.

**By correction.** Same verb when an existing rule proves wrong or too rigid: the session detects the conflict with the written rule and proposes a replacement.

**In bulk, from a source.** Two moments defeat one-rule-at-a-time: first fill on a repo with screens (`rule --from-code`: code is the authority, mostly discovery) and a mid-project design handoff (`rule --from <source>`: code is *not* the authority, mostly conflict). A handoff contradicts the contract on purpose, so every conflict is arbitrated before writing; screens predating a replaced rule become debt (below).

### Conformance debt

Shipped screens do not satisfy a new rule. Three behaviours; the choice decides if the file stays alive:

- **Block until everything conforms**: guarantees consistency, and that nobody ever adds a rule again.
- **Ignore the past**: the file stays alive, but mixed-generation screens accumulate: the drift the contract exists to prevent.
- **Record the debt** (chosen): the rule applies immediately to new work; non-conforming past becomes `backlog` phases (existing status), per the `design-system` ratchet doctrine: a baseline that only improves, never lowered to green a build.
