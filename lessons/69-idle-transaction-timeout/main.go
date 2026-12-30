package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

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
	db.SetMaxOpenConns(2)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := observeIdleTimeout(ctx, db); err != nil {
		log.Fatal(err)
	}
	fmt.Println("idle transaction: PostgreSQL closed the session")
	fmt.Println("commit: failed")
	fmt.Println("pool: SELECT 1 succeeded on another backend")
}

func observeIdleTimeout(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	var pid int
	var setting string
	err = tx.QueryRowContext(ctx, `
SELECT pg_backend_pid(),
       set_config('idle_in_transaction_session_timeout', '250ms', true)
`).Scan(&pid, &setting)
	if err != nil {
		return fmt.Errorf("set transaction-local idle timeout: %w", err)
	}

	// Keep the transaction idle. Query through the pool on another connection.
	if err := waitForSessionExit(ctx, db, pid); err != nil {
		return err
	}
	if err := tx.Commit(); err == nil {
		return errors.New("commit unexpectedly succeeded after the session closed")
	}

	var currentPID, one int
	if err := db.QueryRowContext(ctx, "SELECT pg_backend_pid(), 1").Scan(&currentPID, &one); err != nil {
		return fmt.Errorf("query the pool after idle timeout: %w", err)
	}
	if one != 1 || currentPID == pid {
		return fmt.Errorf("expected SELECT 1 on a different backend, got %d on PID %d", one, currentPID)
	}
	return nil
}

func waitForSessionExit(ctx context.Context, db *sql.DB, pid int) error {
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()

	for {
		var exists bool
		err := db.QueryRowContext(ctx, `
SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE pid = $1)
`, pid).Scan(&exists)
		if err != nil {
			return fmt.Errorf("observe transaction session %d: %w", pid, err)
		}
		if !exists {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for transaction session %d to exit: %w", pid, ctx.Err())
		case <-ticker.C:
		}
	}
}
