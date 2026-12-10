//go:build practice

package main

import (
	"context"
	"errors"
	"slices"
	"testing"
)

func TestPracticeDuplicateKeysLimit(t *testing.T) {
	for _, limit := range []int{0, 11} {
		rows, err := duplicateKeys(context.Background(), nil, "unused", limit)
		if len(rows) != 0 || !errors.Is(err, errDuplicateLimit) {
			t.Fatalf("limit %d: rows=%v, error=%v; want errDuplicateLimit", limit, rows, err)
		}
	}
}

func TestPracticeDuplicateKeysGroupsAndOrders(t *testing.T) {
	ctx, db, schema := openTestJobs(t)
	_, err := db.ExecContext(ctx, "INSERT INTO "+jobTable(schema)+` VALUES
		(1, 'a'), (2, 'z'), (3, 'B'), (4, 'one'),
		(5, 'z'), (6, 'a'), (7, 'a'), (8, 'B')`)
	if err != nil {
		t.Fatal(err)
	}
	want := []duplicateKey{{Key: "B", Count: 2}, {Key: "a", Count: 3}, {Key: "z", Count: 2}}
	for _, limit := range []int{1, 2, 10} {
		rows, err := duplicateKeys(ctx, db, schema, limit)
		if err != nil || !slices.Equal(rows, want[:min(limit, len(want))]) {
			t.Fatalf("limit %d: rows=%v, error=%v; want %v", limit, rows, err, want[:min(limit, len(want))])
		}
	}
	var total int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM "+jobTable(schema)).Scan(&total); err != nil || total != 8 {
		t.Fatalf("report must preserve the fixture: total=%d, error=%v", total, err)
	}
}

func TestPracticeDuplicateKeysEmptyAndErrors(t *testing.T) {
	ctx, db, schema := openTestJobs(t)
	rows, err := duplicateKeys(ctx, db, schema, 1)
	if err != nil || len(rows) != 0 {
		t.Fatalf("empty table: rows=%v, error=%v", rows, err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	rows, err = duplicateKeys(canceled, db, schema, 1)
	if len(rows) != 0 || !errors.Is(err, context.Canceled) {
		t.Fatalf("rows=%v, error=%v; want context.Canceled", rows, err)
	}
	_, err = db.ExecContext(ctx, "DROP TABLE "+jobTable(schema))
	if err != nil {
		t.Fatal(err)
	}
	rows, err = duplicateKeys(ctx, db, schema, 1)
	if len(rows) != 0 || !hasSQLState(err, "42P01") {
		t.Fatalf("rows=%v, error=%v; want SQLSTATE 42P01", rows, err)
	}
}
