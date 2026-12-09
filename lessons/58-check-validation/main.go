package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

const createJobs = `
	CREATE TEMP TABLE lesson58_jobs (
		id bigint PRIMARY KEY,
		status text NOT NULL
	)
`

const addStatusCheck = `
	ALTER TABLE pg_temp.lesson58_jobs ADD CONSTRAINT lesson58_status_check
	CHECK (status IN ('pending', 'processing', 'delivered')) NOT VALID
`

const validateStatusCheck = `
	ALTER TABLE pg_temp.lesson58_jobs VALIDATE CONSTRAINT lesson58_status_check
`

func isStatusViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23514" && pgErr.ConstraintName == "lesson58_status_check"
}

func run(ctx context.Context, dsn string) error {
	if dsn == "" {
		return errors.New("DATABASE_URL is required")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	// The temporary table belongs to this connection across auto-committed statements.
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	for _, query := range []string{
		createJobs,
		"INSERT INTO pg_temp.lesson58_jobs VALUES (1, 'queued')",
		addStatusCheck,
	} {
		if _, err := conn.ExecContext(ctx, query); err != nil {
			return err
		}
	}
	_, err = conn.ExecContext(ctx, "INSERT INTO pg_temp.lesson58_jobs VALUES (2, 'queued')")
	if !isStatusViolation(err) {
		return fmt.Errorf("expected a status violation on insert, got %v", err)
	}
	fmt.Println("legacy status rejected on insert")

	_, err = conn.ExecContext(ctx, validateStatusCheck)
	if !isStatusViolation(err) {
		return fmt.Errorf("expected a status violation during validation, got %v", err)
	}
	fmt.Println("validation blocked by an old row")

	if _, err := conn.ExecContext(ctx, "UPDATE pg_temp.lesson58_jobs SET status = 'pending' WHERE id = 1 AND status = 'queued'"); err != nil {
		return err
	}
	if _, err := conn.ExecContext(ctx, validateStatusCheck); err != nil {
		return err
	}
	fmt.Println("constraint validated")
	return nil
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := run(ctx, os.Getenv("DATABASE_URL")); err != nil {
		fmt.Fprintln(os.Stderr, "demo failed; check the disposable database and DATABASE_URL")
		os.Exit(1)
	}
}
