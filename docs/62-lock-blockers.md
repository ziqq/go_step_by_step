# 62. Find the session blocking a PostgreSQL lock

[Русская версия](ru/62-lock-blockers.md) · [Runnable example](../lessons/62-lock-blockers/main.go) · [Tests](../lessons/62-lock-blockers/main_test.go)

After checking query plans in lessons 60 and 61, investigate a delay caused by another transaction. The reference chat backend uses `pg_blocking_pids` in concurrency tests for event ordering and history revisions. This lesson makes the same server-side signal visible from Go.

## Observe before and after releasing the lock

The demo reserves two connections. The first holds a transaction-level advisory lock. The second asks for the same lock. A third connection reads the waiting session by its PostgreSQL backend PID. Using an advisory lock keeps the fixture small and avoids writing to any user table.

This SQL fragment reads one sample. The [Go example](../lessons/62-lock-blockers/main.go) coordinates the two sessions and passes the waiting PID as the parameter.

```sql
SELECT wait_event_type, array_to_json(pg_blocking_pids(pid))
FROM pg_stat_activity
WHERE pid = $1 AND datname = current_database()
```

The demo waits until PostgreSQL reports a `Lock` wait and names the first session as a blocker. After the first transaction commits, the second finishes and the blocker list is empty. The code checks the server event rather than relying on a fixed sleep. Three sessions are needed even when one of them spends the whole example waiting.

- `pg_blocking_pids` reports direct blockers, including lock holders and conflicting requests ahead in the wait queue. It can return repeated PIDs. PID zero represents a prepared transaction holding a conflicting lock. The observation can change as transactions finish. Sample sparingly outside this short fixture. [PostgreSQL system information functions](https://www.postgresql.org/docs/17/functions-info.html)
- An empty list on a visible session and a missing session are different outcomes. The latter gives `sql.ErrNoRows` in the demo query. Use observation permissions appropriate to the database. The demo reads wait metadata and PIDs without reading SQL text. [PostgreSQL activity view](https://www.postgresql.org/docs/17/monitoring-stats.html#MONITORING-PG-STAT-ACTIVITY-VIEW)

## Check from the repository root

Use disposable PostgreSQL 17 and set `DATABASE_URL` and `POSTGRES_TEST_URL` using [the setup in lesson 54](54-pool-wait.md).

```sh
go run ./lessons/62-lock-blockers
gofmt -l lessons/62-lock-blockers/*.go
go test -count=1 -v ./lessons/62-lock-blockers
go test ./...
go test -race ./...
go vet ./...
```

```text
during: wait=Lock, blockers=1
after commit: blockers=0
```

The integration test observes a real wait and release, then checks canceled context and an absent PID. It skips without `POSTGRES_TEST_URL`.

## Practice · Find terminal blockers in a recorded graph

Complete `rootBlockers(start int, edges map[int][]int) ([]int, error)` in [practice.go](../lessons/62-lock-blockers/practice.go). Each map entry lists the direct blockers of one PID. Treat the supplied graph as fixed input. Its blocker IDs are positive or zero.

1. For a nonpositive starting PID, return `errPID` and no results. If the starting PID has no outgoing edges, return an empty result without error.

2. Follow every branch. A positive blocker with no outgoing edges in the input is terminal, including a PID missing from the map. Treat zero as a terminal prepared-transaction marker. Return each terminal ID once in ascending order.

3. Return `errCycle` and no partial result for a reachable cycle, including a self-loop. Cycles outside the reachable graph do not affect the result. Run the provided [tests](../lessons/62-lock-blockers/practice_test.go).

```sh
go test -tags practice -count=1 -v ./lessons/62-lock-blockers -run '^TestPractice'
```

## Common mistakes and completion

A shared descendant in two branches is not a cycle. A terminal PID in the recorded graph means there was no outgoing edge in the input. It may still have a blocker that was missed or appeared after sampling. Diagnose with bounded observation and leave lock release to the transaction owner.

Complete the practice when the tagged tests pass and you can explain why a direct blocker can itself be waiting and what a terminal result means in a partial snapshot.
