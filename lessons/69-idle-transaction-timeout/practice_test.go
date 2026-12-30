//go:build practice

package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestPracticeClassifyTxFailure(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want txFailure
	}{
		{name: "success", want: failureNone},
		{name: "idle timeout", err: &pgconn.PgError{Code: "25P03"}, want: failureIdleTimeout},
		{name: "query canceled", err: &pgconn.PgError{Code: "57014"}, want: failureQueryCanceled},
		{name: "lock unavailable", err: &pgconn.PgError{Code: "55P03"}, want: failureLockUnavailable},
		{name: "context canceled", err: context.Canceled, want: failureContextCanceled},
		{name: "context deadline", err: context.DeadlineExceeded, want: failureContextDeadline},
		{name: "transport EOF", err: io.EOF, want: failureUnknown},
		{name: "transaction already ended", err: sql.ErrTxDone, want: failureUnknown},
		{name: "other PostgreSQL code", err: &pgconn.PgError{Code: "25P02"}, want: failureUnknown},
		{name: "code in plain text", err: errors.New("SQLSTATE 25P03"), want: failureUnknown},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if got := classifyTxFailure(tt.err); got != tt.want {
				t.Errorf("classifyTxFailure(%v) = %q, want %q", tt.err, got, tt.want)
			}
			if tt.err == nil {
				return
			}
			wrapped := fmt.Errorf("commit message: %w", fmt.Errorf("write transaction: %w", tt.err))
			if got := classifyTxFailure(wrapped); got != tt.want {
				t.Errorf("classifyTxFailure(wrapped) = %q, want %q", got, tt.want)
			}
		})
	}
}
