//go:build practice

package main

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestPracticeLocksRevisionWithoutBlockingReceipt(t *testing.T) {
	ctx, db, schema := testFixture(t)
	holder, err := beginFixtureTx(ctx, db, schema)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Rollback()

	revision, err := lockChatRevision(ctx, holder, 7, 1)
	if err != nil || revision != 4 {
		t.Fatalf("revision = %d, error = %v; want 4 and nil", revision, err)
	}

	receipt, err := beginFixtureTx(ctx, db, schema)
	if err != nil {
		t.Fatal(err)
	}
	defer receipt.Rollback()
	if _, err := receipt.ExecContext(ctx, `SET LOCAL lock_timeout = '100ms'`); err != nil {
		t.Fatal(err)
	}
	if _, err := receipt.ExecContext(ctx, `INSERT INTO receipts (chat_id) VALUES (1)`); err != nil {
		t.Fatalf("foreign-key check should succeed with the holder open: %v", err)
	}
	if err := receipt.Commit(); err != nil {
		t.Fatal(err)
	}

	competitor, err := beginFixtureTx(ctx, db, schema)
	if err != nil {
		t.Fatal(err)
	}
	defer competitor.Rollback()
	var id int
	err = competitor.QueryRowContext(ctx, `SELECT id FROM chats WHERE id = 1 FOR NO KEY UPDATE NOWAIT`).Scan(&id)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "55P03" {
		t.Fatalf("another revision writer should conflict; got %v", err)
	}
	if err := holder.Commit(); err != nil {
		t.Fatalf("caller should still own the transaction: %v", err)
	}
}

func TestPracticeDistinguishesMissingScopeAndZeroRevision(t *testing.T) {
	ctx, db, schema := testFixture(t)
	tx, err := beginFixtureTx(ctx, db, schema)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()

	for _, chatID := range []int{3, 999} {
		if revision, err := lockChatRevision(ctx, tx, 7, chatID); revision != 0 || !errors.Is(err, errChatNotFound) {
			t.Errorf("chat %d: revision = %d, error = %v; want 0 and errChatNotFound", chatID, revision, err)
		}
	}
	outside, err := beginFixtureTx(ctx, db, schema)
	if err != nil {
		t.Fatal(err)
	}
	defer outside.Rollback()
	var id int
	if err := outside.QueryRowContext(ctx, `SELECT id FROM chats WHERE id = 3 FOR UPDATE NOWAIT`).Scan(&id); err != nil {
		t.Errorf("other tenant's row should remain unlocked: %v", err)
	}
	if revision, err := lockChatRevision(ctx, tx, 7, 2); revision != 0 || err != nil {
		t.Errorf("existing chat: revision = %d, error = %v; want 0 and nil", revision, err)
	}
}

func TestPracticePreservesCanceledContext(t *testing.T) {
	ctx, db, schema := testFixture(t)
	tx, err := beginFixtureTx(ctx, db, schema)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if revision, err := lockChatRevision(canceled, tx, 7, 1); revision != 0 || !errors.Is(err, context.Canceled) {
		t.Fatalf("revision = %d, error = %v; want 0 and context.Canceled", revision, err)
	}
}
