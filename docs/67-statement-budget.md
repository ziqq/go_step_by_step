# 67. Set a PostgreSQL time budget for each statement

[Русская версия](ru/67-statement-budget.md) · [Runnable example](../lessons/67-statement-budget/main.go) · [Tests](../lessons/67-statement-budget/main_test.go)

Lesson 65 used `lock_timeout` to demonstrate a conflict. It limits time spent acquiring a lock. A query can also run for too long with no lock conflict. `statement_timeout` limits each SQL statement on the server. It covers both execution and lock waits within that statement. Keep a Go context deadline for the whole operation, including getting a connection and running multiple statements. [PostgreSQL client timeouts](https://www.postgresql.org/docs/17/runtime-config-client.html#GUC-STATEMENT-TIMEOUT)

## Scope the setting to one transaction

In the reference chat backend, replay and cleanup use context-aware SQL operations. A server-side statement budget can complement the caller's context for work such as a replay page. The [Go example](../lessons/67-statement-budget/main.go) pins one connection and runs this SQL fragment inside a transaction.

```sql
SET LOCAL statement_timeout = '75ms';
SELECT pg_sleep(1);
```

PostgreSQL returns `57014` for the canceled statement. This example controls the cause by setting a short server timeout and a longer context deadline. In general, the same SQLSTATE can also indicate other query cancellation. The transaction must roll back after the error. `SET LOCAL` lasts only until the transaction ends, so the example checks the old value and runs a quick query on the same connection after rollback. [PostgreSQL SET](https://www.postgresql.org/docs/17/sql-set.html) · [SQLSTATE codes](https://www.postgresql.org/docs/17/errcodes-appendix.html)

## Check from the repository root

Start disposable PostgreSQL 17 and set `DATABASE_URL` and `POSTGRES_TEST_URL` using [lesson 54](54-pool-wait.md).

```sh
go run ./lessons/67-statement-budget
gofmt -l lessons/67-statement-budget/*.go
go test -count=1 -v ./lessons/67-statement-budget
go test ./...
go test -race ./...
go vet ./...
```

```text
slow statement: SQLSTATE 57014
same connection: timeout restored and SELECT 1 succeeded
```

The integration test starts with a two-second session setting and verifies that the example restores it. Without `POSTGRES_TEST_URL`, the integration test skips.

## Practice · Run work with a transaction-local budget

Implement `withStatementBudget(ctx context.Context, db *sql.DB, millis int, work func(context.Context, *sql.Tx) error) error` in [practice.go](../lessons/67-statement-budget/practice.go). The caller provides a non-nil callback that uses the transaction it receives.

1. Accept budgets from 1 through 5000 milliseconds. For other values, return `errInvalidStatementBudget` before opening a transaction or calling the callback.

2. Begin a transaction with the supplied context. Set `statement_timeout` locally from a bound value, then call `work` once with that context and transaction. If `work` succeeds, commit.

3. Roll back on failure and preserve the cause, including a callback error or PostgreSQL error. Surface commit errors. The prior session setting must survive both commit and rollback.

```sh
go test -tags practice -count=1 -v ./lessons/67-statement-budget -run '^TestPractice'
```

## Common mistakes and completion

A session-level `SET` can leak a budget to the next operation using the pool. Use `set_config` with its local flag when the setting value comes from a parameter. Run the callback queries on the transaction so they inherit its settings. Separate statements each get their own budget. A series of statements may take longer than the budget for any one of them. [PostgreSQL configuration functions](https://www.postgresql.org/docs/17/functions-admin.html#FUNCTIONS-ADMIN-SET)

The practice is complete when the tagged tests pass and you can explain why a write followed by a canceled statement is rolled back and why the next caller sees the original timeout.
