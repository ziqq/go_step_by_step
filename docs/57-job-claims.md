# 57. Claim PostgreSQL jobs without waiting on locked rows

[Русская версия](ru/57-job-claims.md) · [Runnable example](../lessons/57-job-claims/main.go) · [Tests](../lessons/57-job-claims/main_test.go)

Lesson 27 stored an outbox event with a message. The reference chat backend uses a similar queue when several workers deliver push notifications. This lesson focuses on how each worker gets its own batch and releases the database locks before it contacts a delivery provider.

## Lock, lease, commit

Say worker A locks job 1 and starts assigning a lease. While that transaction is open, worker B can take jobs 2 and 3. If A rolls back, job 1 is eligible again. If A commits, the row lock ends and the saved lease keeps job 1 out of other batches until its expiry.

This SQL fragment is the selection inside the [runnable claim query](../lessons/57-job-claims/main.go). The rest of the statement updates the selected rows, returns their new attempt and lease, and sorts the returned batch.

```sql
SELECT id FROM lesson57_jobs
WHERE delivered = false AND (lease_until IS NULL OR lease_until <= $1)
ORDER BY id LIMIT $2 FOR UPDATE SKIP LOCKED
```

- The limit is 1–10. PostgreSQL skips rows held by another transaction and can still wait for a table lock. An empty batch means the query found no claimable rows at that moment. A higher ID can be claimed before a locked lower ID. [PostgreSQL locking clauses](https://www.postgresql.org/docs/17/sql-select.html#SQL-FOR-UPDATE-SHARE)
- The update and selection share one transaction. Each claim increments `attempt` and sets a one-minute lease. `UPDATE ... RETURNING` provides the values after the update. Go reads the complete result and returns it only after commit. [PostgreSQL UPDATE](https://www.postgresql.org/docs/17/sql-update.html)
- A claim includes a job ID and an attempt number. When a crashed worker's lease expires, a new attempt can take over. Delivery can happen twice if the provider accepts the notification before the worker records success. A stable delivery key can help the provider deduplicate retries.

## Check from the repository root

Use disposable PostgreSQL 17 and set `DATABASE_URL` and `POSTGRES_TEST_URL` using [the setup in lesson 54](54-pool-wait.md).

```sh
go run ./lessons/57-job-claims
gofmt -l lessons/57-job-claims/*.go
go test -count=1 -v ./lessons/57-job-claims
go test ./...
go test -race ./...
go vet ./...
```

On a fresh demo database:

```text
claimed jobs: 2
job 1, attempt 1
job 2, attempt 1
```

The integration test keeps the first claim open while the second commits, then rolls back the first claim. It checks which job IDs each connection gets, the batch limit, rollback, and re-claim at the exact expiry boundary. It uses fixed times and needs no sleep. The integration tests skip if `POSTGRES_TEST_URL` is missing.

## Practice · Acknowledge the current claim

Complete `acknowledgeJob(ctx context.Context, db *sql.DB, now time.Time, id, attempt int64) error` in [practice.go](../lessons/57-job-claims/practice.go). Assume the delivery provider has already confirmed the send. Use the supplied time so the expiry boundary can be tested.

1. Mark the matching job delivered and clear its lease in one conditional write. Require the supplied attempt to match, the job to be undelivered, and the lease to end strictly after `now`. Keep the attempt number.

2. Return `errClaimLost` when no row matches. This includes missing jobs, absent or expired leases, stale attempts, and already delivered jobs. Preserve database and context errors.

3. Run the provided [practice tests](../lessons/57-job-claims/practice_test.go) with the disposable database. They start failing at the placeholder and stay out of the default suite.

```sh
go test -tags practice -count=1 -v ./lessons/57-job-claims -run '^TestPractice'
```

## Common mistakes and completion

Keep delivery outside the database transaction so network latency does not hold a row lock. Checking ownership in a separate read leaves a gap for another worker to take over. An expiry comparison that includes equality accepts an acknowledgement at the same instant a new claim is allowed.

Complete the practice when the tagged tests pass with PostgreSQL and you can explain why a delayed acknowledgement of attempt 1 leaves attempt 2 intact.
