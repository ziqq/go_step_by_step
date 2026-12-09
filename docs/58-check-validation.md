# 58. Stage and validate a PostgreSQL CHECK constraint

[Русская версия](ru/58-check-validation.md) · [Runnable example](../lessons/58-check-validation/main.go) · [Tests](../lessons/58-check-validation/main_test.go)

The chat backend adds a video metadata check with `NOT VALID`. This lesson applies the same migration pattern to a simpler table. Imagine that an old notification worker wrote status `queued`, while the current workers use `pending`, `processing`, and `delivered`.

## Enforce, repair, validate

First deploy writers that use the accepted values. Add the check in its own short transaction and commit. PostgreSQL then enforces it on inserted and updated rows. Existing rows stay readable, including rows that still contain `queued`.

This SQL fragment comes from the [runnable Go example](../lessons/58-check-validation/main.go). The example creates a temporary table on one connection and runs each statement with its own implicit transaction.

```sql
ALTER TABLE pg_temp.lesson58_jobs ADD CONSTRAINT lesson58_status_check
CHECK (status IN ('pending', 'processing', 'delivered')) NOT VALID
```

Adding a `CHECK` this way skips the initial scan but can still wait for an `ACCESS EXCLUSIVE` lock. Keep the installation transaction short. Check the existing data and repair known values in separate transactions. Leave unknown values for investigation.

Finish with a separate command that scans existing rows. It takes a `SHARE UPDATE EXCLUSIVE` lock, which permits ordinary writes but can conflict with other maintenance or DDL. Keep the scan out of the installation transaction so it runs after the stronger lock has been released. [PostgreSQL 17 ALTER TABLE](https://www.postgresql.org/docs/17/sql-altertable.html)

```sql
ALTER TABLE pg_temp.lesson58_jobs VALIDATE CONSTRAINT lesson58_status_check
```

A failed validation leaves the committed check in place. The example uses SQLSTATE `23514` and the constraint name to identify the expected failure. The tests read `pg_constraint.convalidated` for the specific table to distinguish an installed check from a validated one.

## Check from the repository root

Use disposable PostgreSQL 17 and set `DATABASE_URL` and `POSTGRES_TEST_URL` using [the setup in lesson 54](54-pool-wait.md).

```sh
go run ./lessons/58-check-validation
gofmt -l lessons/58-check-validation/*.go
go test -count=1 -v ./lessons/58-check-validation
go test ./...
go test -race ./...
go vet ./...
```

```text
legacy status rejected on insert
validation blocked by an old row
constraint validated
```

The PostgreSQL test checks that new invalid inserts and updates fail, a legacy row stays readable, and validation succeeds only after repair. It uses a session-local table and does not measure lock duration on a shared table. Database tests skip when `POSTGRES_TEST_URL` is missing.

## Practice · Repair a bounded batch of legacy statuses

Complete `backfillBatch(ctx context.Context, conn *sql.Conn, limit int) ([]int64, error)` in [practice.go](../lessons/58-check-validation/practice.go). Assume a single migration worker calls it on the connection that owns the temporary table, after the check has been installed.

1. Accept limits from 1 to 10. Return `errBatchLimit` for any other limit before using the connection.

2. In one SQL statement, change up to `limit` rows from `queued` to `pending`. Pick the lowest eligible IDs and return only the changed IDs in ascending order. Return an empty result without error when no eligible row remains. Leave every other status and the constraint state alone.

3. Preserve database and context errors and return no IDs on error. Use the existing [practice tests](../lessons/58-check-validation/practice_test.go) against PostgreSQL.

```sh
go test -tags practice -count=1 -v ./lessons/58-check-validation -run '^TestPractice'
```

## Common mistakes and completion

An older writer that still sends `queued` will start getting constraint violations as soon as the check is installed. Every new row version must satisfy the check, so updating a different column on an old invalid row can also fail. Keep the column's `NOT NULL` declaration because a `CHECK` accepts a result of SQL UNKNOWN. Run validation as its own step so a failed scan leaves the installed check in place.

The practice is complete when the tagged tests pass and you can explain why an empty backfill batch still leaves validation blocked by an unknown historical status.
