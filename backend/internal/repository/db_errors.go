package repository

import (
	"errors"
	"strings"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// Common persistence errors shared across repositories.
var (
	ErrNotFound = errors.New("record not found")
	ErrConflict = errors.New("record already exists")
	ErrInUse    = errors.New("record is referenced by existing data")
	ErrBadRef   = errors.New("referenced record does not exist")
)

// pgErrorCode turns a SQLite constraint error into the short codes the repositories check:
// "23505" for a duplicate (unique) value and "23503" for a missing or still used reference.
func pgErrorCode(err error) (string, string) {
	var e *sqlite.Error
	if !errors.As(err, &e) {
		return "", ""
	}
	switch e.Code() {
	case sqlite3.SQLITE_CONSTRAINT_UNIQUE, sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY:
		return "23505", ""
	case sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY:
		return "23503", ""
	}
	// ON DELETE RESTRICT is reported with a different code, so check the message too
	if strings.Contains(e.Error(), "FOREIGN KEY constraint failed") {
		return "23503", ""
	}
	return "", ""
}
