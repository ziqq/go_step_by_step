package main

import "errors"

var errCycle = errors.New("cycle reachable in blocker graph")

func rootBlockers(start int, edges map[int][]int) ([]int, error) {
	return nil, errors.New("TODO: find terminal blockers reachable from the starting PID")
}
