package main

import (
	"context"
	"crypto/rand"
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

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	schema, err := createFixture(ctx, db)
	if err != nil {
		log.Fatal(err)
	}
	runErr := demonstrate(ctx, db, schema)
	if err := errors.Join(runErr, dropFixture(db, schema)); err != nil {
		log.Fatal(err)
	}
	fmt.Println("FOR UPDATE: receipt insert blocked (55P03)")
	fmt.Println("FOR NO KEY UPDATE: receipt committed while lock held")
}

func demonstrate(ctx context.Context, db *sql.DB, schema string) error {
	blocked, err := insertReceiptWithLockedChat(ctx, db, schema,
		`SELECT id FROM chats WHERE id = 1 FOR UPDATE`)
	if err != nil {
		return fmt.Errorf("FOR UPDATE: %w", err)
	}
	if !blocked {
		return errors.New("FOR UPDATE allowed the receipt insert")
	}

	blocked, err = insertReceiptWithLockedChat(ctx, db, schema,
		`SELECT id FROM chats WHERE id = 1 FOR NO KEY UPDATE`)
	if err != nil {
		return fmt.Errorf("FOR NO KEY UPDATE: %w", err)
	}
	if blocked {
		return errors.New("FOR NO KEY UPDATE blocked the receipt insert")
	}
	return nil
}

func insertReceiptWithLockedChat(ctx context.Context, db *sql.DB, schema, lockQuery string) (bool, error) {
	holder, err := beginFixtureTx(ctx, db, schema)
	if err != nil {
		return false, err
	}
	defer holder.Rollback()
	var id int
	if err := holder.QueryRowContext(ctx, lockQuery).Scan(&id); err != nil {
		return false, err
	}

	writer, err := beginFixtureTx(ctx, db, schema)
	if err != nil {
		return false, err
	}
	defer writer.Rollback()
	if _, err := writer.ExecContext(ctx, `SET LOCAL lock_timeout = '100ms'`); err != nil {
		return false, err
	}
	if _, err := writer.ExecContext(ctx, `INSERT INTO receipts (chat_id) VALUES ($1)`, id); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "55P03" {
			return true, nil
		}
		return false, err
	}
	return false, writer.Commit()
}

func beginFixtureTx(ctx context.Context, db *sql.DB, schema string) (*sql.Tx, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `SELECT set_config('search_path', $1, true)`, schema); err != nil {
		tx.Rollback()
		return nil, err
	}
	return tx, nil
}

func createFixture(ctx context.Context, db *sql.DB) (string, error) {
	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		return "", err
	}
	schema := fmt.Sprintf("lesson65_%x", suffix)
	tx, err := beginFixtureTx(ctx, db, schema)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	// The schema identifier consists of a fixed prefix and generated hex digits.
	for _, statement := range []string{
		`CREATE SCHEMA ` + schema,
		`CREATE TABLE chats (id int PRIMARY KEY, tenant_id int NOT NULL, revision int NOT NULL)`,
		`CREATE TABLE receipts (chat_id int NOT NULL REFERENCES chats(id))`,
		`INSERT INTO chats VALUES (1, 7, 4), (2, 7, 0), (3, 8, 9)`,
	} {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return "", err
		}
	}
	return schema, tx.Commit()
}

func dropFixture(db *sql.DB, schema string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, err := db.ExecContext(ctx, `DROP SCHEMA `+schema+` CASCADE`)
	return err
}
