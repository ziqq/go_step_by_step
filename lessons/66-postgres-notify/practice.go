package main

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

const practiceWakeChannel = "lesson66_chat_wake"

var errInvalidWakeScope = errors.New("tenant and chat IDs must be positive")

func publishChatWake(ctx context.Context, tx pgx.Tx, tenantID, chatID int64) error {
	return errors.New("TODO: enqueue a chat wake-up in the caller's transaction")
}
