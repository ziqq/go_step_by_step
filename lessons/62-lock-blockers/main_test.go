package main

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"
)

func TestInspectWaitRejectsNonpositivePID(t *testing.T) {
	for _, pid := range []int{0, -1} {
		if _, err := inspectWait(context.Background(), nil, pid); !errors.Is(err, errPID) {
			t.Fatalf("pid=%d: error=%v; want errPID", pid, err)
		}
	}
}

func TestPostgresObservesBlockerAndRelease(t *testing.T) {
	dsn := os.Getenv("POSTGRES_TEST_URL")
	if dsn == "" {
		t.Skip("set POSTGRES_TEST_URL to a disposable PostgreSQL database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal("invalid PostgreSQL test configuration")
	}
	defer db.Close()

	during, after, err := demonstrate(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if during.eventType != "Lock" || len(during.blockers) != 1 || during.blockers[0] <= 0 {
		t.Fatalf("expected one live blocker during the wait: %+v", during)
	}
	if len(after.blockers) != 0 {
		t.Fatalf("expected no blockers after commit: %+v", after)
	}
	canceled, stop := context.WithCancel(ctx)
	stop()
	if _, err := inspectWait(canceled, db, during.blockers[0]); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}
	if _, err := inspectWait(ctx, db, 2147483647); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected no row for an absent PID, got %v", err)
	}
}
