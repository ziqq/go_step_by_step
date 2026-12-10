package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

const indexName = "jobs_event_key_idx"

func jobTable(schema string) string {
	return pgx.Identifier{schema, "jobs"}.Sanitize()
}

func createJobIndex(schema string) string {
	return "CREATE UNIQUE INDEX CONCURRENTLY " + indexName + " ON " + jobTable(schema) + " (event_key)"
}

func indexValid(ctx context.Context, db *sql.DB, schema string) (bool, error) {
	var valid bool
	name := pgx.Identifier{schema, indexName}.Sanitize()
	err := db.QueryRowContext(ctx, `
		SELECT indisvalid FROM pg_catalog.pg_index
		WHERE indexrelid = pg_catalog.to_regclass($1)
	`, name).Scan(&valid)
	return valid, err
}

func hasSQLState(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}

func createSchema(ctx context.Context, db *sql.DB) (string, error) {
	var schema string
	if err := db.QueryRowContext(ctx, "SELECT 'lesson59_' || replace(gen_random_uuid()::text, '-', '')").Scan(&schema); err != nil {
		return "", err
	}
	_, err := db.ExecContext(ctx, "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize())
	return schema, err
}

func dropSchema(db *sql.DB, schema string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := db.ExecContext(ctx, "DROP SCHEMA "+pgx.Identifier{schema}.Sanitize()+" CASCADE")
	return err
}

func demonstrate(ctx context.Context, db *sql.DB, schema string, out io.Writer) error {
	table := jobTable(schema)
	if _, err := db.ExecContext(ctx, "INSERT INTO "+table+" VALUES (1, 'message:1'), (2, 'message:1')"); err != nil {
		return err
	}

	if _, err := db.ExecContext(ctx, createJobIndex(schema)); !hasSQLState(err, "23505") {
		return fmt.Errorf("expected unique violation from duplicate fixture, got %v", err)
	}
	valid, err := indexValid(ctx, db, schema)
	if err != nil {
		return err
	}
	if valid {
		return errors.New("failed build unexpectedly left a valid index")
	}
	fmt.Fprintf(out, "after failed build: valid=%t\n", valid)

	// Only this demo owns the duplicate fixture and the failed index.
	if _, err := db.ExecContext(ctx, "DELETE FROM "+table+" WHERE id = 2"); err != nil {
		return err
	}
	index := pgx.Identifier{schema, indexName}.Sanitize()
	if _, err := db.ExecContext(ctx, "DROP INDEX CONCURRENTLY "+index); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, createJobIndex(schema)); err != nil {
		return err
	}
	valid, err = indexValid(ctx, db, schema)
	if err != nil {
		return err
	}
	if !valid {
		return errors.New("rebuilt index is invalid")
	}
	fmt.Fprintf(out, "after rebuild: valid=%t\n", valid)
	return nil
}

func run(ctx context.Context, dsn string) (err error) {
	if dsn == "" {
		return errors.New("DATABASE_URL is required")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	schema, err := createSchema(ctx, db)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, dropSchema(db, schema)) }()
	if _, err := db.ExecContext(ctx, "CREATE TABLE "+jobTable(schema)+" (id bigint PRIMARY KEY, event_key text NOT NULL)"); err != nil {
		return err
	}
	return demonstrate(ctx, db, schema, os.Stdout)
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := run(ctx, os.Getenv("DATABASE_URL")); err != nil {
		fmt.Fprintln(os.Stderr, "demo failed; check the disposable database and DATABASE_URL")
		os.Exit(1)
	}
}
