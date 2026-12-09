//go:build practice

package main

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestPracticeRejectsBadBatchLimit(t *testing.T) {
	for _, limit := range []int{0, 11} {
		ids, err := backfillBatch(context.Background(), nil, limit)
		if len(ids) != 0 || !errors.Is(err, errBatchLimit) {
			t.Fatalf("limit %d: ids=%v, error=%v; want errBatchLimit", limit, ids, err)
		}
	}
}

func TestPracticeBackfillsOnlyKnownLegacyRows(t *testing.T) {
	ctx, conn := openTestJobs(t)
	execSQL(t, ctx, conn, `
		INSERT INTO pg_temp.lesson58_jobs VALUES
			(9, 'queued'), (2, 'queued'), (3, 'processing'), (6, 'queued'),
			(4, 'delivered'), (1, 'unknown'), (5, 'pending')
	`)
	execSQL(t, ctx, conn, addStatusCheck)

	for _, want := range [][]int64{{2, 6}, {9}, nil} {
		ids, err := backfillBatch(ctx, conn, 2)
		if err != nil || !slices.Equal(ids, want) {
			t.Fatalf("ids=%v, error=%v; want ids=%v", ids, err, want)
		}
		for _, id := range want {
			requireStatus(t, ctx, conn, id, "pending")
		}
	}
	requireStatus(t, ctx, conn, 1, "unknown")
	requireStatus(t, ctx, conn, 3, "processing")
	requireStatus(t, ctx, conn, 4, "delivered")
	requireStatus(t, ctx, conn, 5, "pending")
	requireValidation(t, ctx, conn, false)
	_, err := conn.ExecContext(ctx, validateStatusCheck)
	if !isStatusViolation(err) {
		t.Fatalf("expected the unknown status to block validation, got %v", err)
	}
}

func TestPracticePreservesDatabaseAndContextErrors(t *testing.T) {
	ctx, conn := openTestJobs(t)
	execSQL(t, ctx, conn, "INSERT INTO pg_temp.lesson58_jobs VALUES (1, 'queued')")
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	ids, err := backfillBatch(canceled, conn, 1)
	if len(ids) != 0 || !errors.Is(err, context.Canceled) {
		t.Fatalf("ids=%v, error=%v; want context.Canceled", ids, err)
	}
	requireStatus(t, ctx, conn, 1, "queued")
	execSQL(t, ctx, conn, "DROP TABLE pg_temp.lesson58_jobs")
	ids, err = backfillBatch(ctx, conn, 1)
	var pgErr *pgconn.PgError
	if len(ids) != 0 || !errors.As(err, &pgErr) || pgErr.Code != "42P01" {
		t.Fatalf("ids=%v, error=%v; want SQLSTATE 42P01", ids, err)
	}
}
