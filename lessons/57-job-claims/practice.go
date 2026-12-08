package main

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

var errClaimLost = errors.New("job claim no longer owns delivery")

func acknowledgeJob(ctx context.Context, db *sql.DB, now time.Time, id, attempt int64) error {
	return errors.New("TODO: acknowledge delivery for the current unexpired claim")
}
