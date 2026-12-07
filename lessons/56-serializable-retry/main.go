package main

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed schema.sql
var schemaSQL string

var errAttemptLimit = errors.New("attempt limit must be between 1 and 5")

func retrySerialization(ctx context.Context, maxAttempts int, attempt func() (int64, error)) (int64, error) {
	if maxAttempts < 1 || maxAttempts > 5 {
		return 0, errAttemptLimit
	}
	for n := 1; ; n++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		value, err := attempt()
		if err == nil {
			return value, nil
		}
		var pgErr *pgconn.PgError
		if n == maxAttempts || !errors.As(err, &pgErr) || pgErr.Code != "40001" {
			return 0, err
		}
	}
}

// serializable runs work once per transaction. Work must be safe to repeat and
// must leave commit and rollback to this function.
func serializable(ctx context.Context, db *sql.DB, maxAttempts int, work func(*sql.Tx) (int64, error)) (int64, error) {
	return retrySerialization(ctx, maxAttempts, func() (int64, error) {
		tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
		if err != nil {
			return 0, fmt.Errorf("begin: %w", err)
		}
		defer tx.Rollback()

		value, err := work(tx)
		if err != nil {
			return 0, fmt.Errorf("work: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return 0, fmt.Errorf("commit: %w", err)
		}
		return value, nil
	})
}

func readRevision(ctx context.Context, tx *sql.Tx, id int64) (int64, error) {
	var revision int64
	err := tx.QueryRowContext(ctx, "SELECT revision FROM lesson56_conversations WHERE id = $1", id).Scan(&revision)
	return revision, err
}

func writeRevision(ctx context.Context, tx *sql.Tx, id, revision int64) (int64, error) {
	var saved int64
	err := tx.QueryRowContext(ctx,
		"UPDATE lesson56_conversations SET revision = $2 WHERE id = $1 RETURNING revision",
		id, revision).Scan(&saved)
	return saved, err
}

func run(ctx context.Context, dsn string) (int64, error) {
	if dsn == "" {
		return 0, errors.New("DATABASE_URL is required")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return 0, err
	}
	defer db.Close()
	if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
		return 0, err
	}

	return serializable(ctx, db, 3, func(tx *sql.Tx) (int64, error) {
		current, err := readRevision(ctx, tx, 1)
		if err != nil {
			return 0, err
		}
		return writeRevision(ctx, tx, 1, current+1)
	})
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	revision, err := run(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "demo failed; check the disposable database and DATABASE_URL")
		os.Exit(1)
	}
	fmt.Printf("committed revision: %d\n", revision)
}
