package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const historyIndex = "lesson60_history_conversation_event_idx"

const explainPage = `
	EXPLAIN (ANALYZE, BUFFERS, TIMING OFF, FORMAT JSON)
	SELECT event_id FROM pg_temp.lesson60_history
	WHERE conversation_id = $1
	ORDER BY event_id DESC
	LIMIT 10
`

type planNode struct {
	NodeType        string     `json:"Node Type"`
	IndexName       string     `json:"Index Name"`
	ActualRows      int64      `json:"Actual Rows"`
	LocalHitBlocks  int64      `json:"Local Hit Blocks"`
	LocalReadBlocks int64      `json:"Local Read Blocks"`
	Plans           []planNode `json:"Plans"`
}

var errMissingPlan = errors.New("expected one EXPLAIN document with a root node")

func decodePlan(data []byte) (planNode, error) {
	var documents []struct {
		Plan planNode
	}
	if err := json.Unmarshal(data, &documents); err != nil {
		return planNode{}, err
	}
	if len(documents) != 1 || documents[0].Plan.NodeType == "" {
		return planNode{}, errMissingPlan
	}
	return documents[0].Plan, nil
}

func explainHistory(ctx context.Context, conn *sql.Conn, conversationID int64) (planNode, error) {
	var data []byte
	if err := conn.QueryRowContext(ctx, explainPage, conversationID).Scan(&data); err != nil {
		return planNode{}, err
	}
	return decodePlan(data)
}

func prepareHistory(ctx context.Context, conn *sql.Conn) error {
	for _, query := range []string{
		"CREATE TEMP TABLE lesson60_history (conversation_id bigint NOT NULL, event_id bigint NOT NULL)",
		`INSERT INTO pg_temp.lesson60_history
		 SELECT n % 1000 + 1, n FROM generate_series(1, 30000) AS series(n)`,
		"ANALYZE pg_temp.lesson60_history",
	} {
		if _, err := conn.ExecContext(ctx, query); err != nil {
			return err
		}
	}
	return nil
}

func addHistoryIndex(ctx context.Context, conn *sql.Conn) error {
	_, err := conn.ExecContext(ctx, "CREATE INDEX "+historyIndex+
		" ON pg_temp.lesson60_history (conversation_id, event_id DESC)")
	return err
}

func printPlan(label string, root planNode) {
	fmt.Printf("%s: %s; rows=%d; local buffers hit=%d read=%d\n",
		label, root.NodeType, root.ActualRows, root.LocalHitBlocks, root.LocalReadBlocks)
	for _, child := range root.Plans {
		if child.IndexName != "" {
			fmt.Printf("  %s using %s\n", child.NodeType, child.IndexName)
		} else {
			fmt.Printf("  %s\n", child.NodeType)
		}
	}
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

	if err := prepareHistory(ctx, conn); err != nil {
		return err
	}
	before, err := explainHistory(ctx, conn, 7)
	if err != nil {
		return err
	}
	if err := addHistoryIndex(ctx, conn); err != nil {
		return err
	}
	after, err := explainHistory(ctx, conn, 7)
	if err != nil {
		return err
	}
	printPlan("before", before)
	printPlan("after", after)
	return nil
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := run(ctx, os.Getenv("DATABASE_URL")); err != nil {
		fmt.Fprintln(os.Stderr, "demo failed; check the disposable database and DATABASE_URL")
		os.Exit(1)
	}
}
