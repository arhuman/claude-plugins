# Robustness and Trust Boundaries

Each gate names the proof that closes it. `make audit` runs the [semgrep packs](../../_shared/references/semgrep/) (`go-robustness.yml`, `go-tests.yml`) on the visible shapes.

## Terminal Errors

Check `scanner.Err()` after every `bufio.Scanner` loop and `rows.Err()` after every `sql.Rows` loop. `bufio.Scanner` also stops on a token over its buffer: set `scanner.Buffer` or use `bufio.Reader`. Proof: a test with an over-limit line or failing reader asserts the error surfaces.

## Transactions

`defer tx.Rollback()` right after `BeginTx` (a no-op after `Commit`). Error-path rollback alone leaks the transaction on a panic. Writes that must land together (delete-then-insert replace, row and counter, parent and children) share one transaction; validate every field before the first write. Proof: a test fails the second write and asserts the first is gone.

## Conditional State Transitions

A write depending on an earlier read (claim a job, consume a token or invite, rotate a refresh token, demote the last admin, next version) puts that value in its `WHERE` (`AND revoked_at IS NULL`, `AND state = $prev`) and checks `RowsAffected() == 1`. A multi-row invariant (one run per source, one admin left) needs a unique index or `SELECT ... FOR UPDATE` in one transaction; a process-local mutex does not span replicas. Proof: two concurrent calls, exactly one succeeds.

## Atomic File Replacement

No in-place `os.WriteFile` on a config, state or user file (a full disk or kill truncates it): `os.CreateTemp(filepath.Dir(path), ...)`, `Sync`, `Close`, `os.Rename`, never a fixed temp name (`path+".tmp"`). One helper per module; lock read-modify-write cycles. Proof: a failing writer leaves the original intact.

## Bounded Reads Fail Loudly

A size cap rejects, never truncates: read `limit+1` bytes through `io.LimitReader` and error when more arrived; mark an intended excerpt (error body) as such. Proof: `limit+1` bytes return the error.

## Reads Inside Loops

No query, file read or re-parse per element inside a loop unless the bound is stated and tested. Fetch the set in one statement, or parse once and pass the value down. Proof: a test that counts reads or queries and fails above the bound.

## Downloaded Artifacts

A model, tokenizer or binary fetched at runtime is code-equivalent input. Pin the source revision (never `main` or `latest`), compare its SHA-256 to a digest committed in the repo, and refuse on mismatch before it is cached, extracted or loaded. Proof: a test with a fake artifact accepts the right digest and rejects a wrong one before any load.

## Fail Closed on Missing Security Config

An empty secret, key list, CA pin or CSRF token, or a shipped placeholder, fails startup; `if secret != "" { verify }` makes an unset variable open access. Proof: startup fails with each security setting empty.

## Outbound URLs from Users

Fetch a user-, tenant- or document-supplied URL (webhook, OIDC issuer, avatar, import) through a `net.Dialer.Control` that rejects a loopback, private, link-local, unspecified (`0.0.0.0`, `::`) or multicast resolved IP; re-check or disable redirects. Hostname or prefix checks fall to DNS, redirects and `user@host`. Proof: `127.0.0.1`, `[::1]`, `0.0.0.0`, `169.254.169.254`, a name resolving to loopback and `http://allowed@evil/` are each refused.

## Client Identity and Redirects

Trust `X-Forwarded-For` only behind a configured proxy, in one package every limiter and audit line imports. Maps keyed by client data (IP, Origin, token) are bounded with eviction. A post-login redirect is a path: reject a scheme, host, leading `//` or backslash. Proof: a forged `X-Forwarded-For`, a stream of distinct keys, `/\evil.com`.

## Untrusted Text in Structured Files

Text from users or agents written into a file with fixed headings or frontmatter (Markdown, YAML, OKF) is data, not structure. Collapse newlines and neutralize leading heading markers in every free-text field. Proof: a table-driven test feeds `"x\n## Forged"` into each field and asserts the heading set survives a render and parse round trip.

## One Owner per Rule

A status or priority vocabulary, a default, a limit or a config-to-struct mapping lives in one package that every surface (CLI, MCP, HTTP, schema) imports. A second literal copy is a defect; if one cannot be removed (schema, doc), pin it with a test that fails when the sets differ. Two surfaces exposing one operation share the default and the meaning of zero. Proof: [Contract Parity](testing.md#contract-parity).
