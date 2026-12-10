package main

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func TestPostgresConcurrentIndexRecoversFromFailedBuild(t *testing.T) {
	ctx, db, schema := openTestJobs(t)
	var out strings.Builder
	if err := demonstrate(ctx, db, schema, &out); err != nil {
		t.Fatal(err)
	}
	const want = "after failed build: valid=false\nafter rebuild: valid=true\n"
	if got := out.String(); got != want {
		t.Fatalf("output=%q, want %q", got, want)
	}
	_, err := db.ExecContext(ctx, "INSERT INTO "+jobTable(schema)+" VALUES (3, 'message:1')")
	if !hasSQLState(err, "23505") {
		t.Fatalf("rebuilt index must enforce uniqueness: %v", err)
	}
}

func TestPostgresConcurrentIndexRequiresStandaloneStatement(t *testing.T) {
	ctx, db, schema := openTestJobs(t)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, createJobIndex(schema))
	if !hasSQLState(err, "25001") {
		t.Fatalf("expected active SQL transaction error, got %v", err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if _, err := indexValid(ctx, db, schema); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("rejected statement must leave no index, got %v", err)
	}
}

func openTestJobs(t *testing.T) (context.Context, *sql.DB, string) {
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
	schema, err := createSchema(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := dropSchema(db, schema); err != nil {
			t.Errorf("cleanup test schema: %v", err)
		}
	})
	_, err = db.ExecContext(ctx, "CREATE TABLE "+jobTable(schema)+" (id bigint PRIMARY KEY, event_key text NOT NULL)")
	if err != nil {
		t.Fatal(err)
	}
	return ctx, db, schema
}
