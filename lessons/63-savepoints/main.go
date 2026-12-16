package main

import (
	"context"
	"database/sql"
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

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	kept, err := demonstrate(ctx, db)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("kept before commit: %s\n", kept)
}

func demonstrate(ctx context.Context, db *sql.DB) (string, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Each command runs on the connection reserved for this transaction.
	steps := []struct {
		name string
		sql  string
	}{
		{"create fixture", `CREATE TEMP TABLE lesson63_events (
			id int PRIMARY KEY, event text NOT NULL
		) ON COMMIT DROP`},
		{"record message", `INSERT INTO lesson63_events VALUES (1, 'message')`},
		{"mark preview start", `SAVEPOINT preview`},
		{"record preview", `INSERT INTO lesson63_events VALUES (2, 'preview')`},
		{"discard preview", `ROLLBACK TO SAVEPOINT preview`},
		{"release preview savepoint", `RELEASE SAVEPOINT preview`},
		{"record outbox event", `INSERT INTO lesson63_events VALUES (3, 'outbox')`},
	}
	for _, step := range steps {
		if _, err := tx.ExecContext(ctx, step.sql); err != nil {
			return "", fmt.Errorf("%s: %w", step.name, err)
		}
	}

	var kept string
	if err := tx.QueryRowContext(ctx,
		`SELECT string_agg(event, ', ' ORDER BY id) FROM lesson63_events`).Scan(&kept); err != nil {
		return "", fmt.Errorf("read surviving rows: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit transaction: %w", err)
	}
	return kept, nil
}
