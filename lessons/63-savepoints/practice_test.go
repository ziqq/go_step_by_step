//go:build practice

package main

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestPracticeInsertOptionalLabel(t *testing.T) {
	for _, tc := range []struct {
		name           string
		id             int
		label          string
		wantInserted   bool
		wantState      string
		wantConstraint string
	}{
		{name: "new label", id: 2, label: "support", wantInserted: true},
		{name: "duplicate label", id: 2, label: "urgent"},
		{name: "duplicate primary key", id: 1, label: "support", wantState: "23505", wantConstraint: "lesson63_labels_pkey"},
		{name: "empty label", id: 2, label: "", wantState: "23514", wantConstraint: "lesson63_labels_nonempty"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, ctx := openTestDB(t)
			tx, err := db.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()

			if _, err := tx.ExecContext(ctx, `CREATE TEMP TABLE lesson63_labels (
				id int CONSTRAINT lesson63_labels_pkey PRIMARY KEY,
				label text NOT NULL CONSTRAINT lesson63_labels_name_key UNIQUE,
				CONSTRAINT lesson63_labels_nonempty CHECK (label <> '')
			) ON COMMIT DROP`); err != nil {
				t.Fatal(err)
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO lesson63_labels VALUES (1, 'urgent')`); err != nil {
				t.Fatal(err)
			}

			inserted, err := insertOptionalLabel(ctx, tx, tc.id, tc.label)
			if inserted != tc.wantInserted {
				t.Fatalf("inserted = %v; want %v (error: %v)", inserted, tc.wantInserted, err)
			}
			if tc.wantState == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			} else {
				var pgErr *pgconn.PgError
				if !errors.As(err, &pgErr) || pgErr.Code != tc.wantState || pgErr.ConstraintName != tc.wantConstraint {
					t.Fatalf("error = %v; want PostgreSQL %s from %s", err, tc.wantState, tc.wantConstraint)
				}
			}

			if _, err := tx.ExecContext(ctx,
				`INSERT INTO lesson63_labels VALUES (9, 'follow-up')`); err != nil {
				t.Fatalf("transaction should still accept writes: %v", err)
			}
			var labels string
			if err := tx.QueryRowContext(ctx,
				`SELECT string_agg(label, ', ' ORDER BY id) FROM lesson63_labels`).Scan(&labels); err != nil {
				t.Fatal(err)
			}
			want := "urgent, follow-up"
			if tc.wantInserted {
				want = "urgent, support, follow-up"
			}
			if labels != want {
				t.Fatalf("labels = %q; want %q", labels, want)
			}
			if err := tx.Commit(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
