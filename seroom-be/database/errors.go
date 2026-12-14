package database

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

func ErrorCode(err error) string {
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) {
		return postgresError.Code
	}
	return ""
}
