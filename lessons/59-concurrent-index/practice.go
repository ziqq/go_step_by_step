package main

import (
	"context"
	"database/sql"
	"errors"
)

var errDuplicateLimit = errors.New("duplicate key limit must be between 1 and 10")

type duplicateKey struct {
	Key   string
	Count int64
}

func duplicateKeys(ctx context.Context, db *sql.DB, schema string, limit int) ([]duplicateKey, error) {
	return nil, errors.New("TODO: report a bounded list of duplicate event keys")
}
