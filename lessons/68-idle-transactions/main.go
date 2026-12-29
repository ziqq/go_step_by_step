package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type activitySample struct {
	pid         int
	state       string
	xactStart   sql.NullTime
	stateChange sql.NullTime
}

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("set DATABASE_URL to a disposable PostgreSQL database")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal("invalid PostgreSQL configuration")
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	samples, err := observeTransaction(ctx, db)
	if err != nil {
		log.Fatal(err)
	}
	for _, sample := range samples {
		fmt.Println(sample.state)
	}
}

func observeTransaction(ctx context.Context, db *sql.DB) ([]activitySample, error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, fmt.Errorf("get transaction connection: %w", err)
	}
	defer conn.Close()

	var pid int
	if err := conn.QueryRowContext(ctx, "SELECT pg_backend_pid()").Scan(&pid); err != nil {
		return nil, fmt.Errorf("read transaction backend PID: %w", err)
	}
	tx, err := conn.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, fmt.Errorf("begin read-only transaction: %w", err)
	}
	defer tx.Rollback()

	var one int
	if err := tx.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil {
		return nil, fmt.Errorf("run first statement: %w", err)
	}
	// conn is checked out, so db runs this query on a different session.
	open, err := readActivity(ctx, db, pid)
	if err != nil {
		return nil, err
	}

	_, err = tx.ExecContext(ctx, "SELECT 1 / $1::int", 0)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "22012" {
		return nil, fmt.Errorf("expected division by zero, got %v", err)
	}
	aborted, err := readActivity(ctx, db, pid)
	if err != nil {
		return nil, err
	}

	if err := tx.Rollback(); err != nil {
		return nil, fmt.Errorf("roll back failed transaction: %w", err)
	}
	idle, err := readActivity(ctx, db, pid)
	if err != nil {
		return nil, err
	}
	return []activitySample{open, aborted, idle}, nil
}

func readActivity(ctx context.Context, db *sql.DB, pid int) (activitySample, error) {
	var sample activitySample
	err := db.QueryRowContext(ctx, `
SELECT pid, state, xact_start, state_change
FROM pg_stat_activity
WHERE pid = $1 AND datname = current_database()
`, pid).Scan(&sample.pid, &sample.state, &sample.xactStart, &sample.stateChange)
	if err != nil {
		return activitySample{}, fmt.Errorf("observe backend %d: %w", pid, err)
	}
	return sample, nil
}
