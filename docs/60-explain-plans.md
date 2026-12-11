# 60. Read PostgreSQL query plans before and after an index

[Русская версия](ru/60-explain-plans.md) · [Runnable example](../lessons/60-explain-plans/main.go) · [Tests](../lessons/60-explain-plans/main_test.go)

Lesson 59 verified that a concurrent index build left a valid index. This lesson checks whether the planner chooses an index for a particular read. The reference chat backend has ordered indexes for message history and uses `EXPLAIN (ANALYZE, BUFFERS)` in profiling tests. Our fixture keeps only a conversation ID and an event ID to make the plan easier to read.

## Run the same query twice

The [Go example](../lessons/60-explain-plans/main.go) creates a temporary table with 30,000 events spread evenly across 1,000 conversations, runs `ANALYZE` to collect statistics, and explains the same query with the same conversation ID before and after adding the index below. One connection owns the temporary table.

This SQL fragment applies after the example has created and populated the table. The Go program installs the index between the two runs.

```sql
CREATE INDEX lesson60_history_conversation_event_idx
ON pg_temp.lesson60_history (conversation_id, event_id DESC)
```

The query filters by conversation, orders by event ID descending, and takes ten rows. In the fixture, the initial plan sorts matching IDs. With the composite index, the planner can find the conversation's range and read it in the requested order. The `Limit` node still returns ten rows. The integration test checks both shapes for this fixture and also asks for a conversation outside the generated range.

- `ANALYZE` inside `EXPLAIN` executes the statement and reports actual rows. The separate `ANALYZE` command collects table statistics. Use a read query for this exercise.
- `BUFFERS` reports block accesses. A hit found a block in the buffer cache. A read brought a block into the buffer cache and might have been served by the OS cache. The fixture uses local buffers because the table is temporary. A parent's buffer counters already include its descendants.
- `TIMING OFF` turns off per-node timing. `FORMAT JSON` returns a structured plan. The Go example decodes `Plan` and `Plans` and prints the root and immediate children. [PostgreSQL 17 EXPLAIN](https://www.postgresql.org/docs/17/sql-explain.html) · [Using EXPLAIN](https://www.postgresql.org/docs/17/using-explain.html)

## Check from the repository root

Use disposable PostgreSQL 17 and set `DATABASE_URL` and `POSTGRES_TEST_URL` using [the setup in lesson 54](54-pool-wait.md).

```sh
go run ./lessons/60-explain-plans
gofmt -l lessons/60-explain-plans/*.go
go test -count=1 -v ./lessons/60-explain-plans
go test ./...
go test -race ./...
go vet ./...
```

One example run. Buffer counts can vary with cache state.

```text
before: Limit; rows=10; local buffers hit=163 read=0
  Sort
after: Limit; rows=10; local buffers hit=10 read=2
  Index Only Scan using lesson60_history_conversation_event_idx
```

The PostgreSQL test skips without `POSTGRES_TEST_URL`. The parser tests also run without a database.

## Practice · Count scans of one index

Complete `countIndexScans(root planNode, name string) (int, error)` in [practice.go](../lessons/60-explain-plans/practice.go).

1. Return zero and `errIndexName` for an empty or whitespace-only name.

2. Count the root and all descendants whose `NodeType` is `Index Scan`, `Index Only Scan`, or `Bitmap Index Scan` and whose `IndexName` exactly matches `name`. Match case and spelling. Count each matching node once, regardless of how many loops it ran.

3. Return zero without error when no node matches. Use the provided [tests](../lessons/60-explain-plans/practice_test.go), including the nested bitmap and sibling branches.

```sh
go test -tags practice -count=1 -v ./lessons/60-explain-plans -run '^TestPractice'
```

## Common mistakes and completion

Inspect every child. A sort or join can sit above a scan, and a bitmap heap scan can have a bitmap index scan below it. A text search for the index name can match a different index or an unrelated field. Compare plans with the same arguments and data. Fixture plans can change with statistics or planner settings, and a single warm run gives no end-to-end latency estimate.

The practice is complete when the tagged tests pass. Run the demo and explain which node changed, why the result still has ten rows, and why you should avoid summing buffer counts across the tree.
