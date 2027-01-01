package main

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"
)

func TestPostgresTransactionAndStatementBudgets(t *testing.T) {
	dsn := os.Getenv("POSTGRES_TEST_URL")
	if dsn == "" {
		t.Skip("set POSTGRES_TEST_URL to a disposable PostgreSQL 17 database")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal("invalid PostgreSQL test configuration")
	}
	t.Cleanup(func() { db.Close() })
	db.SetMaxOpenConns(1)

	for _, tt := range []struct {
		name             string
		transactionLimit string
		statementLimit   string
		want             timeoutObservation
	}{
		{"statement wins", "1s", "200ms", timeoutObservation{code: "57014", sameSession: true}},
		{"transaction wins", "200ms", "1s", timeoutObservation{code: "25P04", sameSession: false}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			got, err := observeTimeout(ctx, db, tt.transactionLimit, tt.statementLimit)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("observeTimeout = %+v, want %+v", got, tt.want)
			}
		})
	}
}
