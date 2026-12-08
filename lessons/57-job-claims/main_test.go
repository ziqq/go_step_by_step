package main

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

func TestClaimJobsRejectsInvalidLimit(t *testing.T) {
	for _, limit := range []int{0, 11} {
		got, err := claimJobs(context.Background(), nil, time.Time{}, limit)
		if got != nil || !errors.Is(err, errBatchLimit) {
			t.Fatalf("limit %d: claims=%v, error=%v", limit, got, err)
		}
	}
}

func TestPostgresClaimsSkipLockedJobs(t *testing.T) {
	ctx, db := openTestQueue(t)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := db.ExecContext(ctx, `
		INSERT INTO lesson57_jobs (id, delivered) VALUES (1, false), (2, false), (3, false), (4, true)
	`); err != nil {
		t.Fatal(err)
	}

	first, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Rollback()
	pending, err := claimBatch(ctx, first, now, 1)
	requireClaims(t, pending, err, []int64{1}, 1, now.Add(time.Minute))

	// The first transaction still holds row 1 while this claim commits.
	got, err := claimJobs(ctx, db, now, 2)
	requireClaims(t, got, err, []int64{2, 3}, 1, now.Add(time.Minute))
	if err := first.Rollback(); err != nil {
		t.Fatal(err)
	}

	got, err = claimJobs(ctx, db, now, 10)
	requireClaims(t, got, err, []int64{1}, 1, now.Add(time.Minute))
	got, err = claimJobs(ctx, db, now.Add(59*time.Second), 10)
	requireClaims(t, got, err, nil, 1, time.Time{})
	got, err = claimJobs(ctx, db, now.Add(time.Minute), 10)
	requireClaims(t, got, err, []int64{1, 2, 3}, 2, now.Add(2*time.Minute))
}

func TestPostgresCanceledClaimReturnsNoWork(t *testing.T) {
	ctx, db := openTestQueue(t)
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	got, err := claimJobs(canceled, db, time.Now(), 1)
	if got != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("claims=%v, error=%v", got, err)
	}
}

func requireClaims(t *testing.T, got []jobClaim, err error, ids []int64, attempt int64, until time.Time) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	var gotIDs []int64
	for _, claim := range got {
		gotIDs = append(gotIDs, claim.ID)
		if claim.Attempt != attempt || !claim.LeaseUntil.Equal(until) {
			t.Fatalf("claim=%+v, want attempt %d with expiry %s", claim, attempt, until)
		}
	}
	if !slices.Equal(gotIDs, ids) {
		t.Fatalf("claimed ids=%v, want %v", gotIDs, ids)
	}
}

func openTestQueue(t *testing.T) (context.Context, *sql.DB) {
	t.Helper()
	dsn := os.Getenv("POSTGRES_TEST_URL")
	if dsn == "" {
		t.Skip("set POSTGRES_TEST_URL to a disposable PostgreSQL database")
	}
	config, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal("invalid PostgreSQL test configuration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)

	admin := stdlib.OpenDB(*config)
	t.Cleanup(func() { admin.Close() })
	var name string
	if err := admin.QueryRowContext(ctx, "SELECT 'lesson57_' || replace(gen_random_uuid()::text, '-', '')").Scan(&name); err != nil {
		t.Fatal(err)
	}
	schema := pgx.Identifier{name}.Sanitize()
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if _, err := admin.ExecContext(cleanup, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("cleanup: %v", err)
		}
	})
	config.RuntimeParams["search_path"] = name
	db := stdlib.OpenDB(*config)
	t.Cleanup(func() { db.Close() })
	db.SetMaxOpenConns(2)
	if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
		t.Fatal(err)
	}
	return ctx, db
}
