# 63. Roll back part of a PostgreSQL transaction

[Русская версия](ru/63-savepoints.md) · [Runnable example](../lessons/63-savepoints/main.go) · [Tests](../lessons/63-savepoints/main_test.go)

Lesson 62 used two transactions to show how a lock can delay another session. This lesson stays inside one transaction and discards a later write while keeping earlier work. In a chat backend, saving a message and its outbox event can form one required transaction. This fixture treats a preview as optional so you can see exactly which rows survive.

## Mark a point inside the transaction

`SAVEPOINT` marks a point inside the current transaction. `ROLLBACK TO SAVEPOINT` undoes the work after that point and leaves the named savepoint available. `RELEASE SAVEPOINT` removes the marker. The outer commit still controls whether the transaction's changes take effect. [SAVEPOINT](https://www.postgresql.org/docs/17/sql-savepoint.html) · [ROLLBACK TO SAVEPOINT](https://www.postgresql.org/docs/17/sql-rollback-to.html)

The [Go example](../lessons/63-savepoints/main.go) writes a message event before the savepoint. This SQL fragment shows the temporary preview write and its removal.

```sql
SAVEPOINT preview;
INSERT INTO lesson63_events VALUES (2, 'preview');
ROLLBACK TO SAVEPOINT preview;
RELEASE SAVEPOINT preview;
```

The example then writes an outbox event and checks the remaining rows before committing. All commands use the same `*sql.Tx`. The fixture table disappears at commit because it uses `ON COMMIT DROP`.

If an `INSERT` fails with a constraint violation after the savepoint, PostgreSQL rejects further ordinary commands in the failed subtransaction. Rolling back to the savepoint restores the transaction for the next command. SQLSTATE `23505` covers all unique violations. When only one conflict is expected, check the constraint name too. The reference backend targets specific constraints on reactions and read positions with `ON CONFLICT`. A savepoint can also protect a group of statements. [PostgreSQL error codes](https://www.postgresql.org/docs/17/errcodes-appendix.html)

## Check from the repository root

Use disposable PostgreSQL 17 and set `DATABASE_URL` and `POSTGRES_TEST_URL` using [lesson 54](54-pool-wait.md).

```sh
go run ./lessons/63-savepoints
gofmt -l lessons/63-savepoints/*.go
go test -count=1 -v ./lessons/63-savepoints
go test ./...
go test -race ./...
go vet ./...
```

```text
kept before commit: message, outbox
```

The integration test checks that the message and outbox rows survive and the preview is discarded. Without `POSTGRES_TEST_URL`, it skips.

## Practice · Insert an optional label

Implement `insertOptionalLabel(ctx context.Context, tx *sql.Tx, id int, label string) (bool, error)` in [practice.go](../lessons/63-savepoints/practice.go). The caller owns the transaction. Insert the supplied ID and label into `lesson63_labels(id, label)` with parameters inside a savepoint.

1. On success, release the savepoint and return `true, nil`.

2. If PostgreSQL reports `23505` for `lesson63_labels_name_key`, roll back to the savepoint, release it, and return `false, nil` only if both commands succeed.

3. For any other insert error, including a different `23505` or a failed check constraint, return `false` and preserve the original error for `errors.As`. Roll back to and release the savepoint while the transaction can still run commands. Return any savepoint or recovery error. Leave commit and full rollback to the caller.

```sh
go test -tags practice -count=1 -v ./lessons/63-savepoints -run '^TestPractice'
```

## Common mistakes and completion

Use `tx.ExecContext` for every step. A call through `db` can run on another connection. Releasing a savepoint does not recover a failed subtransaction, so roll back to it first. Treat a recovery error as a failed operation so the caller can roll back the transaction.

The practice is complete when the tagged tests pass against PostgreSQL and you can explain why a duplicate primary key must surface even though a duplicate label is allowed. Show that earlier writes and a follow-up insert survive recovery.
