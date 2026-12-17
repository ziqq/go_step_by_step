package main

import "errors"

var errInvalidLockID = errors.New("lock ID must be positive")

func orderedLockIDs(ids []int32) ([]int32, error) {
	return nil, errors.New("TODO: plan the batch of advisory locks")
}
