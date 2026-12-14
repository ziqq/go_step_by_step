package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const pendingIndex = "lesson61_jobs_pending_idx"

const prepareByStatus = `
	PREPARE lesson61_by_status (text, bigint) AS
	SELECT id FROM pg_temp.lesson61_jobs WHERE status = $1 AND id > $2
	ORDER BY id LIMIT 5
`

const preparePending = `
	PREPARE lesson61_pending (bigint) AS
	SELECT id FROM pg_temp.lesson61_jobs WHERE status = 'pending' AND id > $1
	ORDER BY id LIMIT 5
`

type planSample struct {
	rows      int
	nodeType  string
	indexName string
}

func prepareJobs(ctx context.Context, conn *sql.Conn) error {
	for _, statement := range []string{
		"CREATE TEMP TABLE lesson61_jobs (id bigint NOT NULL, status text NOT NULL)",
		`INSERT INTO pg_temp.lesson61_jobs
		 SELECT n, CASE WHEN n % 100 = 0 THEN 'pending' ELSE 'sent' END
		 FROM generate_series(1, 20000) AS series(n)`,
		"CREATE INDEX " + pendingIndex + " ON pg_temp.lesson61_jobs (id) WHERE status = 'pending'",
		"ANALYZE pg_temp.lesson61_jobs",
		prepareByStatus,
		preparePending,
	} {
		if _, err := conn.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}

func explain(ctx context.Context, conn *sql.Conn, mode, execute string) (planSample, error) {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return planSample{}, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "SELECT set_config('plan_cache_mode', $1, true)", mode); err != nil {
		return planSample{}, err
	}

	// execute contains only the fixed SQL examples below.
	var data []byte
	err = tx.QueryRowContext(ctx, "EXPLAIN (ANALYZE, TIMING OFF, FORMAT JSON) "+execute).Scan(&data)
	if err != nil {
		return planSample{}, err
	}
	var documents []struct {
		Plan struct {
			ActualRows int `json:"Actual Rows"`
			Plans      []struct {
				NodeType  string `json:"Node Type"`
				IndexName string `json:"Index Name"`
			}
		}
	}
	if err := json.Unmarshal(data, &documents); err != nil {
		return planSample{}, err
	}
	if len(documents) != 1 || len(documents[0].Plan.Plans) != 1 {
		return planSample{}, errors.New("expected a Limit with one child in the fixture plan")
	}
	plan := documents[0].Plan
	child := plan.Plans[0]
	if err := tx.Commit(); err != nil {
		return planSample{}, err
	}
	return planSample{rows: plan.ActualRows, nodeType: child.NodeType, indexName: child.IndexName}, nil
}

func comparePlans(ctx context.Context, conn *sql.Conn, out io.Writer) error {
	for _, item := range []struct {
		label   string
		mode    string
		execute string
	}{
		{"custom, status parameter", "force_custom_plan", "EXECUTE lesson61_by_status('pending', 0)"},
		{"generic, status parameter", "force_generic_plan", "EXECUTE lesson61_by_status('pending', 0)"},
		{"generic, fixed status", "force_generic_plan", "EXECUTE lesson61_pending(0)"},
	} {
		sample, err := explain(ctx, conn, item.mode, item.execute)
		if err != nil {
			return fmt.Errorf("%s: %w", item.label, err)
		}
		fmt.Fprintf(out, "%s: %s, rows=%d", item.label, sample.nodeType, sample.rows)
		if sample.indexName != "" {
			fmt.Fprintf(out, ", index=%s", sample.indexName)
		}
		fmt.Fprintln(out)
	}
	return nil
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
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := prepareJobs(ctx, conn); err != nil {
		return err
	}
	return comparePlans(ctx, conn, os.Stdout)
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := run(ctx, os.Getenv("DATABASE_URL")); err != nil {
		fmt.Fprintln(os.Stderr, "demo failed; check the disposable database and DATABASE_URL")
		os.Exit(1)
	}
}
