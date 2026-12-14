package main

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"
)

func TestPostgresPartialIndexDependsOnKnownPredicate(t *testing.T) {
	ctx, _, conn := testSession(t)
	if err := prepareJobs(ctx, conn); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, mode, execute, wantIndex string
	}{
		{"custom status parameter", "force_custom_plan", "EXECUTE lesson61_by_status('pending', 0)", pendingIndex},
		{"generic status parameter", "force_generic_plan", "EXECUTE lesson61_by_status('pending', 0)", ""},
		{"generic fixed status", "force_generic_plan", "EXECUTE lesson61_pending(0)", pendingIndex},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := explain(ctx, conn, tc.mode, tc.execute)
			if err != nil || got.rows != 5 || got.indexName != tc.wantIndex {
				t.Fatalf("sample=%+v, error=%v; want five rows and index %q", got, err, tc.wantIndex)
			}
		})
	}
}

func TestPostgresPlanModeDoesNotLeak(t *testing.T) {
	ctx, _, conn := testSession(t)
	if err := prepareJobs(ctx, conn); err != nil {
		t.Fatal(err)
	}
	readMode := func() string {
		t.Helper()
		var mode string
		if err := conn.QueryRowContext(ctx, "SHOW plan_cache_mode").Scan(&mode); err != nil {
			t.Fatal(err)
		}
		return mode
	}
	before := readMode()
	if _, err := explain(ctx, conn, "force_generic_plan", "EXECUTE lesson61_pending(0)"); err != nil {
		t.Fatal(err)
	}
	if after := readMode(); after != before {
		t.Fatalf("plan_cache_mode changed from %q to %q", before, after)
	}
}

func testSession(t *testing.T) (context.Context, *sql.DB, *sql.Conn) {
	t.Helper()
	dsn := os.Getenv("POSTGRES_TEST_URL")
	if dsn == "" {
		t.Skip("set POSTGRES_TEST_URL to a disposable PostgreSQL database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal("invalid PostgreSQL test configuration")
	}
	t.Cleanup(func() { db.Close() })
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return ctx, db, conn
}
