package main

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"
)

func TestObserveTransactionStates(t *testing.T) {
	dsn := os.Getenv("POSTGRES_TEST_URL")
	if dsn == "" {
		t.Skip("set POSTGRES_TEST_URL to a disposable PostgreSQL database")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal("invalid PostgreSQL test configuration")
	}
	t.Cleanup(func() { db.Close() })
	db.SetMaxOpenConns(2)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	samples, err := observeTransaction(ctx, db)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"idle in transaction", "idle in transaction (aborted)", "idle"}
	if len(samples) != len(want) {
		t.Fatalf("got %d samples, want %d", len(samples), len(want))
	}
	pid := samples[0].pid
	for i, sample := range samples {
		if sample.pid != pid || pid <= 0 {
			t.Errorf("sample %d has PID %d, want same valid backend PID %d", i, sample.pid, pid)
		}
		if sample.state != want[i] {
			t.Errorf("sample %d state = %q, want %q", i, sample.state, want[i])
		}
		if !sample.stateChange.Valid {
			t.Errorf("sample %d has no state change timestamp", i)
		}
	}
	if !samples[0].xactStart.Valid || samples[2].xactStart.Valid {
		t.Error("expected xact_start for the open transaction and NULL after rollback")
	}
}
