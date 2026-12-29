package main

import (
	"errors"
	"time"
)

var errInvalidIdleAge = errors.New("minimum idle age must be positive")

func staleIdlePIDs(samples []activitySample, now time.Time, minIdle time.Duration) ([]int, error) {
	return nil, errors.New("TODO: report stale idle transactions")
}
