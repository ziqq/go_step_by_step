# 55. Measure database pool waiting between snapshots

[Русская версия](ru/55-pool-stats.md) · [Runnable example](../lessons/55-pool-stats/main.go) · [Tests](../lessons/55-pool-stats/main_test.go)

Lesson 54 showed a read waiting for a connection before PostgreSQL sees its query. Now observe that wait without adding a timer to every query. The reference chat backend exports `DB.Stats()` counters for connection waits and blocked time, with separate gauges for open, in-use, idle, and maximum connections. Here we compare two snapshots from one pool to see what changed.

## Read the two kinds of values

- `InUse` and `MaxOpenConnections` describe the pool at the time of a snapshot. A zero maximum means unlimited. Occupancy can change many times between samples.

- `WaitCount` and `WaitDuration` accumulate over the pool's lifetime. Subtract the previous snapshot to see the increase between observations. Both inputs must come from the same pool lifetime, in order.

- A decrease invalidates the interval. Discard its result and establish a fresh baseline. A replacement pool can already have larger counters than the previous one, so you need an explicit way to identify replacement when you own the lifecycle.

The following fragment runs after validating nonnegative and nondecreasing counters. The linked example includes the validation and prints the newer occupancy.

```go
return waitDelta{
    Starts:  after.WaitCount - before.WaitCount,
    Blocked: after.WaitDuration - before.WaitDuration,
}, nil
```

A wait increments the count when it starts. Its duration is recorded when it ends, including cancellation. A wait can straddle two observations, giving a count increase in one interval and a duration increase in another. The reported duration increment includes the full duration of waits that finished in the interval, even if part of the wait happened earlier. Concurrent waits add their durations, so the total can exceed the time between observations. Keep both deltas separate. Dividing them does not reliably give the mean duration of a matched group of waits.

Use these counters to identify contention for connections. Correlate with query and transaction latency to investigate why connections stay busy. The counters have no per-query attribution, and a canceled acquisition can contribute without executing SQL. See [DBStats](https://pkg.go.dev/database/sql#DBStats) and [Managing connections](https://go.dev/doc/database/manage-connections).

## Check from the repository root

```sh
go run ./lessons/55-pool-stats
gofmt -l lessons/55-pool-stats/*.go
go test -count=1 -v ./lessons/55-pool-stats
go test ./...
go test -race ./...
go vet ./...
```

```text
new waits: 3
blocked time added: 120ms
connections in use now: 4/4
```

The example uses fixed snapshots and runs without a database. Set `POSTGRES_TEST_URL` to a disposable PostgreSQL instance to run the integration test. The [setup in lesson 54](54-pool-wait.md) works here as well. The test holds the only connection, observes the wait counter increase, cancels the waiter, and checks the new duration and recovery. It uses no lesson tables and makes no assertion about exact elapsed milliseconds. Without the variable, PostgreSQL tests skip.

## Practice · Track the baseline across pool replacement

Add a single-owner `poolSampler` with `Observe(generation uint64, at time.Time, stats sql.DBStats) (waitDelta, bool, error)`. The caller supplies a positive pool generation, increasing it whenever the pool is replaced. Keep `compareWaits` and its tests.

1. For the first valid sample, save a baseline and return zero, false, nil. For a newer timestamp in the same generation, return the delta, true, nil and advance the baseline. Unchanged counters still produce a valid zero interval.

2. A higher generation starts a new baseline even if its counters are higher. Within one generation, if a counter decreases, replace the baseline with the newer sample and return zero, false, and an error matching `errDiscontinuity`.

3. Reject zero generations, zero timestamps, negative counters, non-increasing timestamps, and lower generations. Return zero, false, and an error. Preserve the last accepted baseline on all these invalid inputs. Use deterministic tests for both reset paths, legitimate zero intervals, and recovery after each rejection. Keep the sampler local to one owner without a ticker or background goroutine.

## Common mistakes and completion

Avoid charting the raw lifetime count as if it were the current queue size, subtracting different pool lifetimes, or treating the latest occupancy as an interval average. A wait increase alone gives no basis for choosing a larger pool.

Complete the exercise when tests prove that a new generation and a counter decrease establish distinct boundaries, invalid samples leave the baseline intact, and a valid zero interval is distinguishable from no interval. Run the root checks with PostgreSQL and explain why count and duration can increase in different intervals.
