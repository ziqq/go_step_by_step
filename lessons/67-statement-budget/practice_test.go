//go:build practice

package main

import (
	"context"
	"database/sql"
	"errors"
	"testing"
)

func practiceStatementDB(t *testing.T) (context.Context, *sql.DB) {
	t.Helper()
	ctx, db := testStatementDB(t)
	for _, query := range []string{
		`SET statement_timeout = '2s'`,
		`CREATE TEMP TABLE lesson67_writes (id int PRIMARY KEY)`,
	} {
		if _, err := db.ExecContext(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	return ctx, db
}

func checkStatementSession(t *testing.T, ctx context.Context, db *sql.DB, wantCount int) {
	t.Helper()
	var timeout string
	var count int
	if err := db.QueryRowContext(ctx, `SELECT current_setting('statement_timeout'), count(*) FROM lesson67_writes`).Scan(&timeout, &count); err != nil {
		t.Fatal(err)
	}
	if timeout != "2s" || count != wantCount {
		t.Fatalf("timeout = %q, writes = %d; want 2s and %d", timeout, count, wantCount)
	}
}

func TestPracticeRejectsInvalidBudgetBeforeOpeningTransaction(t *testing.T) {
	for _, millis := range []int{-1, 0, 5001} {
		err := withStatementBudget(context.Background(), nil, millis, func(context.Context, *sql.Tx) error {
			t.Fatal("invalid budget must not invoke work")
			return nil
		})
		if !errors.Is(err, errInvalidStatementBudget) {
			t.Errorf("budget %d: got %v; want errInvalidStatementBudget", millis, err)
		}
	}
}

func TestPracticeCommitsAndRestoresSession(t *testing.T) {
	ctx, db := practiceStatementDB(t)
	calls := 0
	err := withStatementBudget(ctx, db, 250, func(ctx context.Context, tx *sql.Tx) error {
		calls++
		var timeout string
		if err := tx.QueryRowContext(ctx, `SHOW statement_timeout`).Scan(&timeout); err != nil {
			return err
		}
		if timeout != "250ms" {
			t.Fatalf("timeout = %q; want 250ms", timeout)
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO lesson67_writes VALUES (1)`)
		return err
	})
	if err != nil || calls != 1 {
		t.Fatalf("calls = %d, error = %v; want one call and nil", calls, err)
	}
	checkStatementSession(t, ctx, db, 1)
}

func TestPracticeRollsBackAndPreservesErrors(t *testing.T) {
	errWork := errors.New("work failed after write")
	for _, tc := range []struct {
		name string
		fail func(context.Context, *sql.Tx) error
		want func(error) bool
	}{
		{"callback error", func(context.Context, *sql.Tx) error { return errWork },
			func(err error) bool { return errors.Is(err, errWork) }},
		{"server timeout", func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `SELECT pg_sleep(1)`)
			return err
		}, isQueryCanceled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, db := practiceStatementDB(t)
			calls := 0
			err := withStatementBudget(ctx, db, 100, func(ctx context.Context, tx *sql.Tx) error {
				calls++
				if _, err := tx.ExecContext(ctx, `INSERT INTO lesson67_writes VALUES (1)`); err != nil {
					return err
				}
				return tc.fail(ctx, tx)
			})
			if calls != 1 || !tc.want(err) {
				t.Fatalf("calls = %d, error = %v; want one call and the original error", calls, err)
			}
			checkStatementSession(t, ctx, db, 0)
		})
	}
}
