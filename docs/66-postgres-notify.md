# 66. Wake readers with PostgreSQL notifications

[Русская версия](ru/66-postgres-notify.md) · [Runnable example](../lessons/66-postgres-notify/main.go) · [Tests](../lessons/66-postgres-notify/main_test.go)

In [lesson 44](44-event-wake.md), a wake signal told a reader to check its durable event log. PostgreSQL can carry that signal between processes. The reference chat backend keeps a dedicated `pgx.Conn` for `LISTEN`, reconnects on failure, and wakes readers that catch up from the outbox by cursor. A periodic refresh catches up even if a signal is missed.

## Observe the transaction boundary

The [Go example](../lessons/66-postgres-notify/main.go) opens two connections. One sends notifications and the other listens. It sends `before-listen` before subscribing, rolls back a transaction containing `rolled-back`, then commits a transaction containing `committed`. The listener's first result must be `committed`. The order of committed notifications provides a positive check without sleeping to see whether an earlier signal arrives. [PostgreSQL NOTIFY](https://www.postgresql.org/docs/17/sql-notify.html)

This SQL fragment queues one notification on the writer's transaction. The Go code binds the channel and payload as text parameters.

```sql
SELECT pg_notify($1, $2);
```

`LISTEN` takes effect at commit and belongs to one database session. Keep the listener on a dedicated connection and outside long transactions. On startup or reconnect, commit `LISTEN`, catch up from the durable cursor, then wait for new hints. Some hints can refer to changes already read. Identical notifications within one transaction can also be folded into one. Keep data in the durable log and omit private data from notification channel names and payloads. [PostgreSQL LISTEN](https://www.postgresql.org/docs/17/sql-listen.html) · [PostgreSQL NOTIFY](https://www.postgresql.org/docs/17/sql-notify.html)

## Check from the repository root

Use disposable PostgreSQL 17 and set `DATABASE_URL` and `POSTGRES_TEST_URL` using [lesson 54](54-pool-wait.md). Run the practice tests in one process at a time against the same database because they share a fixed fixture channel.

```sh
go run ./lessons/66-postgres-notify
gofmt -l lessons/66-postgres-notify/*.go
go test -count=1 -v ./lessons/66-postgres-notify
go test ./...
go test -race ./...
go vet ./...
```

```text
first notification: committed
```

The integration test checks the first notification on a fresh listener. Without `POSTGRES_TEST_URL`, it skips.

## Practice · Enqueue a scoped wake-up

Implement `publishChatWake(ctx context.Context, tx pgx.Tx, tenantID, chatID int64) error` in [practice.go](../lessons/66-postgres-notify/practice.go). The caller has already opened a writer transaction.

1. If either ID is zero or negative, return `errInvalidWakeScope` before executing SQL.

2. Queue a notification on `lesson66_chat_wake` using the supplied transaction and bound parameters. The payload is the two decimal IDs separated by a colon, such as `7:9`. The caller owns commit and rollback.

3. Preserve execution errors, so a closed transaction is distinguishable with `errors.Is(err, pgx.ErrTxClosed)`.

```sh
go test -tags practice -count=1 -v ./lessons/66-postgres-notify -run '^TestPractice'
```

## Common mistakes and completion

Sending on a different connection can deliver a hint even if the main transaction rolls back. Listening through a rotating pool connection can leave the subscription on a different session. Keep the listener context bounded in the example to surface a missing committed notification.

The practice is complete when the tagged tests pass and you can explain why a reader that reconnects after a missed notification must resume from its durable cursor.
