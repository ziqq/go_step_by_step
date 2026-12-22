package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func testStatementDB(t *testing.T) (context.Context, *sql.DB) {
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
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	return ctx, db
}

func TestPostgresCancelsStatementAndRestoresSession(t *testing.T) {
	ctx, db := testStatementDB(t)
	if _, err := db.ExecContext(ctx, `SET statement_timeout = '2s'`); err != nil {
		t.Fatal(err)
	}
	if err := demonstrate(ctx, db); err != nil {
		t.Fatal(err)
	}
}

func TestIsQueryCanceledMatchesServerCode(t *testing.T) {
	wrapped := fmt.Errorf("query: %w", &pgconn.PgError{Code: "57014"})
	if !isQueryCanceled(wrapped) {
		t.Fatal("wrapped PostgreSQL cancellation should match")
	}
	for _, err := range []error{nil, context.DeadlineExceeded, &pgconn.PgError{Code: "55P03"}} {
		if isQueryCanceled(err) {
			t.Fatalf("unexpected PostgreSQL cancellation classification for %v", err)
		}
	}
}
