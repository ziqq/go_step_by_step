package main

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"
)

func TestIdleTimeoutClosesSessionAndPoolStillWorks(t *testing.T) {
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
	if err := observeIdleTimeout(ctx, db); err != nil {
		t.Fatal(err)
	}
}
