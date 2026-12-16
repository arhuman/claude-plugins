---
name: documentation-rules
description: 'Rules for project documentation: README, Markdown, text files, and code comments. Not for blog posts, essays, or newsletters.'
---

# Documentation contracts

## Required Documentation Artifacts

For contributor- or user-facing repos, check this set and name missing artifacts; do not create them all unprompted. Reference project: mnemos. Read [artifact contracts](references/project-artifacts.md) when authoring them.

- Root: README.md (always), LICENSE (published), CHANGELOG.md (releases exist), CONTRIBUTING.md (outside contributions accepted), SECURITY.md (network-facing or handling secrets/data), CODE_OF_CONDUCT.md (public/community project), THIRD-PARTY-NOTICES.md (vendored code/assets), AGENTS.md or CLAUDE.md (AI agents work here).
- Root or `docs/`: CONTEXT.md (non-obvious domain language).
- `docs/`: architecture.md (non-trivial architecture); ADRs as `docs/adr/NNNN-*.md` (see Architecture Decision Records).

## Style: Global Rules

For all output, including commits, comments, API docs and changelogs:
- Match surrounding language. Active voice, present tense, short one-idea sentences; what before how; match reader knowledge.
- No em/en dash punctuation, emojis, filler (successfully, comprehensive, seamlessly, leverages, robust, cutting-edge), or unjustified hedges (typically, generally, in most cases).
- No internal roadmap markers (phase, step, stage, part, milestone numbers) in commits or public docs; internal `.claude/` planning notes are exempt.
- Number lists only when order matters (installation, migration).

## Changelog

- Header declares [Keep a Changelog](https://keepachangelog.com) and [Semantic Versioning](https://semver.org).
- `steering` owns the internal `.claude/CHANGELOG.md`; promote its entries to root `CHANGELOG.md` at release.
- `## [Unreleased]` on top; at release, move entries under a dated version heading. Categories: Added, Changed, Fixed, Removed, Security. Pre-1.0 high-churn projects nest dates (`### 2026-07-20`) under Unreleased.
- One short sentence per entry: the change and its ADR/requirement reason; mechanisms, options, panics, edge cases and caveats go in code/README/commits.
- Plain words; drop insider terms, do not gloss them. Comment-register rules do not apply.
- Numbers need a comparison (what ran, against what, on what); if longer than one sentence, link the README measurements section.

## Code Comments

Read [comment vocabulary](references/comments.md) when writing/reviewing comments, not for README/ADR work.

### Inline comments (inside function bodies)

Default to none; first improve names or split functions. Write one only for:
- A non-local constraint/invariant: units, ordering, ownership, limits.
- A prevented failure: race, leak, double close, retry storm, partial write.
- A security or compatibility promise.
- A caller lifecycle obligation: close, cancel, drain.
- A rejected simpler alternative that appears viable.

Never narrate steps, repeat names, or announce additions. One line, at most two, naming at least one adjacent code identifier. Move longer explanations to the enclosing declaration's doc comment or an ADR referenced by number.

### Doc comments (exported symbols)

Document the applicable contract slots, one line each, two at most, then stop. A doc comment longer than six lines means the design or an ADR should carry the rest:
- Nominal observable behavior.
- Deliberate non-behavior and the component responsible instead.
- Errors: not-mine versus fatal, and resulting state.
- Constraints types cannot express: call order, idempotency, concurrency safety, side effects.
- One short example only if the signature alone does not make usage obvious.

Do not merely restate the name. Follow GoDoc/JSDoc/docstring conventions. A paragraph explaining *how* calls for clearer code; *why* an invariant holds belongs here.

### Rationale cap: three sentences

Any comment's rationale gets at most three sentences: reason, constraint, pointer. Move excess to an ADR (decision), benchmark/test note (measurement), or commit (change). Never include previous values/cost history, re-derived reasoning chains, benchmark-only claims without benchmark pointers, or a second paraphrase of the same explanation.

### Register

[senior-voice](../senior-voice/references/register.md) owns sentence-level register (reader model, two-term/portability/falsifiability tests, forbidden filler and hedges); read it when writing or reviewing any comment. Comment-specific additions:
- Assume no project, runtime, or incident context, and no access to the commit that prompted the comment.
- Replace a comment failing the portability or falsifiability test with a real constraint, or delete it.

## README and User Guides

Canonical order:
1. Title; linked badges for CI, Go Report Card, latest release, license.
2. Bold one-sentence positioning and clear “what it is not”.
3. Hero GIF or copy-pasteable terminal demo.
4. Numbered, comment-annotated, copy-pasteable quickstart shell block (install, use, observe); target 60 seconds.
5. Why/how: ASCII data-flow diagram and value bullets.
6. Command/feature reference table.
7. Security, Development/Contributing, License; link THIRD-PARTY-NOTICES if present.
8. Short Docs index near the end; link depth in `docs/`.

Use inline-anchor TOCs, `<details>` for gotchas/edge cases, tables for measurements, fenced blocks for long output. The first screen must not require horizontal scrolling. Internal/library components without a user-facing surface may use only purpose, quickstart, configuration, links.

## Architecture Decision Records

Authoritative convention for 10x skills/agents:
- One committed `docs/adr/NNNN-slug.md` per decision, numbered highest + 1; create the directory only for the first ADR. No private `.claude/ADR.md` or `.claude/doc/ADR.md` log.
- Required for architecture, cryptography, disk/wire format, public-contract changes, or any decision a reviewer would ask “why” about.
- Minimum: a paragraph of context, decision, why. Expanded: Nygard structure (Title, Date, Status, Context, Decision, Consequences (positive and risks), Alternatives considered); add Status/Options/Consequences only when useful. Consult [ADR format](../steering/references/ADR-FORMAT.md) when writing one.
- Status, when used: `proposed`, `accepted`, `deprecated`, `superseded by ADR-NNNN`. Update superseded status, never delete records. Link decisions that build on or contradict others.
- Maintain `docs/adr/README.md` or `decisions.md` listing records and statuses; link implementing CHANGELOG entries and code via `REQ-*` / `ADR-*` references.

## API Documentation

Document every public interface/method; annotate every routed handler with OpenAPI/Swagger. Each endpoint needs request/response shapes, authentication, possible error codes, and a realistic example request/response.

## Special Annotations

Mark applicable versions, deprecations and replacements, security considerations, and usage-affecting performance characteristics.
