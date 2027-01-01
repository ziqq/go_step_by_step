package main

import (
	"errors"
	"time"
)

var errInvalidBudget = errors.New("timeouts must be nonnegative whole milliseconds in PostgreSQL's integer range")

type timeoutPlan struct {
	transaction time.Duration
	statement   time.Duration
	idle        time.Duration
}

func effectiveTimeouts(requested timeoutPlan) (timeoutPlan, error) {
	return timeoutPlan{}, errors.New("TODO: validate and normalize the requested timeouts")
}
