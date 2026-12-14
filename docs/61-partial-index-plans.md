# 61. Compare generic and custom plans for a partial index

[Русская версия](ru/61-partial-index-plans.md) · [Runnable example](../lessons/61-partial-index-plans/main.go) · [Tests](../lessons/61-partial-index-plans/main_test.go)

Lesson 60 compared two plans for one query before and after adding an index. This time the index stays in place, and PostgreSQL changes how it plans a prepared query. The chat backend uses a partial index on scheduled messages with `status = 'pending'`. The fixture gives a queue the same predicate.

## A plan must prove the predicate

A partial index contains only rows satisfying its predicate. To use it, PostgreSQL must establish during planning that the query asks only for rows covered by that predicate. For `status = $1`, a custom plan can see the supplied `pending` value. A generic plan has to work for other statuses too, so it cannot use this index for the parameterized status query. A queue operation dedicated to pending jobs can keep the status literal and still bind the cursor.

The fragment below is the fixed-status variant. The [Go program](../lessons/61-partial-index-plans/main.go) creates and populates the temporary table, defines an index on `id` with the pending predicate, and prepares both query variants on one connection.

```sql
PREPARE lesson61_pending (bigint) AS
SELECT id FROM pg_temp.lesson61_jobs
WHERE status = 'pending' AND id > $1
ORDER BY id LIMIT 5
```

The demo uses transaction-local `plan_cache_mode` to select a custom or generic plan on demand. It runs `EXPLAIN (ANALYZE, TIMING OFF, FORMAT JSON) EXECUTE` on the same session and compares the plan below `Limit`. With `auto`, PostgreSQL chooses between the two modes based on its estimates. The forced modes keep that choice out of the experiment. [Partial indexes](https://www.postgresql.org/docs/17/indexes-partial.html) · [PREPARE](https://www.postgresql.org/docs/17/sql-prepare.html)

## Check from the repository root

Use disposable PostgreSQL 17 and set `DATABASE_URL` and `POSTGRES_TEST_URL` using [the setup in lesson 54](54-pool-wait.md).

```sh
go run ./lessons/61-partial-index-plans
gofmt -l lessons/61-partial-index-plans/*.go
go test -count=1 -v ./lessons/61-partial-index-plans
go test ./...
go test -race ./...
go vet ./...
```

One result on the supplied fixture:

```text
custom, status parameter: Index Only Scan, rows=5, index=lesson61_jobs_pending_idx
generic, status parameter: Sort, rows=5
generic, fixed status: Index Only Scan, rows=5, index=lesson61_jobs_pending_idx
```

The integration tests check the index choice and five actual rows in all three cases. A second test confirms the forced mode does not leak beyond the transaction. Both database tests skip without `POSTGRES_TEST_URL`.

## Practice · Read prepared plan counts

Complete `preparedPlanCounts(ctx context.Context, conn *sql.Conn, name string) (planCounts, error)` in [practice.go](../lessons/61-partial-index-plans/practice.go). Use the `pg_prepared_statements` view, which describes the supplied session. [Catalog reference](https://www.postgresql.org/docs/17/view-pg-prepared-statements.html)

1. For an empty or whitespace-only name, return zero counts and `errStatementName` before using the connection.

2. Return `generic_plans` and `custom_plans` for the exact name on the supplied connection. Bind the name as a value. An existing statement that has never chosen a plan returns two zeros and no error.

3. Return zero counts and preserve the error when the name is missing (`sql.ErrNoRows`) or the query fails. The exercise [tests](../lessons/61-partial-index-plans/practice_test.go) include a different session, cancellation, and a closed connection.

```sh
go test -tags practice -count=1 -v ./lessons/61-partial-index-plans -run '^TestPractice'
```

## Common mistakes and completion

A query through the pool may reach a different session that cannot see the prepared statement. Keep the same connection. Do not force a mode globally to speed up one query. Compare on representative data and arguments because eligibility to use an index does not guarantee the planner chooses it.

Complete the practice when the tagged tests pass and you can explain why the generic plan with a fixed status can use the index while keeping the cursor parameter.
