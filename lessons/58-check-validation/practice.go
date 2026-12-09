package main

import (
	"context"
	"database/sql"
	"errors"
)

var errBatchLimit = errors.New("batch limit must be between 1 and 10")

func backfillBatch(ctx context.Context, conn *sql.Conn, limit int) ([]int64, error) {
	return nil, errors.New("TODO: repair a bounded batch of legacy statuses")
}
