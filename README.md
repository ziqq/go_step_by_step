# go_step_by_step

A minimal Go starter template for learning Go step by step.

## Start

```bash
go test ./...
go run .
```

Expected output:

```text
Go step by step: start here
```

## Lessons

1. [Data types](lessons/01-data-types)
2. [Control flow](lessons/02-control-flow)
3. [Collections](lessons/03-collections)
4. [Functions and errors](lessons/04-functions-errors)
5. [Structs and methods](lessons/05-structs-methods)
6. [Interfaces and generics](lessons/06-interfaces-generics)
7. [Files, JSON, time, regexp, flags](lessons/07-files-json-time-regexp-flags)
8. [Testing](lessons/08-testing)
9. [Modules, docs, naming](lessons/09-modules-docs-naming)
10. [Concurrency and context](lessons/10-concurrency-context)
11. [HTTP and JSON](lessons/11-http-json)
12. [Server lifecycle](lessons/12-server-lifecycle)
13. [PostgreSQL](lessons/13-postgres)
14. [Authentication and security](lessons/14-auth-security)
15. [Deployable service](lessons/15-deployable-service)
16. [Observability](lessons/16-observability)
17. [Performance](lessons/17-performance)
18. [Reliability](lessons/18-reliability)
19. [System design](lessons/19-system-design)
20. [Capstone: service composition](lessons/20-capstone)
21. [Capstone: conversation authorization](lessons/21-capstone-authz)
22. [Capstone: paginated message history](lessons/22-capstone-history)
23. [Capstone: PostgreSQL history store](lessons/23-postgres-history)
24. [Capstone: history HTTP contract tests](lessons/24-history-api-tests)
25. [Capstone: private history access logs](lessons/25-history-access-logs)
26. [Capstone: build metadata and packaging](lessons/26-build-provenance)
27. [Capstone: transactional message outbox](lessons/27-transactional-outbox)
28. [Capstone: optimistic message edits](lessons/28-optimistic-edits)
29. [Capstone: migration integrity](lessons/29-migration-integrity)
30. [Capstone: HTTP concurrency admission](lessons/30-http-admission)
31. [Capstone: outbound HTTP budgets](lessons/31-outbound-http)
32. [Capstone: bounded retry budgets](lessons/32-retry-budgets)
33. [Capstone: worker lifecycle ownership](lessons/33-worker-lifecycle)
34. [Capstone: bounded worker queue](lessons/34-bounded-queue)
35. [Capstone: bounded TTL cache](lessons/35-ttl-cache)
36. [Capstone: scoped load coalescing](lessons/36-load-coalescing)
37. [Capstone: bounded rate windows](lessons/37-rate-windows)
38. [Capstone: bounded operation metrics](lessons/38-bounded-metrics)
39. [Capstone: bounded readiness probes](lessons/39-readiness)
40. [Capstone: shutdown order and shared resources](lessons/40-shutdown-order)
41. [Capstone: long-lived session admission and drain](lessons/41-session-drain)
42. [Capstone: bounded fan-out for ephemeral chat events](lessons/42-ephemeral-fanout)
43. [Capstone: replay durable chat events](lessons/43-event-replay)
44. [Capstone: wake signals for durable events](lessons/44-event-wake)
45. [Capstone: one session writer with write deadlines](lessons/45-session-writer)
46. [Capstone: renew a session read deadline on pong](lessons/46-session-read-deadline)
47. [Capstone: bound frame bytes before allocation](lessons/47-bounded-frames)
48. [Capstone: decode one session command before dispatch](lessons/48-session-command)
49. [Capstone: check browser Origin before upgrade](lessons/49-browser-origin)
50. [Capstone: negotiate a session subprotocol](lessons/50-session-subprotocol)
51. [Capstone: safe replies to session commands](lessons/51-session-replies)
52. [Capstone: durable command idempotency](lessons/52-command-idempotency)
53. [Capstone: keep membership valid through commit](lessons/53-membership-lock)
54. [Capstone: cancel a read waiting for a database connection](lessons/54-pool-wait)
55. [Capstone: measure database pool waiting between snapshots](lessons/55-pool-stats)
56. [Capstone: retry the whole transaction after a serialization failure](lessons/56-serializable-retry)
57. [Capstone: claim PostgreSQL jobs without waiting on locked rows](lessons/57-job-claims)
58. [Capstone: stage and validate a PostgreSQL CHECK constraint](lessons/58-check-validation)
59. [Capstone: verify a PostgreSQL index after a concurrent build](lessons/59-concurrent-index)
60. [Capstone: read PostgreSQL query plans before and after an index](lessons/60-explain-plans)
61. [Capstone: compare generic and custom plans for a partial index](lessons/61-partial-index-plans)
62. [Capstone: find the session blocking a PostgreSQL lock](lessons/62-lock-blockers)
63. [Capstone: roll back part of a PostgreSQL transaction](lessons/63-savepoints)
64. [Capstone: acquire PostgreSQL locks in a consistent order](lessons/64-lock-order)
65. [Capstone: choose a PostgreSQL row lock for a non-key update](lessons/65-row-lock-modes)
66. [Capstone: wake readers with PostgreSQL notifications](lessons/66-postgres-notify)
67. [Capstone: set a PostgreSQL time budget for each statement](lessons/67-statement-budget)
68. [Capstone: find idle transactions in PostgreSQL](lessons/68-idle-transactions)
69. [Capstone: limit idle time in a PostgreSQL transaction](lessons/69-idle-transaction-timeout)
70. [Capstone: limit the whole PostgreSQL transaction](lessons/70-transaction-budget)
