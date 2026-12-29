# 68. Find idle transactions in PostgreSQL

[Русская версия](ru/68-idle-transactions.md) · [Runnable example](../lessons/68-idle-transactions/main.go) · [Tests](../lessons/68-idle-transactions/main_test.go)

A connection can wait for its client while a transaction is still open. The transaction may continue to hold locks or keep an old snapshot that delays cleanup by VACUUM. The `statement_timeout` from [lesson 67](67-statement-budget.md) only applies while a statement runs. PostgreSQL has a separate `idle_in_transaction_session_timeout` that can end a session waiting too long in an open transaction. [PostgreSQL client timeouts](https://www.postgresql.org/docs/17/runtime-config-client.html#GUC-IDLE-IN-TRANSACTION-SESSION-TIMEOUT)

In the chat backend, `LoadMessageHistory` reads a page and its revision in one read-only `REPEATABLE READ` transaction. It commits after those reads and defers a rollback for errors. Keep work such as calling a remote service out of that transaction so the snapshot can be released promptly.

## Observe one session from another

The example checks out a Go `*sql.Conn`, reads its backend PID with `pg_backend_pid()`, and runs a statement inside a read-only transaction. A query through `*sql.DB` uses a second connection while the first one stays checked out. This SQL fragment reads the target's state without selecting any SQL text.

```sql
SELECT pid, state, xact_start, state_change
FROM pg_stat_activity
WHERE pid = $1 AND datname = current_database();
```

- `idle in transaction` means that the transaction is open and PostgreSQL is waiting for another client command.

- `idle in transaction (aborted)` means that a statement failed and the client still needs to end the failed transaction. The example uses division by zero and then rolls back.

- `idle` after rollback means that the connection is available to run another command with no open transaction.

Use `state_change` to measure how long the backend has been in its **current state**. Use `xact_start`, when available, to measure the age of its transaction. An old transaction can have entered its current idle state just moments ago. [PostgreSQL activity statistics](https://www.postgresql.org/docs/17/monitoring-stats.html#MONITORING-PG-STAT-ACTIVITY-VIEW)

## Check from the repository root

Start disposable PostgreSQL 17 and set `DATABASE_URL` and `POSTGRES_TEST_URL` as shown in [lesson 54](54-pool-wait.md).

```sh
go run ./lessons/68-idle-transactions
gofmt -l lessons/68-idle-transactions/*.go
go test -count=1 -v ./lessons/68-idle-transactions
go test ./...
go test -race ./...
go vet ./...
```

```text
idle in transaction
idle in transaction (aborted)
idle
```

The integration test checks the three states for the same backend and verifies that `xact_start` becomes NULL after rollback. Without `POSTGRES_TEST_URL`, it skips.

## Practice · Report transactions that have been idle too long

Implement `staleIdlePIDs(samples []activitySample, now time.Time, minIdle time.Duration) ([]int, error)` in [practice.go](../lessons/68-idle-transactions/practice.go). The input is a recorded snapshot with one row per PID. Work with the supplied rows and clock value only.

1. Require a positive `minIdle`. Otherwise return no PIDs and `errInvalidIdleAge`.

2. Include only `idle in transaction` and `idle in transaction (aborted)` with a valid `state_change` at least `minIdle` old. Include the exact threshold. Skip missing and future timestamps. `xact_start` may be NULL in the aborted state and is irrelevant to eligibility.

3. Return PIDs with the oldest `state_change` first. Break ties by ascending PID and leave the input slice unchanged. Return no PIDs and no error for an empty snapshot with a valid threshold.

```sh
go test -tags practice -count=1 -v ./lessons/68-idle-transactions -run '^TestPractice'
```

## Common mistakes and completion

Run the observation query on a separate connection with room in the pool for both sessions. A query on the target would wake it up and observe its own activity. Keep the observation queries outside a long-running transaction, where PostgreSQL can reuse cached activity information. Account for nullable activity fields and the role's visibility when observing other users' sessions. [PostgreSQL statistics snapshots and access](https://www.postgresql.org/docs/17/monitoring-stats.html#MONITORING-STATS-VIEWS)

Finish when the tagged tests pass and you can explain why a connection can be idle after rollback, and why the filter measures time since the state change.
