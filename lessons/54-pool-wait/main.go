// Package main bounds database pool waiting with the caller's context.
package main

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed schema.sql
var schemaSQL string

var (
	errInvalid  = errors.New("positive scope and message IDs required")
	errDatabase = errors.New("database required")
	errNotFound = errors.New("message not found")
)

type messageKey struct{ TenantID, ConversationID, MessageID int64 }
type store struct{ db *sql.DB }

// ReadBody requires an already authorized scope. It is not a membership check.
// The context covers both waiting for a pool connection and executing SQL.
func (s store) ReadBody(ctx context.Context, key messageKey) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if key.TenantID <= 0 || key.ConversationID <= 0 || key.MessageID <= 0 {
		return "", errInvalid
	}
	if s.db == nil {
		return "", errDatabase
	}
	var body string
	err := s.db.QueryRowContext(ctx, `SELECT body FROM lesson54_messages
		WHERE tenant_id=$1 AND conversation_id=$2 AND id=$3`,
		key.TenantID, key.ConversationID, key.MessageID).Scan(&body)
	if errors.Is(err, sql.ErrNoRows) {
		return "", errNotFound
	}
	if err != nil {
		return "", fmt.Errorf("read message: %w", err)
	}
	return body, nil
}

func run(ctx context.Context, databaseURL string, out io.Writer) error {
	if strings.TrimSpace(databaseURL) == "" {
		return errDatabase
	}
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	// One connection makes saturation easy to demonstrate; it is not a sizing recommendation.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO lesson54_messages VALUES (1, 9, 7, 'hello')
		ON CONFLICT (tenant_id, conversation_id, id) DO NOTHING`); err != nil {
		return err
	}
	held, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer held.Close()
	waitCtx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	key := messageKey{1, 9, 7}
	body, waitErr := (store{db}).ReadBody(waitCtx, key)
	if !errors.Is(waitErr, context.DeadlineExceeded) || body != "" {
		return fmt.Errorf("expected pool deadline, got %v", waitErr)
	}
	if err := held.Close(); err != nil {
		return err
	}
	body, err = (store{db}).ReadBody(ctx, key)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, "pool wait deadline recognized:", errors.Is(waitErr, context.DeadlineExceeded))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, "read after release:", body)
	return err
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := run(ctx, os.Getenv("DATABASE_URL"), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "lesson demo failed; check disposable database configuration")
		os.Exit(1)
	}
}
