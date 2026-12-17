package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestPostgresComparesLockOrders(t *testing.T) {
	dsn := os.Getenv("POSTGRES_TEST_URL")
	if dsn == "" {
		t.Skip("set POSTGRES_TEST_URL to a disposable PostgreSQL database")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal("invalid PostgreSQL test configuration")
	}
	defer db.Close()
	db.SetMaxOpenConns(2)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := demonstrate(ctx, db); err != nil {
		t.Fatal(err)
	}
}

func TestIsDeadlockMatchesWrappedSQLState(t *testing.T) {
	wrap := func(err error) error { return fmt.Errorf("acquire lock: %w", err) }
	if !isDeadlock(wrap(&pgconn.PgError{Code: "40P01"})) {
		t.Fatal("wrapped deadlock must match")
	}
	for _, err := range []error{
		nil, errors.New("deadlock detected"), context.Canceled,
		wrap(&pgconn.PgError{Code: "55P03"}), wrap(&pgconn.PgError{Code: "40001"}),
	} {
		if isDeadlock(err) {
			t.Fatalf("unexpected deadlock classification for %v", err)
		}
	}
}
