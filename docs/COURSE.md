# Go: from first program to production

[Russian version](ru/COURSE.md)

## How this course works

Each lesson has one small, runnable example, focused tests, and exercises.
Read the lesson, run its code, change it, then complete the exercises before moving on.

Core commands:

```sh
go fmt ./...
go test ./...
go test -race ./...
go vet ./...
```

The course favors the standard library, simple packages, useful zero values, clear errors, and tests. We introduce interfaces only at the consumer boundary when more than one implementation is actually useful. There are no mandatory "layers", repositories, factories, or Clean Architecture diagrams.

## Course map

### 1. Language foundation

1. Data types, variables, constants, zero values, conversions, strings, bytes, and runes.
2. Operators, conditions, loops, and scope.
3. Arrays, slices, maps, and `range`.
4. Functions, multiple return values, `defer`, and errors.
5. Structs, methods, pointers, and composition.
6. Interfaces, type assertions, generics, and package design.

**Project:** a tested command-line expense tracker that stores data in JSON.

### 2. Everyday Go

7. Files, JSON, time, regular expressions, and command-line flags.
8. Table-driven tests, subtests, test helpers, benchmarks, fuzzing, and coverage.
9. Modules, dependencies, documentation, and idiomatic naming.
10. Context, goroutines, channels, `sync`, cancellation, and the race detector.

**Project:** a concurrent command-line log analyzer.

### 3. Backend development

11. HTTP servers with `net/http`, routing, JSON, validation, and `httptest`.
12. Configuration, structured logging, graceful shutdown, and error handling at API boundaries.
13. SQL, PostgreSQL, migrations, transactions, indexes, and query tests.
14. Authentication, authorization, rate limits, and common web-security failures.

**Project:** an HTTP API for the expense tracker.

### 4. Production skills

