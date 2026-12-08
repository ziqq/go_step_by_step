//go:build practice

package main

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestPracticeAcknowledgeJob(t *testing.T) {
	ctx, db := openTestQueue(t)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := db.ExecContext(ctx, "INSERT INTO lesson57_jobs (id) VALUES (1), (2)"); err != nil {
		t.Fatal(err)
	}
	claims, err := claimJobs(ctx, db, now, 1)
	requireClaims(t, claims, err, []int64{1}, 1, now.Add(time.Minute))

	requireLostClaim(t, acknowledgeJob(ctx, db, now, 99, 1))
	requireLostClaim(t, acknowledgeJob(ctx, db, now, 2, 0))
	requireLostClaim(t, acknowledgeJob(ctx, db, now.Add(time.Minute), 1, 1))

	// A later claim must fence out a delayed acknowledgement of attempt 1.
	now = now.Add(time.Minute)
	claims, err = claimJobs(ctx, db, now, 1)
	requireClaims(t, claims, err, []int64{1}, 2, now.Add(time.Minute))
	requireLostClaim(t, acknowledgeJob(ctx, db, now, 1, 1))

	var delivered bool
	var lease time.Time
	var attempt int64
	if err := db.QueryRowContext(ctx, "SELECT delivered, lease_until, attempt FROM lesson57_jobs WHERE id = 1").
		Scan(&delivered, &lease, &attempt); err != nil {
		t.Fatal(err)
	}
	if delivered || !lease.Equal(now.Add(time.Minute)) || attempt != 2 {
		t.Fatalf("stale acknowledgement changed job: delivered=%v, lease=%v, attempt=%d", delivered, lease, attempt)
	}
	if err := acknowledgeJob(ctx, db, now, 1, 2); err != nil {
		t.Fatal(err)
	}
	claims, err = claimJobs(ctx, db, now.Add(time.Minute), 10)
	requireClaims(t, claims, err, []int64{2}, 1, now.Add(2*time.Minute))
	var remainingLease sql.NullTime
	if err := db.QueryRowContext(ctx, "SELECT delivered, lease_until, attempt FROM lesson57_jobs WHERE id = 1").
		Scan(&delivered, &remainingLease, &attempt); err != nil {
		t.Fatal(err)
	}
	if !delivered || remainingLease.Valid || attempt != 2 {
		t.Fatalf("acknowledged job: delivered=%v, lease=%v, attempt=%d", delivered, remainingLease, attempt)
	}
	requireLostClaim(t, acknowledgeJob(ctx, db, now, 1, 2))
}

func TestPracticeAcknowledgeJobPreservesErrors(t *testing.T) {
	ctx, db := openTestQueue(t)
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := acknowledgeJob(canceled, db, time.Now(), 1, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if _, err := db.ExecContext(ctx, "DROP TABLE lesson57_jobs"); err != nil {
		t.Fatal(err)
	}
	var pgErr *pgconn.PgError
	err := acknowledgeJob(ctx, db, time.Now(), 1, 1)
	if !errors.As(err, &pgErr) || pgErr.Code != "42P01" {
		t.Fatalf("expected PostgreSQL undefined table, got %v", err)
	}
}

func requireLostClaim(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, errClaimLost) {
		t.Fatalf("expected errClaimLost, got %v", err)
	}
}
