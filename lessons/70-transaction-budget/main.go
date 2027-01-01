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

type timeoutObservation struct {
	code        string
	sameSession bool
}

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("set DATABASE_URL to a disposable PostgreSQL 17 database")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal("invalid PostgreSQL configuration")
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, limits := range [][2]string{{"1s", "200ms"}, {"200ms", "1s"}} {
		result, err := observeTimeout(ctx, db, limits[0], limits[1])
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("transaction=%s statement=%s: SQLSTATE %s, same session=%t\n",
			limits[0], limits[1], result.code, result.sameSession)
	}
}

// observeTimeout expects an otherwise unused pool limited to one connection.
func observeTimeout(ctx context.Context, db *sql.DB, transactionLimit, statementLimit string) (timeoutObservation, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return timeoutObservation{}, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	var pid int
	var transactionSetting, statementSetting string
	err = tx.QueryRowContext(ctx, `
SELECT pg_backend_pid(),
       set_config('transaction_timeout', $1, true),
       set_config('statement_timeout', $2, true)
`, transactionLimit, statementLimit).Scan(&pid, &transactionSetting, &statementSetting)
	if err != nil {
		return timeoutObservation{}, fmt.Errorf("set local timeouts: %w", err)
	}

	_, err = tx.ExecContext(ctx, "SELECT pg_sleep(2)")
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return timeoutObservation{}, fmt.Errorf("expected a PostgreSQL timeout, got %v", err)
	}
	rollbackErr := tx.Rollback()
	if rollbackErr != nil && pgErr.Code != "25P04" {
		return timeoutObservation{}, fmt.Errorf("roll back canceled statement: %w", rollbackErr)
	}

	var currentPID int
	if err := db.QueryRowContext(ctx, "SELECT pg_backend_pid()").Scan(&currentPID); err != nil {
		return timeoutObservation{}, fmt.Errorf("query pool after timeout: %w", err)
	}
	return timeoutObservation{code: pgErr.Code, sameSession: currentPID == pid}, nil
}
