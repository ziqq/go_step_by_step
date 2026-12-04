package main

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestCompareWaits(t *testing.T) {
	stats := func(count int64, duration time.Duration) sql.DBStats {
		return sql.DBStats{WaitCount: count, WaitDuration: duration}
	}
	ms := time.Millisecond
	for _, tc := range []struct {
		name          string
		before, after sql.DBStats
		want          waitDelta
		err           error
	}{
		{"ordinary interval", stats(8, 240*ms), stats(11, 360*ms), waitDelta{3, 120 * ms}, nil},
		{"no change", stats(4, ms), stats(4, ms), waitDelta{}, nil},
		{"wait starts at the boundary", stats(4, ms), stats(5, ms), waitDelta{Starts: 1}, nil},
		{"earlier wait finishes", stats(5, ms), stats(5, 2*ms), waitDelta{Blocked: ms}, nil},
		{"count decreases", stats(5, ms), stats(4, 2*ms), waitDelta{}, errDiscontinuity},
		{"duration decreases", stats(5, 2*ms), stats(6, ms), waitDelta{}, errDiscontinuity},
		{"invalid earlier count", stats(-1, 0), stats(0, 0), waitDelta{}, errInvalidCounters},
		{"invalid later duration", stats(0, 0), stats(0, -ms), waitDelta{}, errInvalidCounters},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := compareWaits(tc.before, tc.after)
			if got != tc.want || !errors.Is(err, tc.err) {
				t.Fatalf("got %+v, %v; want %+v, %v", got, err, tc.want, tc.err)
			}
		})
	}
}

func TestPostgresCanceledWaitAppearsInStats(t *testing.T) {
	dsn := os.Getenv("POSTGRES_TEST_URL")
	if dsn == "" {
		t.Skip("set POSTGRES_TEST_URL to a disposable PostgreSQL database")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal("invalid PostgreSQL test configuration")
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	held, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	before := db.Stats()

	// Observe the wait before canceling. No sleep guesses when it starts.
	waitCtx, stop := context.WithCancel(ctx)
	finished := make(chan error, 1)
	joined := false
	go func() {
		conn, err := db.Conn(waitCtx)
		if conn != nil {
			_ = conn.Close()
		}
		finished <- err
	}()
	defer func() {
		stop()
		// If we exited before reading the result, join the waiter here.
		if !joined {
			<-finished
		}
	}()

	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
	for db.Stats().WaitCount == before.WaitCount {
		select {
		case <-ctx.Done():
			t.Fatal("connection wait did not start")
		case <-tick.C:
		}
	}
	stop()
	err = <-finished
	joined = true
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("acquisition error = %v; want context.Canceled", err)
	}

	if err := held.Close(); err != nil {
		t.Fatal(err)
	}
	if err := db.PingContext(ctx); err != nil {
		t.Fatal(err)
	}
	after := db.Stats()
	delta, err := compareWaits(before, after)
	if err != nil || delta.Starts != 1 || delta.Blocked <= 0 ||
		before.InUse != 1 || after.InUse != 0 {
		t.Fatalf("before=%+v after=%+v delta=%+v error=%v", before, after, delta, err)
	}
}
