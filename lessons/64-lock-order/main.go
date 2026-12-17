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

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := demonstrate(ctx, db); err != nil {
		log.Fatal(err)
	}
	fmt.Println("opposite order: one 40P01 and one commit")
	fmt.Println("shared order: two commits")
}

func demonstrate(ctx context.Context, db *sql.DB) error {
	opposite, err := runPair(ctx, db, [2]int32{1, 2}, [2]int32{2, 1})
	if err != nil {
		return fmt.Errorf("set up opposite order: %w", err)
	}
	a, b := opposite[0], opposite[1]
	if !((isDeadlock(a) && b == nil) || (a == nil && isDeadlock(b))) {
		return fmt.Errorf("expected one deadlock and one commit: first=%v, second=%v", a, b)
	}

	shared, err := runPair(ctx, db, [2]int32{1, 2}, [2]int32{1, 2})
	if err != nil {
		return fmt.Errorf("set up shared order: %w", err)
	}
	if err := errors.Join(shared[:]...); err != nil {
		return fmt.Errorf("shared order: %w", err)
	}
	return nil
}

func runPair(ctx context.Context, db *sql.DB, first, second [2]int32) ([2]error, error) {
	left, err := db.BeginTx(ctx, nil)
	if err != nil {
		return [2]error{}, err
	}
	defer left.Rollback()

	right, err := db.BeginTx(ctx, nil)
	if err != nil {
		return [2]error{}, err
	}
	defer right.Rollback()

	if err := lockResource(ctx, left, first[0]); err != nil {
		return [2]error{}, err
	}

	rightKeys := second[:]
	// When first keys differ, make both transactions own a lock
	// before either asks for its second lock.
	if first[0] != second[0] {
		if err := lockResource(ctx, right, second[0]); err != nil {
			return [2]error{}, err
		}
		rightKeys = second[1:]
	}

	leftResult := make(chan error, 1)
	go func() {
		leftResult <- lockAndCommit(ctx, left, first[1:])
	}()
	rightErr := lockAndCommit(ctx, right, rightKeys)
	return [2]error{<-leftResult, rightErr}, nil
}

func lockAndCommit(ctx context.Context, tx *sql.Tx, keys []int32) error {
	defer tx.Rollback()
	for _, key := range keys {
		if err := lockResource(ctx, tx, key); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func lockResource(ctx context.Context, tx *sql.Tx, key int32) error {
	_, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(64001, $1::int)`, key)
	return err
}

func isDeadlock(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "40P01"
}
