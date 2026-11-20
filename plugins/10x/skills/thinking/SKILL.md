---
name: thinking
description: 'Coding discipline for writing, reviewing and refactoring code: surfaces assumptions, avoids overcomplication, keeps changes surgical, and verifies success. Use whenever code is about to be written or changed. Not for grading code: use built-in /code-review.'
---

# Thinking contracts

Bias toward caution; use judgment for trivial tasks.

## 1. Think Before Coding

- State assumptions and competing interpretations; never choose silently. Offer simpler approaches and challenge suboptimal requests.
- Complete work independent of uncertainties first. If interpretations yield materially different work, name the ambiguity and ask at most 2 questions before output; otherwise state an assumption and proceed.
- Batch independent reads/searches in one message.
- Prove referenced scripts, files, helpers and symbols exist before documenting/testing against them. Missing items are proposals, never facts.

## 2. Simplicity First

- Before adding code, check reuse with tree-sitter `find_similar_code`; for impacted files and callers follow `../_shared/references/lsp-navigation.md` (code graph first when present).
- Stop at the first sufficient solution source: need to exist at all, existing code, standard library, native platform, installed dependency, new code, new dependency last. Name the cost of skipping; skip if nothing breaks. Consult lang-* for language-specific choices.
- No unrequested features/configurability, single-use abstractions or impossible-scenario error handling. Rewrite 200 lines if 50 suffice.
- Before a new type/interface/config knob/layer, give one sentence proving the simpler form insufficient. If difficult, keep it simple. An abstraction must reduce reader context and remove more concepts than it adds.
- Materialize only as needed: expression, named helper, file, type, package, module/service. Name recurring rules as helpers first; keep concepts contiguous, avoid extraction of obvious lines that adds navigation.
- State deliberate scope ceilings as `skipped: X, add when Y`, with an observable trigger, never “later”. Put this in reply, phase or commit body, not a code comment.
- Implement supplied mockups/specs/interactions as given. Raise alternatives before substituting them.
- Simplify if a senior engineer would call the result overcomplicated.

## 3. Surgical Changes

Every changed line must trace to the request. Match existing style; do not improve adjacent code/comments/formatting or refactor unbroken code. Mention unrelated dead code without deleting it. Remove only imports, variables and functions your changes orphaned, unless broader cleanup was requested.

Edit files with the Edit tool. Shell in-place edits (`perl -pi`, `sed -i`) are only for single-line, ASCII-only substitutions across many files, after `grep` previewed the match set; never for multi-line or structural changes or lines carrying non-ASCII text. Then read the diff of every touched file: the `check-inplace` hook catches broken Go and invalid UTF-8, not garbled lines that still parse.

## 4. Goal-Driven Execution

Define verifiable goals and loop until verified: validation requires invalid-input tests; bugfixes require a reproducer made green; refactors require tests passing before and after.

After two fixes sharing one premise fail the same check, stop fixing: write that premise in one sentence and run an observation that would come out differently were it false. Write no further fix until it holds.

For multi-step work, state a brief plan:
```
1. [Step] -> verify: [check]
2. [Step] -> verify: [check]
3. [Step] -> verify: [check]
```
