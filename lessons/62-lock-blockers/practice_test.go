//go:build practice

package main

import (
	"errors"
	"slices"
	"testing"
)

func TestPracticeRootBlockersBranchesAndDeduplicates(t *testing.T) {
	edges := map[int][]int{10: {20, 30, 20, 0}, 20: {80, 70}, 30: {70}, 80: {}, 99: {99}}
	got, err := rootBlockers(10, edges)
	if err != nil || !slices.Equal(got, []int{0, 70, 80}) {
		t.Fatalf("roots=%v, error=%v; want [0 70 80]", got, err)
	}
}

func TestPracticeRootBlockersUnblocked(t *testing.T) {
	for _, edges := range []map[int][]int{nil, {10: {}, 20: {20}}} {
		got, err := rootBlockers(10, edges)
		if err != nil || len(got) != 0 {
			t.Fatalf("roots=%v, error=%v; want empty", got, err)
		}
	}
}

func TestPracticeRootBlockersRejectsBadStartAndCycles(t *testing.T) {
	for _, start := range []int{0, -1} {
		if got, err := rootBlockers(start, nil); len(got) != 0 || !errors.Is(err, errPID) {
			t.Fatalf("start=%d roots=%v, error=%v; want errPID", start, got, err)
		}
	}
	for _, edges := range []map[int][]int{{10: {10}}, {10: {20, 30}, 30: {40}, 40: {30}}} {
		if got, err := rootBlockers(10, edges); len(got) != 0 || !errors.Is(err, errCycle) {
			t.Fatalf("roots=%v, error=%v; want errCycle without partial results", got, err)
		}
	}
}
