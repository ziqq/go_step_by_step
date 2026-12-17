# 64. Acquire PostgreSQL locks in a consistent order

[Русская версия](ru/64-lock-order.md) · [Runnable example](../lessons/64-lock-order/main.go) · [Tests](../lessons/64-lock-order/main_test.go)

Lesson 62 inspected a session waiting for a lock. Now two transactions each hold a resource the other needs. That cycle is a deadlock. PostgreSQL breaks it by aborting one transaction with SQLSTATE `40P01`. The application cannot rely on which transaction will survive. [PostgreSQL locking and deadlocks](https://www.postgresql.org/docs/17/explicit-locking.html#LOCKING-DEADLOCKS) · [SQLSTATE codes](https://www.postgresql.org/docs/17/errcodes-appendix.html)

## Give every caller the same order

The [Go example](../lessons/64-lock-order/main.go) uses two connections. In the first run, one transaction locks key 1 and the other locks key 2. Only after both acquisitions succeed does each transaction request the other's key. In the second run, both request key 1 before key 2. The second transaction may still wait for key 1, but it holds no key the first transaction needs.

This SQL fragment shows the shared order for one transaction. Both calls reserve keys in an application-defined namespace. PostgreSQL releases these transaction-scoped advisory locks at commit or rollback. [Advisory lock functions](https://www.postgresql.org/docs/17/functions-admin.html#FUNCTIONS-ADVISORY-LOCKS)

```sql
-- Inside a transaction, using lesson namespace 64001.
SELECT pg_advisory_xact_lock(64001, 1);
SELECT pg_advisory_xact_lock(64001, 2);
```

In the reference chat backend, the upload quota transaction takes the tenant advisory lock before the owner advisory lock. Any code path that needs both has to follow the same order. The demo instead orders IDs within one namespace so you can reproduce the two outcomes without writing any tables.

## Check from the repository root

Use disposable PostgreSQL 17 and set `DATABASE_URL` and `POSTGRES_TEST_URL` using [lesson 54](54-pool-wait.md). Run one demo or integration test at a time against this database. The example uses fixed keys.

```sh
go run ./lessons/64-lock-order
gofmt -l lessons/64-lock-order/*.go
go test -count=1 -v ./lessons/64-lock-order
go test ./...
go test -race ./...
go vet ./...
```

```text
opposite order: one 40P01 and one commit
shared order: two commits
```

The integration test checks both transaction outcomes without assuming which session gets `40P01`. Without `POSTGRES_TEST_URL`, it skips. A separate unit test distinguishes wrapped deadlocks from lock timeouts, serialization failures, and cancellation.

## Practice · Plan a batch of lock IDs

Implement `orderedLockIDs(ids []int32) ([]int32, error)` in [practice.go](../lessons/64-lock-order/practice.go). IDs represent resources in one lock namespace. Plan the order in Go before opening a transaction.

1. Return the distinct positive IDs in ascending order. Nil and empty input both succeed with an empty result.

2. If any ID is zero or negative, return `errInvalidLockID` and no IDs.

3. Keep the input unchanged on every path. Any nonempty result must have independent backing storage.

```sh
go test -tags practice -count=1 -v ./lessons/64-lock-order -run '^TestPractice'
```

## Common mistakes and completion

Keep the locks on the same `*sql.Tx` until it ends. A call on `*sql.DB` can use another connection and release a transaction-level lock when the statement finishes. An increasing order prevents cycles only among callers following that order for the same resources. Keep the context deadline because ordinary lock waits remain possible.

The practice is complete when the tagged tests pass and you can draw the wait edges for both runs. Check that the batches `[3, 1, 3]` and `[2, 1]` request their shared ID in the same position relative to their other locks.
