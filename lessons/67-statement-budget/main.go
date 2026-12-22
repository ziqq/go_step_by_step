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
	if err := demonstrate(ctx, db); err != nil {
		log.Fatal(err)
	}
	fmt.Println("slow statement: SQLSTATE 57014")
	fmt.Println("same connection: timeout restored and SELECT 1 succeeded")
}

func demonstrate(ctx context.Context, db *sql.DB) error {
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("get connection: %w", err)
	}
	defer conn.Close()

	var before string
	if err := conn.QueryRowContext(ctx, `SHOW statement_timeout`).Scan(&before); err != nil {
		return err
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `SET LOCAL statement_timeout = '75ms'`); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `SELECT pg_sleep(1)`)
	if !isQueryCanceled(err) {
		return fmt.Errorf("expected PostgreSQL cancellation, got %v", err)
	}
	if err := tx.Rollback(); err != nil {
		return fmt.Errorf("roll back canceled statement: %w", err)
	}

	var after string
	var one int
	if err := conn.QueryRowContext(ctx, `SELECT current_setting('statement_timeout'), 1`).Scan(&after, &one); err != nil {
		return fmt.Errorf("reuse connection: %w", err)
	}
	if before != after || one != 1 {
		return fmt.Errorf("expected restored timeout %q and 1, got %q and %d", before, after, one)
	}
	return nil
}

func isQueryCanceled(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "57014"
}
