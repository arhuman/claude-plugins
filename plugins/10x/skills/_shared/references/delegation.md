# Delegation briefs

Every brief a 10x skill writes for a subagent (`coder-agent`, `fixer-agent`,
`tester-agent`, `docker-agent`, a chained loop turn) carries, in this order:

1. The goal, in one sentence, before the task.
2. The task, its scope as file paths (pointers, never pasted content), and
   the done predicate: the command whose exit code decides it.
3. This line, verbatim:

   > The bar in this brief is the whole bar: add no gate, check or review
   > round above it and widen no scope. Make any choice you can undo and
   > report it; stop only for an irreversible one.

A retry or fix round goes to a fresh subagent with the original brief, every
later directive, and the failed attempt's report and change-id. Resume an
existing subagent only when it holds state costly to move: uncommitted edits
in its workspace or a process it still runs.

A delegate's report is a claim. The dispatcher reruns the deciding command
before acting on it.
