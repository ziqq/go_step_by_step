package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("set DATABASE_URL to a disposable PostgreSQL database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := demonstrate(ctx, dsn); err != nil {
		log.Fatal(err)
	}
	fmt.Println("first notification: committed")
}

func demonstrate(ctx context.Context, dsn string) error {
	listener, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return fmt.Errorf("connect listener: %w", err)
	}
	defer listener.Close(ctx)

	writer, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return fmt.Errorf("connect writer: %w", err)
	}
	defer writer.Close(ctx)

	// The live listener's backend PID gives this run its own channel.
	channel := fmt.Sprintf("lesson66_demo_%d", listener.PgConn().PID())
	if _, err := writer.Exec(ctx, `SELECT pg_notify($1, $2)`, channel, "before-listen"); err != nil {
		return fmt.Errorf("notify before listening: %w", err)
	}
	if _, err := listener.Exec(ctx, "LISTEN "+pgx.Identifier{channel}.Sanitize()); err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	discarded, err := writer.Begin(ctx)
	if err != nil {
		return err
	}
	defer discarded.Rollback(ctx)
	if _, err := discarded.Exec(ctx, `SELECT pg_notify($1, $2)`, channel, "rolled-back"); err != nil {
		return fmt.Errorf("notify in rolled-back transaction: %w", err)
	}
	if err := discarded.Rollback(ctx); err != nil {
		return err
	}

	committed, err := writer.Begin(ctx)
	if err != nil {
		return err
	}
	defer committed.Rollback(ctx)
	if _, err := committed.Exec(ctx, `SELECT pg_notify($1, $2)`, channel, "committed"); err != nil {
		return fmt.Errorf("notify in committed transaction: %w", err)
	}
	if err := committed.Commit(ctx); err != nil {
		return err
	}

	notification, err := listener.WaitForNotification(ctx)
	if err != nil {
		return fmt.Errorf("wait for notification: %w", err)
	}
	if notification.Channel != channel || notification.Payload != "committed" {
		return fmt.Errorf("unexpected first notification: channel=%q payload=%q", notification.Channel, notification.Payload)
	}
	return nil
}
