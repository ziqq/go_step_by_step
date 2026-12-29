//go:build practice

package main

import (
	"database/sql"
	"errors"
	"slices"
	"testing"
	"time"
)

func TestPracticeFiltersAndOrdersStaleIdlePIDs(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	changed := func(age time.Duration) sql.NullTime {
		return sql.NullTime{Time: now.Add(-age), Valid: true}
	}
	samples := []activitySample{
		{pid: 20, state: "idle in transaction", xactStart: changed(time.Hour), stateChange: changed(time.Minute)},
		{pid: 53, state: "idle in transaction (aborted)", stateChange: changed(5 * time.Minute)},
		{pid: 30, state: "idle in transaction", xactStart: changed(time.Hour), stateChange: changed(5 * time.Minute)},
		{pid: 80, state: "idle in transaction", xactStart: changed(time.Hour), stateChange: changed(20 * time.Minute)},
		{pid: 41, state: "idle", stateChange: changed(time.Hour)},
		{pid: 42, state: "active", stateChange: changed(time.Hour)},
		{pid: 43, state: "idle in transaction", xactStart: changed(time.Hour), stateChange: changed(-time.Minute)},
		{pid: 44, state: "idle in transaction (aborted)", stateChange: sql.NullTime{Time: now.Add(-time.Hour)}},
	}
	before := slices.Clone(samples)

	got, err := staleIdlePIDs(samples, now, 5*time.Minute)
	if !slices.Equal(samples, before) {
		t.Error("staleIdlePIDs changed its input")
	}
	if err != nil {
		t.Fatal(err)
	}
	want := []int{80, 30, 53}
	if !slices.Equal(got, want) {
		t.Errorf("staleIdlePIDs = %v, want %v", got, want)
	}
}

func TestPracticeRejectsNonPositiveIdleAge(t *testing.T) {
	for _, minIdle := range []time.Duration{0, -time.Second} {
		got, err := staleIdlePIDs(nil, time.Time{}, minIdle)
		if len(got) != 0 || !errors.Is(err, errInvalidIdleAge) {
			t.Errorf("threshold %v: got (%v, %v), want no PIDs and errInvalidIdleAge", minIdle, got, err)
		}
	}
}

func TestPracticeAcceptsEmptySnapshot(t *testing.T) {
	got, err := staleIdlePIDs(nil, time.Time{}, time.Second)
	if len(got) != 0 || err != nil {
		t.Errorf("empty snapshot: got (%v, %v), want no PIDs and no error", got, err)
	}
}
