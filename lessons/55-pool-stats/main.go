package main

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var (
	errInvalidCounters = errors.New("negative pool wait counter")
	errDiscontinuity   = errors.New("pool wait counter decreased")
)

type waitDelta struct {
	Starts  int64
	Blocked time.Duration
}

// compareWaits expects ordered snapshots from the same pool lifetime.
func compareWaits(before, after sql.DBStats) (waitDelta, error) {
	if before.WaitCount < 0 || after.WaitCount < 0 ||
		before.WaitDuration < 0 || after.WaitDuration < 0 {
		return waitDelta{}, errInvalidCounters
	}
	if after.WaitCount < before.WaitCount || after.WaitDuration < before.WaitDuration {
		return waitDelta{}, errDiscontinuity
	}
	return waitDelta{
		Starts:  after.WaitCount - before.WaitCount,
		Blocked: after.WaitDuration - before.WaitDuration,
	}, nil
}

func main() {
	// Fixed snapshots make the demo runnable without a database.
	before := sql.DBStats{
		WaitCount: 8, WaitDuration: 240 * time.Millisecond,
	}
	after := sql.DBStats{
		WaitCount: 11, WaitDuration: 360 * time.Millisecond,
		InUse: 4, MaxOpenConnections: 4,
	}
	delta, err := compareWaits(before, after)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("new waits: %d\nblocked time added: %s\nconnections in use now: %d/%d\n",
		delta.Starts, delta.Blocked, after.InUse, after.MaxOpenConnections)
}
