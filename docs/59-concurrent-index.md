# 59. Verify a PostgreSQL index after a concurrent build

[Русская версия](ru/59-concurrent-index.md) · [Runnable example](../lessons/59-concurrent-index/main.go) · [Tests](../lessons/59-concurrent-index/main_test.go)

Lesson 58 separated installing a check from validating existing rows. A concurrent index build has its own intermediate states. The reference chat backend inspects `pg_index` when it checks existing indexes during migration repair. Here we watch what happens when a unique index for a notification job's delivery key fails to build.

## Build, verify, recover

A regular index build blocks writes to the table until the build finishes. `CONCURRENTLY` allows ordinary writes while PostgreSQL performs extra scans and waits for transactions. Run it as a standalone command outside an explicit transaction block. A migration runner that wraps each migration in a transaction needs a separate path for this operation. [PostgreSQL 17 CREATE INDEX](https://www.postgresql.org/docs/17/sql-createindex.html#SQL-CREATEINDEX-CONCURRENTLY)

This SQL fragment uses `demo` as an illustrative schema name. The [runnable Go example](../lessons/59-concurrent-index/main.go) creates an isolated fixture schema and runs the statement with `db.ExecContext`.

```sql
CREATE UNIQUE INDEX CONCURRENTLY jobs_event_key_idx
ON demo.jobs (event_key)
```

The demo inserts two rows with the same key. The build fails with SQLSTATE `23505`, and the catalog still contains the named index with `indisvalid = false`. `IF NOT EXISTS` only checks the name and can silently skip that existing index. In a real rollout, investigate the offending data and identify which index is safe to rebuild before applying any repair. The demo owns both the duplicate row and the failed index, so it removes the fixture duplicate, drops the failed index with `DROP INDEX CONCURRENTLY`, and retries. Check the catalog again after the new build. [PostgreSQL 17 pg_index](https://www.postgresql.org/docs/17/catalog-pg-index.html)

A failed build can occur after writes have started maintaining the index. PostgreSQL may still enforce uniqueness if the concurrent unique build failed in the second scan. Check both the catalog state and what happened to writes before deciding how to recover.

## Check from the repository root

Use disposable PostgreSQL 17 and set `DATABASE_URL` and `POSTGRES_TEST_URL` using [the setup in lesson 54](54-pool-wait.md). The example and tests create and remove their own schemas. Use a database account that can create schemas in the disposable database.

```sh
go run ./lessons/59-concurrent-index
gofmt -l lessons/59-concurrent-index/*.go
go test -count=1 -v ./lessons/59-concurrent-index
go test ./...
go test -race ./...
go vet ./...
```

```text
after failed build: valid=false
after rebuild: valid=true
```

The tests verify a real invalid index after a failed build, successful rebuild and unique enforcement, and rejection inside an explicit transaction with SQLSTATE `25001`. They skip when `POSTGRES_TEST_URL` is missing.

## Practice · Report duplicate event keys

Complete `duplicateKeys(ctx context.Context, db *sql.DB, schema string, limit int) ([]duplicateKey, error)` in [practice.go](../lessons/59-concurrent-index/practice.go). Use the supplied fixture schema and its `jobs` table. Run the report before attempting the build.

1. Accept limits from 1 to 10. Return `errDuplicateLimit` for other values before using the database.

2. Use one read-only query. Return up to `limit` distinct repeated event keys, each with its total count. Order by key ascending with the PostgreSQL `"C"` collation. Return an empty result without error if no key is repeated.

3. Preserve database and context errors and return no rows on error. Use the provided [practice tests](../lessons/59-concurrent-index/practice_test.go) with PostgreSQL.

```sh
go test -tags practice -count=1 -v ./lessons/59-concurrent-index -run '^TestPractice'
```

## Common mistakes and completion

Apply the limit to grouped results so each count includes every row for that key. A clean report reflects one query snapshot. Concurrent writers can introduce duplicates after it, so always handle the error from the build and check the resulting index. Test the actual schema and index definition in production migration checks as well as its catalog flags.

Complete the practice when the tagged tests pass and you can explain how a concurrent write can invalidate the preflight result.
