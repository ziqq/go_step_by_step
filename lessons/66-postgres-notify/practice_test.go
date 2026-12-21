//go:build practice

package main

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
)

func practiceConnections(t *testing.T) (context.Context, *pgx.Conn, *pgx.Conn) {
	t.Helper()
	ctx, dsn := notificationTestDB(t)
	listener, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close(ctx) })
	if _, err := listener.Exec(ctx, `LISTEN lesson66_chat_wake`); err != nil {
		t.Fatal(err)
	}
	writer, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { writer.Close(ctx) })
	return ctx, listener, writer
}

func requireWake(t *testing.T, ctx context.Context, listener *pgx.Conn, payload string) {
	t.Helper()
	got, err := listener.WaitForNotification(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got.Channel != "lesson66_chat_wake" || got.Payload != payload {
		t.Fatalf("got notification %q %q; want lesson66_chat_wake %q", got.Channel, got.Payload, payload)
	}
}

func TestPracticePublishesOnlyWhenCallerCommits(t *testing.T) {
	ctx, listener, writer := practiceConnections(t)
	discarded, err := writer.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer discarded.Rollback(ctx)
	if err := publishChatWake(ctx, discarded, 7, 8); err != nil {
		t.Fatal(err)
	}
	if err := discarded.Rollback(ctx); err != nil {
		t.Fatalf("caller should still be able to roll back: %v", err)
	}

	committed, err := writer.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer committed.Rollback(ctx)
	if err := publishChatWake(ctx, committed, 7, 9); err != nil {
		t.Fatal(err)
	}
	if err := committed.Commit(ctx); err != nil {
		t.Fatalf("caller should still be able to commit: %v", err)
	}
	requireWake(t, ctx, listener, "7:9")
}

func TestPracticeRejectsInvalidIDsWithoutPublishing(t *testing.T) {
	ctx, listener, writer := practiceConnections(t)
	tx, err := writer.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	for _, ids := range [][2]int64{{0, 9}, {-1, 9}, {7, 0}, {7, -1}} {
		if err := publishChatWake(ctx, tx, ids[0], ids[1]); !errors.Is(err, errInvalidWakeScope) {
			t.Errorf("IDs %v: got %v; want errInvalidWakeScope", ids, err)
		}
	}
	if _, err := tx.Exec(ctx, `SELECT pg_notify($1, $2)`, practiceWakeChannel, "control"); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	requireWake(t, ctx, listener, "control")
}

func TestPracticePreservesClosedTransactionError(t *testing.T) {
	ctx, _, writer := practiceConnections(t)
	tx, err := writer.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if err := publishChatWake(ctx, tx, 7, 9); !errors.Is(err, pgx.ErrTxClosed) {
		t.Fatalf("got %v; want pgx.ErrTxClosed", err)
	}
}
