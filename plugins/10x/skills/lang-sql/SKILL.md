---
name: lang-sql
description: 'PostgreSQL-first SQL best practices and patterns. Use when working with SQL files, writing migrations, or reviewing schema design. Not for application-layer query code (GORM, drivers): use the `lang-go` skill.'
---

# lang-sql

Rules for correct, maintainable, production-safe SQL: schema, migrations, queries, indexes.

**Dialect**: PostgreSQL. For MariaDB/Oracle/MSSQL the principles hold but `IDENTITY`, `JSONB`, partial indexes and `ON CONFLICT` need translation: say so when reviewing non-Postgres SQL. Docs: https://www.postgresql.org/docs/current/

## Schema

- Surrogate keys: `BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY` (`SERIAL` is legacy).
- `TEXT` over `VARCHAR(n)` unless the limit means something (`VARCHAR(45)` for IPv4/IPv6 addresses, `VARCHAR(500)` for tokens).
- Datetimes are `TIMESTAMPTZ`, never `TIMESTAMP`; audit columns `TIMESTAMPTZ NOT NULL DEFAULT NOW()`.
- Optional columns say `DEFAULT NULL` explicitly.
- Enforce `UNIQUE` and domain rules (`CHECK`) in the table, not only in the application. A `CHECK` on an enum-like column lists every valid value.
- Lifecycle states: a `VARCHAR` column with `CHECK (state IN (...))`, the transition flow documented in `COMMENT ON COLUMN`.
- `ON DELETE CASCADE` when child rows are meaningless without the parent. Dropping an FK to preserve history is allowed only with a migration comment stating the trade-off; never drop one silently.
- `JSONB`, never `JSON`, and only for variable or large structures; a field queried by value is normalized instead.
- Keep business logic (scoring, state transitions) in the application, not in SQL.

## Migrations

- One concern per file, numbered `NN-description.sql`, with a header comment: what, why (Purpose), affected objects (Impact), any integrity or performance Trade-off.
- Locate the project's migration directory first (`conf/initdb/`, `migrations/`, `db/migrations/`); adding a column always produces a migration there.
- Idempotent: `IF EXISTS` / `IF NOT EXISTS` on `DROP` and `CREATE INDEX`. Changing a `CHECK`: `DROP CONSTRAINT IF EXISTS`, then add the new one.
- Never add a column without a `DEFAULT` on a large live table (locks it on old PostgreSQL).
- Test on a local DB and replay the **whole chain** onto an empty volume: a migration green in isolation says nothing about its position. A constraint, index or FK added before the rename or backfill it depends on passes on a fresh database and breaks every deployed one, which replays only the tail. Order a `CHECK` after the rename producing its values and the backfill making existing rows satisfy it.
- Not reversible by default: write a rollback file only when rollback is planned.
- Ask for confirmation before generating a migration that drops a column or table.

## Queries

- Parameterize everything; never interpolate user input.
- List columns; no `SELECT *` in application queries. Explicit `INNER JOIN` / `LEFT JOIN`, never comma joins.
- Upsert with `ON CONFLICT ... DO UPDATE`, not SELECT then INSERT/UPDATE.
- `EXISTS (SELECT 1 ...)` to test existence, not `COUNT(*)`.
- CTEs (`WITH`) over deep nested subqueries; `COALESCE` for NULLs in calculations; `LAG()` for deltas between consecutive rows; `EXTRACT(EPOCH FROM interval) * 1000` for milliseconds.
- Partial indexes when the condition filters most rows (`WHERE session_token IS NOT NULL`). Justify every index on a high-write table.
- Unsure whether a query is slow: `EXPLAIN ANALYZE` before shipping.

## Style

Keywords UPPERCASE, identifiers `snake_case`, continuation lines indented one level, one column per line in `CREATE TABLE` and `ADD COLUMN` blocks.
