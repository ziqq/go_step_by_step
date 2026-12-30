# 69. Limit idle time in a PostgreSQL transaction

[Русская версия](ru/69-idle-transaction-timeout.md) · [Runnable example](../lessons/69-idle-transaction-timeout/main.go) · [Tests](../lessons/69-idle-transaction-timeout/main_test.go)

In [lesson 68](68-idle-transactions.md), a separate connection observed a backend that was waiting for its client. Here PostgreSQL limits that wait with `idle_in_transaction_session_timeout`. When the limit expires, PostgreSQL closes the session and rolls back the open transaction. The Go pool can still serve a later query on a different connection. [PostgreSQL client timeouts](https://www.postgresql.org/docs/17/runtime-config-client.html#GUC-IDLE-IN-TRANSACTION-SESSION-TIMEOUT)

A statement budget from [lesson 67](67-statement-budget.md) applies during a SQL statement. The idle budget applies between commands while a transaction is open. A Go context can bound the whole operation, including pool acquisition. In the reference chat backend, `LoadMessageHistory` reads its page and revision together and closes the read-only transaction before returning. That short lifetime keeps the snapshot from being held while the caller does other work.

## Set a budget for one transaction

This SQL fragment runs inside the example's transaction. The third argument of `set_config` scopes the value to that transaction. The example uses a deliberately short limit in a disposable database.

```sql
SELECT pg_backend_pid(),
       set_config('idle_in_transaction_session_timeout', '250ms', true);
```

The transaction stops issuing commands. A separate connection reads `pg_stat_activity` periodically with a bounded Go context until the original PID disappears. The example checks that commit fails and a new query through the pool succeeds on a different backend. Checking the PID gives evidence of session loss without depending on the exact error returned by the connection or driver. PostgreSQL defines `25P03` for an idle-in-transaction timeout, but a Go caller may only see a connection error. [PostgreSQL SQLSTATE codes](https://www.postgresql.org/docs/17/errcodes-appendix.html)

## Check from the repository root

Start disposable PostgreSQL 17 and set `DATABASE_URL` and `POSTGRES_TEST_URL` as shown in [lesson 54](54-pool-wait.md).

```sh
go run ./lessons/69-idle-transaction-timeout
gofmt -l lessons/69-idle-transaction-timeout/*.go
go test -count=1 -v ./lessons/69-idle-transaction-timeout
go test ./...
go test -race ./...
go vet ./...
```

```text
idle transaction: PostgreSQL closed the session
commit: failed
pool: SELECT 1 succeeded on another backend
```

The integration test runs the same sequence. It skips when `POSTGRES_TEST_URL` is unset.

## Practice · Classify the observed transaction error

Implement `classifyTxFailure(err error) txFailure` in [practice.go](../lessons/69-idle-transaction-timeout/practice.go). Classify a single error or its chain of wrappers using the constants in that file.

1. Return `failureNone` for nil. Map `context.Canceled` to `failureContextCanceled` and `context.DeadlineExceeded` to `failureContextDeadline`.

2. For a `*pgconn.PgError`, map `25P03` to `failureIdleTimeout`, `57014` to `failureQueryCanceled`, and `55P03` to `failureLockUnavailable`.

3. Recognize wrapped errors. Return `failureUnknown` for other errors, including EOF, `sql.ErrTxDone`, unrecognized SQLSTATE values, and ordinary text that happens to contain a code.

```sh
go test -tags practice -count=1 -v ./lessons/69-idle-transaction-timeout -run '^TestPractice'
```

## Common mistakes and completion

Polling through the transaction would send a new command to the session under observation. Give the pool room for two connections. Keep the Go deadline longer than the demo's idle budget so cancellation does not obscure the event. A pool that works after a disconnect tells you it can handle new queries. The vanished transaction still cannot commit. Treat an error label as diagnostic information. For example, `57014` can also mean a query was canceled for a reason other than `statement_timeout`.

Finish when the tagged tests pass and you can explain why the old PID disappears, why a new query can succeed, and what an EOF alone tells you about the timeout.
