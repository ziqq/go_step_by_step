package main

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestIsStatusViolation(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{"wrapped status violation", errors.Join(errors.New("validate"), &pgconn.PgError{Code: "23514", ConstraintName: "lesson58_status_check"}), true},
		{"other check", &pgconn.PgError{Code: "23514", ConstraintName: "another_check"}, false},
		{"other SQLSTATE", &pgconn.PgError{Code: "23505", ConstraintName: "lesson58_status_check"}, false},
		{"error text", errors.New("23514 lesson58_status_check"), false},
		{"no error", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := isStatusViolation(tc.err); got != tc.want {
				t.Fatalf("isStatusViolation(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func TestPostgresStagesCheckValidation(t *testing.T) {
	ctx, conn := openTestJobs(t)
	execSQL(t, ctx, conn, "INSERT INTO pg_temp.lesson58_jobs VALUES (1, 'queued')")
	execSQL(t, ctx, conn, addStatusCheck)
	requireValidation(t, ctx, conn, false)

	execSQL(t, ctx, conn, "INSERT INTO pg_temp.lesson58_jobs VALUES (2, 'pending')")
	for _, query := range []string{
		"INSERT INTO pg_temp.lesson58_jobs VALUES (3, 'queued')",
		"UPDATE pg_temp.lesson58_jobs SET status = 'queued' WHERE id = 2",
		validateStatusCheck,
	} {
		_, err := conn.ExecContext(ctx, query)
		if !isStatusViolation(err) {
			t.Fatalf("%s: expected status violation, got %v", query, err)
		}
	}
	requireValidation(t, ctx, conn, false)
	requireStatus(t, ctx, conn, 1, "queued")
	requireStatus(t, ctx, conn, 2, "pending")

	execSQL(t, ctx, conn, "UPDATE pg_temp.lesson58_jobs SET status = 'pending' WHERE id = 1")
	execSQL(t, ctx, conn, validateStatusCheck)
	requireValidation(t, ctx, conn, true)
}

func openTestJobs(t *testing.T) (context.Context, *sql.Conn) {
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
	execSQL(t, ctx, conn, createJobs)
	return ctx, conn
}

func execSQL(t *testing.T, ctx context.Context, conn *sql.Conn, query string) {
	t.Helper()
	if _, err := conn.ExecContext(ctx, query); err != nil {
		t.Fatal(err)
	}
}

func requireValidation(t *testing.T, ctx context.Context, conn *sql.Conn, want bool) {
	t.Helper()
	var got bool
	err := conn.QueryRowContext(ctx, `
		SELECT convalidated FROM pg_catalog.pg_constraint
		WHERE conrelid = 'pg_temp.lesson58_jobs'::regclass AND conname = 'lesson58_status_check'
	`).Scan(&got)
	if err != nil || got != want {
		t.Fatalf("convalidated=%v, error=%v; want %v", got, err, want)
	}
}

func requireStatus(t *testing.T, ctx context.Context, conn *sql.Conn, id int64, want string) {
	t.Helper()
	var got string
	err := conn.QueryRowContext(ctx, "SELECT status FROM pg_temp.lesson58_jobs WHERE id = $1", id).Scan(&got)
	if err != nil || got != want {
		t.Fatalf("job %d: status=%q, error=%v; want %q", id, got, err, want)
	}
}
