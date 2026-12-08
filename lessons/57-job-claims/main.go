package main

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed schema.sql
var schemaSQL string

var errBatchLimit = errors.New("batch limit must be between 1 and 10")

type jobClaim struct {
	ID         int64
	Attempt    int64
	LeaseUntil time.Time
}

// claimJobs returns only claims whose transaction committed.
func claimJobs(ctx context.Context, db *sql.DB, now time.Time, limit int) ([]jobClaim, error) {
	if limit < 1 || limit > 10 {
		return nil, errBatchLimit
	}
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	claims, err := claimBatch(ctx, tx, now, limit)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit claims: %w", err)
	}
	return claims, nil
}

func claimBatch(ctx context.Context, tx *sql.Tx, now time.Time, limit int) ([]jobClaim, error) {
	rows, err := tx.QueryContext(ctx, `
		WITH picked AS (
			SELECT id FROM lesson57_jobs
			WHERE delivered = false AND (lease_until IS NULL OR lease_until <= $1)
			ORDER BY id LIMIT $2 FOR UPDATE SKIP LOCKED
		), claimed AS (
			UPDATE lesson57_jobs AS job
			SET lease_until = $1::timestamptz + interval '1 minute', attempt = job.attempt + 1
			FROM picked WHERE job.id = picked.id
			RETURNING job.id, job.attempt, job.lease_until
		)
		SELECT id, attempt, lease_until FROM claimed ORDER BY id
	`, now, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	claims := make([]jobClaim, 0, limit)
	for rows.Next() {
		var claim jobClaim
		if err := rows.Scan(&claim.ID, &claim.Attempt, &claim.LeaseUntil); err != nil {
			return nil, err
		}
		claims = append(claims, claim)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return claims, nil
}

func run(ctx context.Context, dsn string) ([]jobClaim, error) {
	if dsn == "" {
		return nil, errors.New("DATABASE_URL is required")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
		return nil, err
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO lesson57_jobs (id) VALUES (1), (2), (3) ON CONFLICT DO NOTHING"); err != nil {
		return nil, err
	}
	return claimJobs(ctx, db, time.Now(), 2)
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	claims, err := run(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "demo failed; check the disposable database and DATABASE_URL")
		os.Exit(1)
	}
	fmt.Printf("claimed jobs: %d\n", len(claims))
	for _, claim := range claims {
		fmt.Printf("job %d, attempt %d\n", claim.ID, claim.Attempt)
	}
}
