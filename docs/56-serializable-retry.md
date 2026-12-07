# 56. Retry the whole transaction after a serialization failure

[Русская версия](ru/56-serializable-retry.md) · [Runnable example](../lessons/56-serializable-retry/main.go) · [Tests](../lessons/56-serializable-retry/main_test.go)

Lesson 55 observed contention at the connection pool. This time both transactions obtain connections, but PostgreSQL rejects one of their writes. The reference chat backend groups message writes and command receipts in a transaction and tracks a history revision. The example uses a single conversation revision to study one failure boundary in isolation.

## Read, decide, write, then commit

Suppose a transaction reads revision 0. Another transaction commits revision 10 before the first transaction writes. At SERIALIZABLE isolation, PostgreSQL can reject the write with SQLSTATE 40001. A fresh transaction reads 10 and can compute 11. Repeating only the UPDATE would keep the earlier decision and the failed transaction. PostgreSQL documents why the whole operation must be repeated, including the logic that chooses what to write. [Serialization failure handling](https://www.postgresql.org/docs/17/mvcc-serialization-failure-handling.html)

The fragment below is the transaction body. The linked example opens a fresh transaction per attempt and returns its result only after commit.

```go
current, err := readRevision(ctx, tx, 1)
if err != nil {
    return 0, err
}
return writeRevision(ctx, tx, 1, current+1)
```

- The limit is 1–5 total attempts, including the first one. Each attempt uses the same caller context. A canceled context stops the loop before another transaction begins.
- The retry decision uses errors.As on a wrapped pgconn.PgError and its SQLSTATE. This lesson retries only 40001. It returns other errors and the last failure on exhaustion.
- Rollback is scoped to one attempt. A failed callback or commit returns no value. A successful commit returns its value even if cancellation arrives after commit.
- An interrupted commit acknowledgement can leave its result unknown. Blindly retrying a connection error can duplicate a committed write. Lesson 52's command receipt addresses a different boundary. Avoid external effects such as sending a notification inside a callback that can run again.

Production code should keep the transaction short. If an atomic SQL increment can express the operation, use it. The read and calculation here make the decision that must be repeated easy to see.

## Check from the repository root

Use disposable PostgreSQL 17. Start the server and set DATABASE_URL and POSTGRES_TEST_URL using the [setup from lesson 54](54-pool-wait.md). The demo creates and increments its own revision row. Every invocation commits a new increment.

```sh
go run ./lessons/56-serializable-retry
gofmt -l lessons/56-serializable-retry/*.go
go test -count=1 -v ./lessons/56-serializable-retry
go test ./...
go test -race ./...
go vet ./...
```

On a fresh demo database:

```text
committed revision: 1
```

The integration test controls the interleaving with two connections. It commits revision 10 after the first read, observes 40001 on the first write, and checks that the next attempt reads 10 and commits 11. A separate row inserted by the failed attempt rolls back. The competing update inside the test callback is a test fixture. It deliberately runs outside the rejected transaction. Without POSTGRES_TEST_URL the integration test skips. Unit tests cover wrapped SQLSTATE, limits, cancellation, rejection of other errors, and classification of a synthetic wrapped commit error. The real conflict in the test occurs at UPDATE.

## Practice · Pause between retries

Add `retrySerializationWithPause(ctx context.Context, maxAttempts int, pause func(context.Context, time.Duration) error, attempt func() (int64, error)) (int64, error)`. Keep the original function and tests. The callback represents an entire attempt, including cleanup. Supply a separate `pauseContext(ctx context.Context, delay time.Duration) error` using a timer.

1. For a retryable failure with budget remaining and a live context, call pause with the original context and delays of 5, 10, 20, and 40 ms in order. Never pause before the first attempt or after success, a terminal error, or exhaustion. Reject a nil pause before invoking attempt.

2. A pause error returns zero and its error. If the context ends before or during a pause, return its error with no further attempt. A context that ends just after pause returns must also prevent the next attempt.

3. Use a recording pause in deterministic tests for exact delays, exhaustion, terminal errors, and cancellation before and during the pause. Test pauseContext with an already canceled context and a cancelable long delay. Avoid measuring a narrow wall-clock interval.

## Common mistakes and completion

Avoid reusing a failed transaction, carrying forward a decision based on an old read, matching error-message text, or sleeping while the transaction still owns a connection. PostgreSQL has other errors that may be retryable under a different policy. A small allowance and one deadline keep this example's behavior bounded.

Complete the practice when tests prove where the pause runs, which calls it skips, and that canceling it prevents a fresh transaction. Explain why 40001 and a lost commit response call for different handling.
