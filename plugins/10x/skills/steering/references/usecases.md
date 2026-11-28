# Use Cases

User intentions, stated without any technology: no REST, SQL, components or
file names. This file is the sole use-case-id authority. The PRD owns
requirements; a requirement traces back to the use cases that motivate it
through the optional `UC` column of its Requirements table, and a
cross-cutting requirement (security, performance) legitimately carries none.

## Use cases

Ids are stable for life: never renumbered, never reused. A dropped use case
moves to `dropped`, it is not deleted, or the `Refs: UC-3` of past phases
point at nothing. Plan phases cite these ids.

`Journey` groups use cases by business journey. It is a label in this table,
not a separate artifact.

| # | Use case | Journey | Priority | Status |
|---|----------|---------|----------|--------|
| UC-1 | TODO | TODO | must | candidate |

Priority: `must` | `should` | `could`. Status: `candidate` | `selected` | `done` | `dropped`.

## UC detail

Write a detail section only when a use case becomes `selected`, never for a
`candidate`: the detail is what the serving phases are built against, and
detailing a candidate freezes intent nobody approved.

### UC-1 - <name>

- Goal: TODO: what the user is trying to achieve, in their words.
- Preconditions: TODO: what is true before the journey starts.
- Nominal flow: TODO: the steps of the happy path, end to end.
- Variants: TODO: alternative paths; each becomes its own phase citing this same UC.
- Postconditions: TODO: what is true when the nominal flow completes.
- Simplicity criteria: TODO: how you tell the journey stayed simple (step count, decisions, time).

## Deferred / roadmap

Deliberately not in v1, recorded so nobody re-proposes them as gaps:

- A dedicated journeys artifact detailing each journey; the `Journey` column
  carries the grouping until a real need proves it insufficient.
- Maturity metrics: use-case coverage ratio, median actions per journey.
- A standalone `grill-me` command, if the integrated steering mode (see the
  steering skill) proves too narrow in practice.
