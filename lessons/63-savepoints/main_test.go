package main

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"
)

func openTestDB(t *testing.T) (*sql.DB, context.Context) {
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
	return db, ctx
}

func TestPostgresRollsBackOnlyToSavepoint(t *testing.T) {
	db, ctx := openTestDB(t)
	kept, err := demonstrate(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if kept != "message, outbox" {
		t.Fatalf("kept rows = %q; want message, outbox", kept)
	}
}
