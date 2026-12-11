//go:build practice

package main

import (
	"errors"
	"testing"
)

func TestPracticeCountIndexScansVisitsEveryBranch(t *testing.T) {
	root, err := decodePlan([]byte(`[{"Plan":{"Node Type":"Append","Plans":[
		{"Node Type":"Index Scan","Index Name":"history_idx","Actual Loops":3},
		{"Node Type":"Bitmap Heap Scan","Plans":[
			{"Node Type":"Bitmap Index Scan","Index Name":"history_idx"},
			{"Node Type":"Bitmap Index Scan","Index Name":"history_idx_old"}]},
		{"Node Type":"Index Only Scan","Index Name":"history_idx"},
		{"Node Type":"Seq Scan","Index Name":"history_idx"},
		{"Node Type":"Index Scan","Index Name":"History_idx"}
	]}}]`))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := countIndexScans(root, "history_idx"); err != nil || got != 3 {
		t.Fatalf("count=%d, error=%v; want 3 matching scan nodes", got, err)
	}
	if got, err := countIndexScans(root, "unknown_idx"); err != nil || got != 0 {
		t.Fatalf("count=%d, error=%v; want zero without an error", got, err)
	}
}

func TestPracticeCountIndexScansChecksRoot(t *testing.T) {
	root := planNode{NodeType: "Index Scan", IndexName: "history_idx"}
	if got, err := countIndexScans(root, "history_idx"); err != nil || got != 1 {
		t.Fatalf("count=%d, error=%v; want 1", got, err)
	}
}

func TestPracticeCountIndexScansRejectsBlankName(t *testing.T) {
	for _, name := range []string{"", " \t\n"} {
		got, err := countIndexScans(planNode{NodeType: "Index Scan"}, name)
		if got != 0 || !errors.Is(err, errIndexName) {
			t.Fatalf("name=%q: count=%d, error=%v; want errIndexName", name, got, err)
		}
	}
}
