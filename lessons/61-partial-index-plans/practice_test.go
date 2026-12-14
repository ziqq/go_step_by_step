//go:build practice

package main

import (
	"context"
	"database/sql"
	"errors"
	"testing"
)

func TestPracticePreparedPlanCountsRejectsBlank(t *testing.T) {
	for _, name := range []string{"", " \t\n"} {
		got, err := preparedPlanCounts(context.Background(), nil, name)
		if got != (planCounts{}) || !errors.Is(err, errStatementName) {
			t.Fatalf("name=%q: counts=%+v, error=%v; want errStatementName", name, got, err)
		}
	}
}

func TestPracticePreparedPlanCountsTracksSession(t *testing.T) {
	ctx, db, conn := testSession(t)
	if err := prepareJobs(ctx, conn); err != nil {
		t.Fatal(err)
	}
	const name = "lesson61_by_status"
	requireCounts := func(want planCounts) {
		t.Helper()
		got, err := preparedPlanCounts(ctx, conn, name)
		if err != nil || got != want {
			t.Fatalf("counts=%+v, error=%v; want %+v", got, err, want)
		}
	}
	requireCounts(planCounts{})
	for _, mode := range []string{"force_custom_plan", "force_custom_plan", "force_generic_plan"} {
		if _, err := explain(ctx, conn, mode, "EXECUTE lesson61_by_status('pending', 0)"); err != nil {
			t.Fatal(err)
		}
	}
	requireCounts(planCounts{Generic: 1, Custom: 2})

	other, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	got, err := preparedPlanCounts(ctx, other, name)
	if got != (planCounts{}) || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("other session: counts=%+v, error=%v; want sql.ErrNoRows", got, err)
	}
}

func TestPracticePreparedPlanCountsPreservesErrors(t *testing.T) {
	ctx, _, conn := testSession(t)
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	got, err := preparedPlanCounts(canceled, conn, "lesson61_by_status")
	if got != (planCounts{}) || !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled: counts=%+v, error=%v; want context.Canceled", got, err)
	}
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	got, err = preparedPlanCounts(ctx, conn, "lesson61_by_status")
	if got != (planCounts{}) || !errors.Is(err, sql.ErrConnDone) {
		t.Fatalf("closed: counts=%+v, error=%v; want sql.ErrConnDone", got, err)
	}
}
