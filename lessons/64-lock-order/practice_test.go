//go:build practice

package main

import (
	"errors"
	"math"
	"slices"
	"testing"
)

func TestPracticeOrdersUniqueIDs(t *testing.T) {
	for _, ids := range [][]int32{{3, 1, 3, math.MaxInt32, 2}, {2, math.MaxInt32, 1, 3, 2}} {
		original := slices.Clone(ids)
		got, err := orderedLockIDs(ids)
		if err != nil || !slices.Equal(got, []int32{1, 2, 3, math.MaxInt32}) {
			t.Fatalf("orderedLockIDs(%v) = %v, %v; want [1 2 3 %d]", original, got, err, math.MaxInt32)
		}
		if !slices.Equal(ids, original) {
			t.Fatalf("input changed from %v to %v", original, ids)
		}
	}
}

func TestPracticeResultOwnsItsStorage(t *testing.T) {
	ids := []int32{1, 2}
	got, err := orderedLockIDs(ids)
	if err != nil || !slices.Equal(got, ids) {
		t.Fatalf("got %v, %v; want [1 2]", got, err)
	}
	got[0] = 9
	if ids[0] != 1 {
		t.Fatal("changing the result changed the input")
	}
}

func TestPracticeHandlesEmptyAndInvalidIDs(t *testing.T) {
	for _, ids := range [][]int32{nil, {}} {
		if got, err := orderedLockIDs(ids); len(got) != 0 || err != nil {
			t.Errorf("empty input: got %v, %v; want empty result and nil error", got, err)
		}
	}
	for _, ids := range [][]int32{{2, 1, 0}, {-1, 2}} {
		original := slices.Clone(ids)
		got, err := orderedLockIDs(ids)
		if len(got) != 0 || !errors.Is(err, errInvalidLockID) {
			t.Errorf("orderedLockIDs(%v) = %v, %v; want no IDs and errInvalidLockID", original, got, err)
		}
		if !slices.Equal(ids, original) {
			t.Errorf("input changed from %v to %v", original, ids)
		}
	}
}
