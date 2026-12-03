# 54. Cancel a read waiting for a database connection

[Русская версия](ru/54-pool-wait.md) · [Runnable example](../lessons/54-pool-wait/main.go) · [Tests](../lessons/54-pool-wait/main_test.go)

In lesson 53 the query reached PostgreSQL and waited for a row lock. Here it can wait before any SQL runs. The chat backend sets separate limits for open and idle connections. This example sets both to one so you can hold that connection and observe what the next request does.

## Run it

Start disposable PostgreSQL in one terminal. The password below is only for this local demo.

```sh
docker run --rm --name go-lesson54 \
  -e POSTGRES_PASSWORD=lesson54_local \
  -p 127.0.0.1:55454:5432 postgres:17-alpine
```

From the repository root in another terminal:

```sh
export DATABASE_URL='postgres://postgres:lesson54_local@127.0.0.1:55454/postgres?sslmode=disable'
export POSTGRES_TEST_URL="$DATABASE_URL"
go run ./lessons/54-pool-wait
go test -count=1 -v ./lessons/54-pool-wait
go test ./...
go test -race ./...
go vet ./...
```

```text
pool wait deadline recognized: true
read after release: hello
```

Stop the container with Ctrl-C when finished. The example creates a lesson-specific table and inserts its seed row if missing. Tests use disposable schemas. Without POSTGRES_TEST_URL the database tests skip.

## Trace the read

A shared sql.DB manages a pool. SetMaxOpenConns bounds open connections. SetMaxIdleConns limits how many unused connections stay open for reuse. Size the pool with the database budget and number of service replicas in mind.

The demo reserves its sole connection with DB.Conn. ReadBody uses QueryRowContext, so its caller context covers both pool acquisition and SQL execution. With the slot held, the short deadline expires in Go. Closing the reservation lets a later read reach PostgreSQL.

The following fragment runs inside ReadBody. The full example is linked above. The caller must authorize the tenant and conversation before this storage call.

```go
var body string
err := s.db.QueryRowContext(ctx, `SELECT body FROM lesson54_messages
    WHERE tenant_id=$1 AND conversation_id=$2 AND id=$3`,
    key.TenantID, key.ConversationID, key.MessageID).Scan(&body)
```

Scan finishes the single-row operation and reports its error. Only sql.ErrNoRows maps to errNotFound. Tests observe WaitCount while the reserved slot is held, then cancel a waiter or release the slot. A separate connection holds a table lock in another test, so cancellation is also checked after SQL starts. Recovery means the next read works even if the driver discarded the canceled connection.

## Practice · Give acquisition its own deadline

Add ReadWithAcquireBudget(ctx context.Context, key messageKey, acquireMillis int) (string, error) and errPoolWait. Keep ReadBody's contract.

1. Check caller context and key first. Require a budget of 1–5000 milliseconds before accessing the database. Use a child context solely for DB.Conn. Cancel the child when acquisition returns. Run the same scoped SELECT on the acquired connection with the caller context, and close the lease on every exit.

2. Preserve caller cancellation and deadlines. If acquisition fails because its own deadline expired while the parent remains live, return empty text and an error matching errPoolWait and context.DeadlineExceeded. Preserve other errors, including connection failures and errors from the query.

3. Test a held slot, an earlier parent deadline, invalid input, release and successful read, and a query failure. Hold a table lock through a separate pool to prove a query can finish after the acquisition budget has passed. Cancel a query and check that its error does not match errPoolWait. Join workers and prove the same pool can serve a subsequent read.

## Common mistakes

- Opening a pool per request defeats the per-process limit.

- A connection cap controls open connections. Waiting request count still needs upstream admission control.

- Asking the same pool for another connection while holding its only slot waits on your own lease.

- Applying the acquisition context to SQL turns a connection budget into a query deadline.

Completion requires passing the real PostgreSQL tests, root checks, and practice tests. Explain how you distinguished waiting in Go from waiting on a PostgreSQL lock. See [Managing connections](https://go.dev/doc/database/manage-connections).
