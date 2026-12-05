package repository

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// Common persistence errors shared across repositories.
var (
	ErrNotFound = errors.New("record not found")
	ErrConflict = errors.New("record already exists")
	ErrInUse    = errors.New("record is referenced by existing data")
	ErrBadRef   = errors.New("referenced record does not exist")
)

func pgErrorCode(err error) (string, string) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code, pgErr.ConstraintName
	}
	return "", ""
}