15. Docker, environment-specific configuration, health checks, and CI.
16. Observability: logs, metrics, tracing, and `pprof`.
17. Performance: benchmarks, allocations, profiles, and load testing.
18. Reliability: timeouts, retries, idempotency, queues, and backpressure.
19. System design: API contracts, caching, background workers, and evolution of a service.
20. Capstone I: compose an HTTP message-writing slice from a handler, application service, and store boundary.
21. Capstone II: authorize a message write using a verified principal and conversation membership.
22. Capstone III: return conversation history with bounded keyset pagination and per-request authorization.
23. Capstone IV: persist scoped history pages in PostgreSQL using a read-only snapshot transaction.
24. Capstone V: test the history HTTP-to-storage boundary, trusted identity, public errors, and context propagation.
25. Capstone VI: instrument buffered history HTTP requests with allowlisted structured access logs and privacy tests.
26. Capstone VII: identify packaged binaries with explicit build metadata, a pinned non-root container, and a verified CI artifact assignment.
27. Capstone VIII: atomically persist a message and outbox event, test rollback and commit failures in PostgreSQL, and design an idempotent local consumer.
28. Capstone IX: prevent lost message edits with a scoped version-checked UPDATE and test concurrent writers before adding an HTTP adapter.
29. Capstone X: validate immutable migration checksums and ordered history, serialize cooperating runners, and test atomic schema upgrades before adding soft delete.
30. Capstone XI: bound simultaneous HTTP work with fail-fast admission, preserve cancellation and handler lifetime, and design a shared route budget with a health-check bypass.
31. Capstone XII: bound outbound HTTP duration and response bytes, reject redirects, close bodies on every response path, and validate a dependency JSON contract as an exercise.
32. Capstone XIII: cap retry attempts and backoff under one cancelable deadline, preserve terminal errors, and add a controllable full-jitter source as an exercise.
33. Capstone XIV: close background-task admission before cancellation and joining, account for every accepted callback, and add bounded shutdown waiting as an exercise.
34. Capstone XV: bound waiting jobs behind one worker, reject overload without waiting for space, drain accepted jobs on close, and add all-or-nothing batch admission as an exercise.
35. Capstone XVI: bound scoped TTL snapshots, own input/output bytes, test exact expiry and capacity, then invalidate one conversation across viewers as an exercise.
36. Capstone XVII: coalesce active reads by scope, bound distinct loaders, preserve leader ownership and follower cancellation, then close admission and join loaders as an exercise.
37. Capstone XVIII: bound per-principal fixed rate windows and retained keys, distinguish quota from state capacity, then add a trusted-identity HTTP adapter with safe Retry-After as an exercise.
38. Capstone XIX: bound metric labels, export coherent cumulative duration histograms outside the observation lock, then add a diagnostics-only HTTP adapter as an exercise.
39. Capstone XX: separate liveness from readiness, bound dependency probes during load and drain, then add a shared budget for several checks.
40. Capstone XXI: drain HTTP and join workers under one deadline before closing a shared resource, then add reverse-order cleanup as an exercise.
41. Capstone XXII: bound long-lived sessions, close admission, and wait for session owners to finish, then add context-bounded waiting as an exercise.
42. Capstone XXIII: fan out ephemeral events through bounded per-session queues, coordinate unsubscribe with publish, and report delivery attempts as an exercise.
43. Capstone XXIV: replay scoped durable events after a cursor, preserve accepted progress on failure, and bound the page count as an exercise.
44. Capstone XXV: refresh durable events on wake signals and periodic ticks, then coalesce pending signals as an exercise.
45. Capstone XXVI: serialize outbound session frames, bound each write, and give a pending ping priority as an exercise.
46. Capstone XXVII: renew the reader deadline on pong, then cap the session lifetime as an exercise.
47. Capstone XXVIII: reject oversized frames before allocation, distinguish truncated input, then bound total session payload bytes as an exercise.
48. Capstone XXIX: decode and validate one JSON session command, reject trailing values, then require unique canonical keys as an exercise.
49. Capstone XXX: reject untrusted browser origins before upgrade, then compile and own a validated configured allowlist as an exercise.
50. Capstone XXXI: validate complete subprotocol offers and select a supported token, then validate the server selection on the client as an exercise.
51. Capstone XXXII: map command outcomes to safe public reply codes, then validate correlation and context before execution as an exercise.
52. Capstone XXXIII: reconcile repeated sends with an immutable scoped PostgreSQL receipt, reject changed input, then commit one outbox event atomically as an exercise.
53. Capstone XXXIV: hold scoped active membership through message commit, test concurrent revocation, then bound transaction-local lock waiting as an exercise.
54. Capstone XXXV: distinguish pool waiting from SQL waiting and give connection acquisition its own deadline as an exercise.
55. Capstone XXXVI: compare database pool wait counters between snapshots and track the baseline across pool replacement as an exercise.
56. Capstone XXXVII: retry the full PostgreSQL transaction after SQLSTATE 40001, then add a cancelable delay between attempts as an exercise.
57. Capstone XXXVIII: lease a bounded batch of PostgreSQL jobs with SKIP LOCKED, then acknowledge delivery only for the current unexpired attempt as an exercise.
58. Capstone XXXIX: install and validate a PostgreSQL CHECK in separate steps, then repair legacy values in bounded batches as an exercise.
59. Capstone XL: recover an invalid PostgreSQL index after a failed concurrent build, then report duplicate keys as an exercise.
60. Capstone XLI: compare PostgreSQL plans before and after a composite index, then count named index scans in the JSON tree as an exercise.
61. Capstone XLII: compare partial-index eligibility in generic and custom plans, then read prepared-plan counters in one session as an exercise.
62. Capstone XLIII: observe a PostgreSQL lock blocker and its release, then resolve terminal blockers in a recorded graph as an exercise.
63. Capstone XLIV: roll back part of a PostgreSQL transaction with a savepoint, then recover from one expected label conflict as an exercise.
64. Capstone XLV: compare opposite and shared PostgreSQL lock orders, then plan a batch of lock IDs as an exercise.
65. Capstone XLVI: compare row locks during a foreign-key check, then lock and read a scoped chat revision as an exercise.
66. Capstone XLVII: observe PostgreSQL notifications across transaction boundaries, then publish a scoped chat wake-up as an exercise.
67. Capstone XLVIII: bound a PostgreSQL statement on the server, then apply a transaction-local budget to a callback as an exercise.
68. Capstone XLIX: observe idle and aborted PostgreSQL transactions, then report long-idle backends from activity samples as an exercise.
69. Capstone L: limit PostgreSQL idle time in a transaction, verify session loss and pool recovery, then classify transaction errors as an exercise.
70. Capstone LI: compare whole-transaction and per-statement PostgreSQL limits, then validate and normalize a timeout plan as an exercise.

**Capstone:** complete the vertical slice with PostgreSQL, migrations, API tests, observability, Docker, and CI.

## Project layout as complexity grows

Start with one package. Add a directory only when it owns a coherent responsibility. Commands live in `cmd/<name>`, while code private to the repository can live in `internal/<name>`. Do not create `pkg` by default: move code there only when an external project genuinely needs a stable, reusable API.

The source material follows the official Go documentation, A Tour of Go, Go by Example, and the test-first practice from Learn Go with Tests. Use current Go documentation for language changes; Effective Go remains useful for idioms but predates modules and generics.
