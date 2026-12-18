# 65. Choose a PostgreSQL row lock for a non-key update

[Русская версия](ru/65-row-lock-modes.md) · [Runnable example](../lessons/65-row-lock-modes/main.go) · [Tests](../lessons/65-row-lock-modes/main_test.go)

Lesson 64 used a shared acquisition order to avoid a deadlock. Here the order stays fixed while the row lock mode changes. In the reference backend, `lockChatHistory` locks the chat with `FOR NO KEY UPDATE` before advancing its history revision. Another revision writer must wait, while a receipt that references the chat can still check its foreign key. [PostgreSQL row-lock modes](https://www.postgresql.org/docs/17/explicit-locking.html#LOCKING-ROWS)

## Compare two locks on the same parent row

The example creates an isolated schema with `chats` and `receipts`. One transaction locks a chat, then another tries to insert a receipt referencing that chat. The receipt's immediate foreign-key check takes a key-share lock on the parent row. The parent lock remains held until the receipt attempt finishes. [PostgreSQL foreign-key check](https://github.com/postgres/postgres/blob/REL_17_STABLE/src/backend/utils/adt/ri_triggers.c#L355-L386)

- With `FOR UPDATE`, the key-share request conflicts. The writer's transaction-local `lock_timeout` makes the insert fail with SQLSTATE `55P03`. The writer rolls back.
- With `FOR NO KEY UPDATE`, the key-share request is compatible. The writer inserts and commits while the parent lock is still held. A competing request for `FOR NO KEY UPDATE` would still conflict. [PostgreSQL lock timeout](https://www.postgresql.org/docs/17/runtime-config-client.html#GUC-LOCK-TIMEOUT)

This SQL fragment is the second parent lock. The [Go example](../lessons/65-row-lock-modes/main.go) runs it on the holder's `*sql.Tx` and uses a separate transaction for the insert.

```sql
SELECT id FROM chats WHERE id = 1 FOR NO KEY UPDATE;
```

## Check from the repository root

Use disposable PostgreSQL 17 and set `DATABASE_URL` and `POSTGRES_TEST_URL` using [lesson 54](54-pool-wait.md). The example creates and drops its own schema.

```sh
go run ./lessons/65-row-lock-modes
gofmt -l lessons/65-row-lock-modes/*.go
go test -count=1 -v ./lessons/65-row-lock-modes
go test ./...
go test -race ./...
go vet ./...
```

```text
FOR UPDATE: receipt insert blocked (55P03)
FOR NO KEY UPDATE: receipt committed while lock held
```

The integration test checks both outcomes and verifies that exactly one receipt committed. Without `POSTGRES_TEST_URL`, it skips.

## Practice · Lock a chat before its revision changes

Implement `lockChatRevision(ctx context.Context, tx *sql.Tx, tenantID, chatID int) (int, error)` in [practice.go](../lessons/65-row-lock-modes/practice.go). The caller has already opened the transaction and selected the fixture schema. The table is `chats(id, tenant_id, revision)`.

1. Use both IDs as bound parameters and take a lock on the matching row. Return its current revision, including zero. The lock must conflict with a competing `FOR NO KEY UPDATE` and allow a receipt foreign-key check.

2. If there is no matching row in that tenant, return `0, errChatNotFound`. Leave rows from other tenants unlocked.

3. Return zero and preserve other errors, including context cancellation. Leave all writes, commit, and rollback to the caller.

```sh
go test -tags practice -count=1 -v ./lessons/65-row-lock-modes -run '^TestPractice'
```

## Common mistakes and completion

Lock the row on the caller's `*sql.Tx`. With a query on `*sql.DB`, the lock can be released at the end of the statement. Use the tenant predicate in SQL so the lookup cannot lock another tenant's row before you check scope. Choose the lock for what the operation must protect. A key-share lock protects a referenced key but still allows a revision update.

The practice is complete when the tagged tests pass and you can explain the three outcomes while the caller's transaction is open: a receipt can commit, a second revision writer conflicts, and an unrelated tenant's row remains available.
