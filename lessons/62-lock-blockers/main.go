package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var errPID = errors.New("waiting session PID must be positive")

type waitSample struct {
	eventType string
	blockers  []int
}

func inspectWait(ctx context.Context, db *sql.DB, pid int) (waitSample, error) {
	if pid <= 0 {
		return waitSample{}, errPID
	}
	var eventType sql.NullString
	var raw []byte
	err := db.QueryRowContext(ctx, `
		SELECT wait_event_type, array_to_json(pg_blocking_pids(pid))
		FROM pg_stat_activity
		WHERE pid = $1 AND datname = current_database()
	`, pid).Scan(&eventType, &raw)
	if err != nil {
		return waitSample{}, err
	}
	var blockers []int
	if err := json.Unmarshal(raw, &blockers); err != nil {
		return waitSample{}, err
	}
	return waitSample{eventType: eventType.String, blockers: blockers}, nil
}

func waitForBlocker(ctx context.Context, db *sql.DB, waiterPID, holderPID int) (waitSample, error) {
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	for {
		sample, err := inspectWait(ctx, db, waiterPID)
		if err != nil {
			return waitSample{}, err
		}
		if sample.eventType == "Lock" && slices.Contains(sample.blockers, holderPID) {
			return sample, nil
		}
		select {
		case <-ctx.Done():
			return waitSample{}, ctx.Err()
		case <-ticker.C:
		}
	}
}

func demonstrate(ctx context.Context, db *sql.DB) (waitSample, waitSample, error) {
	holder, err := db.Conn(ctx)
	if err != nil {
		return waitSample{}, waitSample{}, err
	}
	defer holder.Close()
	waiter, err := db.Conn(ctx)
	if err != nil {
		return waitSample{}, waitSample{}, err
	}
	defer waiter.Close()
	var holderPID, waiterPID int
	if err := holder.QueryRowContext(ctx, "SELECT pg_backend_pid()").Scan(&holderPID); err != nil {
		return waitSample{}, waitSample{}, err
	}
	if err := waiter.QueryRowContext(ctx, "SELECT pg_backend_pid()").Scan(&waiterPID); err != nil {
		return waitSample{}, waitSample{}, err
	}

	tx, err := holder.BeginTx(ctx, nil)
	if err != nil {
		return waitSample{}, waitSample{}, err
	}
	defer tx.Rollback()
	const lock = "SELECT pg_advisory_xact_lock(62, $1)"
	if _, err := tx.ExecContext(ctx, lock, holderPID); err != nil {
		return waitSample{}, waitSample{}, err
	}

	waitCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	var waiterErr error
	go func() {
		defer close(done)
		_, waiterErr = waiter.ExecContext(waitCtx, lock, holderPID)
	}()
	defer func() {
		cancel()
		<-done
	}()

	during, err := waitForBlocker(ctx, db, waiterPID, holderPID)
	if err != nil {
		return waitSample{}, waitSample{}, err
	}
	if err := tx.Commit(); err != nil {
		return waitSample{}, waitSample{}, err
	}
	select {
	case <-ctx.Done():
		return waitSample{}, waitSample{}, ctx.Err()
	case <-done:
		if waiterErr != nil {
			return waitSample{}, waitSample{}, waiterErr
		}
	}
	after, err := inspectWait(ctx, db, waiterPID)
	return during, after, err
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

	during, after, err := demonstrate(ctx, db)
	if err != nil {
		return err
	}
	fmt.Printf("during: wait=%s, blockers=%d\n", during.eventType, len(during.blockers))
	fmt.Printf("after commit: blockers=%d\n", len(after.blockers))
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
