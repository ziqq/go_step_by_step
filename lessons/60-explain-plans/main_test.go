package main

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"
)

func TestDecodePlanKeepsNestedNodes(t *testing.T) {
	data := []byte(`[{"Plan": {"Node Type":"Limit", "Actual Rows":10,
		"Local Hit Blocks":8, "Local Read Blocks":1,
		"Plans":[{"Node Type":"Index Scan", "Index Name":"history_idx"}]},
		"Execution Time":0.12}]`)
	got, err := decodePlan(data)
	if err != nil {
		t.Fatal(err)
	}
	if got.NodeType != "Limit" || got.ActualRows != 10 || got.LocalHitBlocks != 8 || got.LocalReadBlocks != 1 ||
		len(got.Plans) != 1 || got.Plans[0].NodeType != "Index Scan" || got.Plans[0].IndexName != "history_idx" {
		t.Fatalf("unexpected plan: %+v", got)
	}
}

func TestDecodePlanRejectsMissingRoot(t *testing.T) {
	for _, raw := range []string{`[]`, `null`, `[{}]`, `[{"Plan":{}}]`, `[{"Plan":{"Node Type":"Limit"}},{}]`} {
		if _, err := decodePlan([]byte(raw)); !errors.Is(err, errMissingPlan) {
			t.Errorf("decode %s: expected errMissingPlan, got %v", raw, err)
		}
	}
	if _, err := decodePlan([]byte(`[{broken`)); err == nil {
		t.Fatal("expected a JSON syntax error")
	}
}

func TestPostgresExplainsSamePageBeforeAndAfterIndex(t *testing.T) {
	dsn := os.Getenv("POSTGRES_TEST_URL")
	if dsn == "" {
		t.Skip("set POSTGRES_TEST_URL to a disposable PostgreSQL database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal("invalid PostgreSQL test configuration")
	}
	defer db.Close()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	if err := prepareHistory(ctx, conn); err != nil {
		t.Fatal(err)
	}
	before, err := explainHistory(ctx, conn, 7)
	if err != nil {
		t.Fatal(err)
	}
	if err := addHistoryIndex(ctx, conn); err != nil {
		t.Fatal(err)
	}
	after, err := explainHistory(ctx, conn, 7)
	if err != nil {
		t.Fatal(err)
	}
	if before.NodeType != "Limit" || after.NodeType != "Limit" || before.ActualRows != 10 || after.ActualRows != 10 {
		t.Fatalf("unexpected page sizes or root nodes: before=%+v, after=%+v", before, after)
	}
	// This shape is specific to the small, controlled PostgreSQL 17 fixture.
	if len(before.Plans) != 1 || before.Plans[0].NodeType != "Sort" {
		t.Fatalf("expected a sort before the index, got %+v", before.Plans)
	}
	if len(after.Plans) != 1 || after.Plans[0].IndexName != historyIndex {
		t.Fatalf("expected the history index after creation, got %+v", after.Plans)
	}
	if before.LocalHitBlocks+before.LocalReadBlocks == 0 || after.LocalHitBlocks+after.LocalReadBlocks == 0 {
		t.Fatal("expected local buffer counters for the temporary table")
	}
	empty, err := explainHistory(ctx, conn, 1001)
	if err != nil || empty.ActualRows != 0 {
		t.Fatalf("missing conversation: rows=%d, error=%v", empty.ActualRows, err)
	}
}
