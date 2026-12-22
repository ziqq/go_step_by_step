package main

import (
	"context"
	"database/sql"
	"errors"
)

var errInvalidStatementBudget = errors.New("statement budget must be between 1 and 5000 milliseconds")

func withStatementBudget(ctx context.Context, db *sql.DB, millis int, work func(context.Context, *sql.Tx) error) error {
	return errors.New("TODO: apply a transaction-local statement budget")
}
