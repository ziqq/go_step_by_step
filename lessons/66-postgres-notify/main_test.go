package main

import (
	"context"
	"os"
	"testing"
	"time"
)

func notificationTestDB(t *testing.T) (context.Context, string) {
	t.Helper()
	dsn := os.Getenv("POSTGRES_TEST_URL")
	if dsn == "" {
		t.Skip("set POSTGRES_TEST_URL to a disposable PostgreSQL database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	t.Cleanup(cancel)
	return ctx, dsn
}

func TestPostgresReceivesOnlyCommittedNotificationAfterListen(t *testing.T) {
	ctx, dsn := notificationTestDB(t)
	if err := demonstrate(ctx, dsn); err != nil {
		t.Fatal(err)
	}
}
