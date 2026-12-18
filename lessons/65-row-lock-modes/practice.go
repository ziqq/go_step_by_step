package main

import (
	"context"
	"database/sql"
	"errors"
)

var errChatNotFound = errors.New("chat not found in tenant")

func lockChatRevision(ctx context.Context, tx *sql.Tx, tenantID, chatID int) (int, error) {
	return 0, errors.New("TODO: lock the tenant's chat revision")
}
