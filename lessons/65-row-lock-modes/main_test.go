package main

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"
)

func testFixture(t *testing.T) (context.Context, *sql.DB, string) {
	t.Helper()
	dsn := os.Getenv("POSTGRES_TEST_URL")
	if dsn == "" {
		t.Skip("set POSTGRES_TEST_URL to a disposable PostgreSQL database")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal("invalid PostgreSQL test configuration")
	}
	db.SetMaxOpenConns(2)
	t.Cleanup(func() { db.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	schema, err := createFixture(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := dropFixture(db, schema); err != nil {
			t.Errorf("drop fixture: %v", err)
		}
	})
	return ctx, db, schema
}

func TestPostgresForeignKeyCheckWithRowLocks(t *testing.T) {
	ctx, db, schema := testFixture(t)
	if err := demonstrate(ctx, db, schema); err != nil {
		t.Fatal(err)
	}

	reader, err := beginFixtureTx(ctx, db, schema)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Rollback()
	var receipts int
	if err := reader.QueryRowContext(ctx, `SELECT count(*) FROM receipts WHERE chat_id = 1`).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if receipts != 1 {
		t.Fatalf("committed receipt count = %d; want 1", receipts)
	}
}
