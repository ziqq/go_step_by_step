package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
)

func TestReadRejectsBeforeDatabase(t *testing.T) {
	for _, key := range []messageKey{{0, 9, 7}, {1, -1, 7}, {1, 9, 0}} {
		if body, err := (store{}).ReadBody(context.Background(), key); body != "" || !errors.Is(err, errInvalid) {
			t.Fatalf("body=%q error=%v", body, err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if body, err := (store{}).ReadBody(ctx, messageKey{}); body != "" || !errors.Is(err, context.Canceled) {
		t.Fatalf("context precedence: body=%q error=%v", body, err)
	}
	if body, err := (store{}).ReadBody(context.Background(), messageKey{1, 9, 7}); body != "" || !errors.Is(err, errDatabase) {
		t.Fatalf("missing database: body=%q error=%v", body, err)
	}
}

func TestPostgresPool(t *testing.T) {
	t.Run("scoped reads and missing rows return capacity", func(t *testing.T) {
		ctx, db, _ := testDatabase(t)
		for _, key := range []messageKey{{2, 9, 7}, {1, 10, 7}, {1, 9, 8}} {
			body, err := (store{db}).ReadBody(ctx, key)
			if body != "" || !errors.Is(err, errNotFound) {
				t.Fatalf("scope %+v: body=%q error=%v", key, body, err)
			}
			assertReleased(t, db)
		}
		assertRead(t, ctx, db)
	})
	t.Run("deadline while sole connection is held", func(t *testing.T) {
		ctx, db, _ := testDatabase(t)
		held, err := db.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer held.Close()
		before := db.Stats().WaitCount
		limited, cancel := context.WithTimeout(ctx, 75*time.Millisecond)
		defer cancel()
		body, err := (store{db}).ReadBody(limited, messageKey{1, 9, 7})
		if body != "" || !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("body=%q error=%v", body, err)
		}
		stats := db.Stats()
		if stats.InUse != 1 || stats.OpenConnections != 1 || stats.WaitCount <= before {
			t.Fatalf("held connection and pool wait: %+v", stats)
		}
		if err := held.Close(); err != nil {
			t.Fatal(err)
		}
		assertRead(t, ctx, db)
	})
	t.Run("cancel an observed waiter without releasing its holder", func(t *testing.T) {
		ctx, db, _ := testDatabase(t)
		held, err := db.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer held.Close()
		waiting, cancel := context.WithCancel(ctx)
		defer cancel()
		before := db.Stats().WaitCount
		result := launch(t, cancel, func() outcome {
			body, err := (store{db}).ReadBody(waiting, messageKey{1, 9, 7})
			return outcome{body, err}
		})
		waitUntil(t, ctx, func() bool { return db.Stats().WaitCount > before })
		cancel()
		got := <-result
		if got.body != "" || !errors.Is(got.err, context.Canceled) {
			t.Fatalf("canceled waiter: %+v", got)
		}
		if db.Stats().InUse != 1 {
			t.Fatal("canceled waiter changed holder ownership")
		}
		if err := held.Close(); err != nil {
			t.Fatal(err)
		}
		assertRead(t, ctx, db)
	})
	t.Run("release lets an observed waiter finish", func(t *testing.T) {
		ctx, db, _ := testDatabase(t)
		held, err := db.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer held.Close()
		waiting, cancel := context.WithCancel(ctx)
		defer cancel()
		before := db.Stats().WaitCount
		result := launch(t, cancel, func() outcome {
			body, err := (store{db}).ReadBody(waiting, messageKey{1, 9, 7})
			return outcome{body, err}
		})
		waitUntil(t, ctx, func() bool { return db.Stats().WaitCount > before })
		if err := held.Close(); err != nil {
			t.Fatal(err)
		}
		got := <-result
		if got.body != " hello ' 🙂 " || got.err != nil {
			t.Fatalf("released waiter: %+v", got)
		}
		assertReleased(t, db)
		assertRead(t, ctx, db)
	})
	t.Run("context also cancels an acquired SQL operation", func(t *testing.T) {
		ctx, db, observer := testDatabase(t)
		gate, err := observer.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer gate.Rollback()
		if _, err := gate.ExecContext(ctx, "LOCK TABLE lesson54_messages IN ACCESS EXCLUSIVE MODE"); err != nil {
			t.Fatal(err)
		}
		reading, cancel := context.WithCancel(ctx)
		defer cancel()
		result := launch(t, cancel, func() outcome {
			body, err := (store{db}).ReadBody(reading, messageKey{1, 9, 7})
			return outcome{body, err}
		})
		waitUntil(t, ctx, func() bool {
			var waiting bool
			err := observer.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity
    WHERE application_name=current_setting('application_name') AND wait_event_type='Lock'
    AND query LIKE 'SELECT body FROM lesson54_messages%')`).Scan(&waiting)
			if err != nil {
				t.Fatal(err)
			}
			return waiting
		})
		cancel()
		got := <-result
		if got.body != "" || !errors.Is(got.err, context.Canceled) {
			t.Fatalf("SQL cancellation: %+v", got)
		}
		if err := gate.Rollback(); err != nil {
			t.Fatal(err)
		}
		// The driver may discard a canceled physical connection. Capacity must recover.
		assertRead(t, ctx, db)
	})
	t.Run("SQL failure is not not-found and does not retain a slot", func(t *testing.T) {
		ctx, db, observer := testDatabase(t)
		if _, err := observer.ExecContext(ctx, "ALTER TABLE lesson54_messages RENAME COLUMN body TO saved_body"); err != nil {
			t.Fatal(err)
		}
		body, err := (store{db}).ReadBody(ctx, messageKey{1, 9, 7})
		var pgErr *pgconn.PgError
		if body != "" || errors.Is(err, errNotFound) || !errors.As(err, &pgErr) || pgErr.Code != "42703" {
			t.Fatalf("body=%q error=%v", body, err)
		}
		assertReleased(t, db)
		if _, err := observer.ExecContext(ctx, "ALTER TABLE lesson54_messages RENAME COLUMN saved_body TO body"); err != nil {
			t.Fatal(err)
		}
		assertRead(t, ctx, db)
	})
}

type outcome struct {
	body string
	err  error
}

func launch(t *testing.T, cancel context.CancelFunc, fn func() outcome) <-chan outcome {
	t.Helper()
	result := make(chan outcome, 1)
	done := make(chan struct{})
	go func() { defer close(done); result <- fn() }()
	t.Cleanup(func() { cancel(); <-done })
	return result
}
func waitUntil(t *testing.T, ctx context.Context, ready func() bool) {
	t.Helper()
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for !ready() {
		select {
		case <-ctx.Done():
			t.Fatal("expected wait was not observed")
		case <-tick.C:
		}
	}
}
func assertReleased(t *testing.T, db *sql.DB) {
	t.Helper()
	stats := db.Stats()
	if stats.InUse != 0 || stats.OpenConnections > 1 || stats.MaxOpenConnections != 1 {
		t.Fatalf("pool capacity: %+v", stats)
	}
}
func assertRead(t *testing.T, ctx context.Context, db *sql.DB) {
	t.Helper()
	body, err := (store{db}).ReadBody(ctx, messageKey{1, 9, 7})
	if err != nil || body != " hello ' 🙂 " {
		t.Fatalf("body=%q error=%v", body, err)
	}
	assertReleased(t, db)
}

func testDatabase(t *testing.T) (context.Context, *sql.DB, *sql.DB) {
	t.Helper()
	dsn := os.Getenv("POSTGRES_TEST_URL")
	if dsn == "" {
		t.Skip("set POSTGRES_TEST_URL to a disposable PostgreSQL database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	config, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal("invalid PostgreSQL test configuration")
	}
	admin := stdlib.OpenDB(*config)
	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		_ = admin.Close()
		t.Fatal(err)
	}
	name := "lesson54_test_" + hex.EncodeToString(suffix[:])
	schema := pgx.Identifier{name}.Sanitize()
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		_ = admin.Close()
		t.Fatal(err)
	}
	scoped := config.Copy()
	scoped.RuntimeParams["search_path"] = name
	scoped.RuntimeParams["application_name"] = name
	db := stdlib.OpenDB(*scoped)
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	observer := stdlib.OpenDB(*scoped)
	observer.SetMaxOpenConns(3)
	t.Cleanup(func() {
		_ = db.Close()
		_ = observer.Close()
		cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if _, err := admin.ExecContext(cleanup, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("clean up owned schema: %v", err)
		}
		_ = admin.Close()
	})
	if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO lesson54_messages VALUES (1,9,7,$1)", " hello ' 🙂 "); err != nil {
		t.Fatal(err)
	}
	return ctx, db, observer
}
