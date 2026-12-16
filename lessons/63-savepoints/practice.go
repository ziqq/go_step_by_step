package main

import (
	"context"
	"database/sql"
	"errors"
)

func insertOptionalLabel(ctx context.Context, tx *sql.Tx, id int, label string) (bool, error) {
	return false, errors.New("TODO: handle the optional label insert within a savepoint")
}
