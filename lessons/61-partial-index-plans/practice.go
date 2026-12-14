package main

import (
	"context"
	"database/sql"
	"errors"
)

var errStatementName = errors.New("prepared statement name is empty or whitespace")

type planCounts struct {
	Generic int64
	Custom  int64
}

func preparedPlanCounts(ctx context.Context, conn *sql.Conn, name string) (planCounts, error) {
	return planCounts{}, errors.New("TODO: read plan counts on the supplied connection")
}
