# 70. Limit the whole PostgreSQL transaction

[Русская версия](ru/70-transaction-budget.md) · [Runnable example](../lessons/70-transaction-budget/main.go) · [Tests](../lessons/70-transaction-budget/main_test.go)

PostgreSQL 17 adds `transaction_timeout`, which bounds the lifetime of a transaction on the server. It applies while statements run and between statements. The per-statement limit from [lesson 67](67-statement-budget.md) and the idle limit from [lesson 69](69-idle-transaction-timeout.md) cover shorter parts of that lifetime. A Go deadline can also cover time spent waiting for a pool connection, before a transaction starts. [PostgreSQL client timeouts](https://www.postgresql.org/docs/17/runtime-config-client.html#GUC-TRANSACTION-TIMEOUT)

In the reference chat backend, `LoadMessageHistory` uses a read-only transaction to read data that must come from one snapshot. A whole-transaction budget covers that series of reads even when each statement finishes within its own limit.

## Compare two limits

This SQL fragment runs inside the example's transaction. The final argument to `set_config` limits each setting to that transaction.

```sql
SELECT set_config('transaction_timeout', '200ms', true),
       set_config('statement_timeout', '1s', true);
SELECT pg_sleep(2);
```

The example runs the same slow statement with two sets of limits.

- With a 200 ms statement limit and a 1 s transaction limit, PostgreSQL cancels the statement with `57014`. After rollback, a single-connection pool can reuse the same session.
- With a 200 ms transaction limit and a 1 s statement limit, PostgreSQL terminates the session with `25P04`. The next pool query uses a different backend PID.

A positive transaction limit takes precedence over statement and idle limits that are equal or longer. A shorter statement or idle limit can still apply, subject to the time remaining in the transaction. Zero disables each setting. [PostgreSQL SQLSTATE codes](https://www.postgresql.org/docs/17/errcodes-appendix.html)

## Check from the repository root

Start disposable PostgreSQL 17 and set `DATABASE_URL` and `POSTGRES_TEST_URL` as shown in [lesson 54](54-pool-wait.md).

```sh
go run ./lessons/70-transaction-budget
gofmt -l lessons/70-transaction-budget/*.go
go test -count=1 -v ./lessons/70-transaction-budget
go test ./...
go test -race ./...
go vet ./...
```

```text
transaction=1s statement=200ms: SQLSTATE 57014, same session=true
transaction=200ms statement=1s: SQLSTATE 25P04, same session=false
```

The integration test verifies the SQLSTATE and session reuse in each case. It skips when `POSTGRES_TEST_URL` is unset.

## Practice · Report the effective timeout plan

Implement `effectiveTimeouts(requested timeoutPlan) (timeoutPlan, error)` in [practice.go](../lessons/70-transaction-budget/practice.go). The inputs are durations for the transaction, statement and idle settings. Work with the provided values only.

1. Validate all three fields first. Each duration must be a whole number of milliseconds from 0 through 2,147,483,647 inclusive. Otherwise return an empty plan and `errInvalidBudget`.

2. Keep the transaction duration. When it is positive, set each statement or idle duration that is greater than or equal to it to zero in the returned plan.

3. Preserve all other durations. With a zero transaction duration, retain the other two values. The plan describes the settings that can apply, without predicting which deadline fires during a particular operation.

```sh
go test -tags practice -count=1 -v ./lessons/70-transaction-budget -run '^TestPractice'
```

## Common mistakes and completion

Use a longer Go deadline in the demonstration so the server can send the error first. A pool query that succeeds after a timeout does not tell you whether the old session survived. Compare backend PIDs and account for rollback. In other workloads, `57014` can also come from canceling a query for a different reason.

Finish when the tagged tests pass and you can explain the two SQLSTATE values, the effect of a tie, and why a late statement might hit the transaction limit before its own shorter limit expires.
