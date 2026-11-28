# Robustness and Trust Boundaries

Each gate names the proof that closes it.

## Terminal Errors

Check `scanner.Err()` after every `bufio.Scanner` loop and `rows.Err()` after every `sql.Rows` loop. `bufio.Scanner` also stops on a token over its buffer: set `scanner.Buffer` or use `bufio.Reader`. Proof: a test with an over-limit line or failing reader asserts the error surfaces.

## Transactions

`defer tx.Rollback()` right after `BeginTx` (a no-op after `Commit`). Error-path rollback alone leaks the transaction on a panic.

## Reads Inside Loops

No query, file read or re-parse per element inside a loop unless the bound is stated and tested. Fetch the set in one statement, or parse once and pass the value down. Proof: a test that counts reads or queries and fails above the bound.

## Downloaded Artifacts

A model, tokenizer or binary fetched at runtime is code-equivalent input. Pin the source revision (never `main` or `latest`), compare its SHA-256 to a digest committed in the repo, and refuse on mismatch before it is cached, extracted or loaded. Proof: a test with a fake artifact accepts the right digest and rejects a wrong one before any load.

## Untrusted Text in Structured Files

Text from users or agents written into a file with fixed headings or frontmatter (Markdown, YAML, OKF) is data, not structure. Collapse newlines and neutralize leading heading markers in every free-text field. Proof: a table-driven test feeds `"x\n## Forged"` into each field and asserts the heading set survives a render and parse round trip.

## One Owner per Rule

A status or priority vocabulary, a default, a limit or a config-to-struct mapping lives in one package that every surface (CLI, MCP, HTTP, schema) imports. A second literal copy is a defect; if one cannot be removed (schema, doc), pin it with a test that fails when the sets differ. Two surfaces exposing one operation share the default and the meaning of zero. Proof: [Contract Parity](testing.md#contract-parity).
