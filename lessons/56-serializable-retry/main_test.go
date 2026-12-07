package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
)

func TestRetrySerialization(t *testing.T) {
	failure := fmt.Errorf("commit: %w", &pgconn.PgError{Code: "40001"})
	unique := &pgconn.PgError{Code: "23505"}
	deadlock := &pgconn.PgError{Code: "40P01"}
	unknownCommit := errors.New("connection dropped during commit: 40001")
	for _, tc := range []struct {
		name      string
		limit     int
		first     error
		recover   bool
		wantCalls int
		wantValue int64
		wantErr   error
	}{
		{"success publishes value", 3, nil, false, 1, 42, nil},
		{"wrapped serialization failure then success", 3, failure, true, 2, 42, nil},
		{"exhaustion preserves last failure", 3, failure, false, 3, 0, failure},
		{"one attempt has no retry", 1, failure, true, 1, 0, failure},
		{"uniqueness failure stops", 3, unique, true, 1, 0, unique},
		{"deadlock outside this policy", 3, deadlock, true, 1, 0, deadlock},
		{"text does not classify unknown commit", 3, unknownCommit, true, 1, 0, unknownCommit},
		{"limit too small", 0, nil, false, 0, 0, errAttemptLimit},
		{"limit too large", 6, nil, false, 0, 0, errAttemptLimit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			value, err := retrySerialization(context.Background(), tc.limit, func() (int64, error) {
				calls++
				if tc.recover && calls > 1 {
					return 42, nil
				}
				return 42, tc.first
			})
			if calls != tc.wantCalls || value != tc.wantValue || !errors.Is(err, tc.wantErr) {
				t.Fatalf("calls=%d value=%d error=%v; want %d, %d, %v",
					calls, value, err, tc.wantCalls, tc.wantValue, tc.wantErr)
			}
		})
	}
}

func TestCancellationPreventsAnotherAttempt(t *testing.T) {
	for _, alreadyCanceled := range []bool{false, true} {
		ctx, cancel := context.WithCancel(context.Background())
		wantCalls := 1
		if alreadyCanceled {
			cancel()
			wantCalls = 0
		}
		calls := 0
		value, err := retrySerialization(ctx, 3, func() (int64, error) {
			calls++
			cancel()
			return 42, &pgconn.PgError{Code: "40001"}
		})
		cancel()
		if calls != wantCalls || value != 0 || !errors.Is(err, context.Canceled) {
			t.Fatalf("calls=%d (want %d), value=%d, error=%v", calls, wantCalls, value, err)
		}
	}
}

func TestPostgresRetriesWholeTransaction(t *testing.T) {
	dsn := os.Getenv("POSTGRES_TEST_URL")
	if dsn == "" {
		t.Skip("set POSTGRES_TEST_URL to a disposable PostgreSQL database")
	}
	config, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal("invalid PostgreSQL test configuration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	admin := stdlib.OpenDB(*config)
	defer admin.Close()
	var name string
	if err := admin.QueryRowContext(ctx, "SELECT 'lesson56_' || replace(gen_random_uuid()::text, '-', '')").Scan(&name); err != nil {
		t.Fatal(err)
	}
	schema := pgx.Identifier{name}.Sanitize()
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if _, err := admin.ExecContext(cleanup, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("cleanup: %v", err)
		}
	}()
	config.RuntimeParams["search_path"] = name
	db := stdlib.OpenDB(*config)
	defer db.Close()
	db.SetMaxOpenConns(2)
	if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
		t.Fatal(err)
	}

	var reads []int64
	var firstWriteErr error
	value, err := serializable(ctx, db, 3, func(tx *sql.Tx) (int64, error) {
		current, err := readRevision(ctx, tx, 1)
		if err != nil {
			return 0, err
		}
		reads = append(reads, current)
		if len(reads) == 1 {
			if _, err := tx.ExecContext(ctx, "INSERT INTO lesson56_conversations VALUES (2, 99)"); err != nil {
				return 0, err
			}
			// Test only: this other connection commits after the first snapshot.
			if _, err := db.ExecContext(ctx, "UPDATE lesson56_conversations SET revision = 10 WHERE id = 1"); err != nil {
				return 0, err
			}
		}
		saved, err := writeRevision(ctx, tx, 1, current+1)
		if len(reads) == 1 {
			firstWriteErr = err
		}
		return saved, err
	})
	if err != nil || value != 11 || !slices.Equal(reads, []int64{0, 10}) {
		t.Fatalf("result=%d, reads=%v, error=%v", value, reads, err)
	}
	var pgErr *pgconn.PgError
	if !errors.As(firstWriteErr, &pgErr) || pgErr.Code != "40001" {
		t.Fatalf("expected a real serialization failure, got %v", firstWriteErr)
	}
	var durable int64
	if err := db.QueryRowContext(ctx, "SELECT revision FROM lesson56_conversations WHERE id = 1").Scan(&durable); err != nil || durable != 11 {
		t.Fatalf("durable revision=%d, error=%v", durable, err)
	}
	var discarded int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM lesson56_conversations WHERE id = 2").Scan(&discarded); err != nil || discarded != 0 {
		t.Fatalf("rolled-back rows=%d, error=%v", discarded, err)
	}
}
