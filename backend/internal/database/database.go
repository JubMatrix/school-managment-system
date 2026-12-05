package database

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite" // SQLite driver written in pure Go (no C compiler needed)
)

// The whole database is one file (backend/data/school.db by default).
// The tables are in database/schema.sql and the demo data in database/seed.sql.
// Both are run automatically the first time the server starts, so there is nothing to install.

// DB wraps *sql.DB. The repositories write queries with $1, $2 … placeholders;
// the wrapper turns them into SQLite syntax before running them.
type DB struct {
	conn *sql.DB
}

// Row is a single result row (sql.Row or sql.Rows).
type Row interface {
	Scan(dest ...any) error
}

// Result reports how many rows a statement changed.
type Result struct {
	affected int64
}

// RowsAffected returns the number of changed rows.
func (r Result) RowsAffected() int64 { return r.affected }

// Open opens (or creates) the SQLite file, makes the tables and loads the demo data when the database is empty.
func Open(path, sqlDir string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create data folder: %w", err)
	}
	dsn := path + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_txlock=immediate"
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	conn.SetMaxOpenConns(4)

	if err := runSQLFile(conn, filepath.Join(sqlDir, "schema.sql")); err != nil {
		conn.Close()
		return nil, err
	}

	var users int
	if err := conn.QueryRow("SELECT COUNT(*) FROM users").Scan(&users); err != nil {
		conn.Close()
		return nil, fmt.Errorf("count users: %w", err)
	}
	if users == 0 {
		log.Println("Empty database: loading the admin user and demo students, teachers, marks, attendance and fees")
		if err := runSQLFile(conn, filepath.Join(sqlDir, "seed.sql")); err != nil {
			conn.Close()
			return nil, err
		}
	}
	return &DB{conn: conn}, nil
}

// runSQLFile runs every statement in a .sql file inside one transaction.
func runSQLFile(conn *sql.DB, file string) error {
	text, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("cannot read %s (run the server from the backend folder or set SQL_DIR): %w", file, err)
	}
	tx, err := conn.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(string(text)); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("error in %s: %w", file, err)
	}
	return tx.Commit()
}

// Close closes the database.
func (db *DB) Close() error { return db.conn.Close() }

func (db *DB) QueryRow(ctx context.Context, query string, args ...any) *sql.Row {
	q, a := translate(query, args)
	return db.conn.QueryRowContext(ctx, q, a...)
}

func (db *DB) Query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	q, a := translate(query, args)
	return db.conn.QueryContext(ctx, q, a...)
}

func (db *DB) Exec(ctx context.Context, query string, args ...any) (Result, error) {
	q, a := translate(query, args)
	return exec(db.conn.ExecContext(ctx, q, a...))
}

// Begin starts a transaction.
func (db *DB) Begin(ctx context.Context) (*Tx, error) {
	tx, err := db.conn.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	return &Tx{tx: tx}, nil
}

// Tx is a transaction with the same helpers as DB.
type Tx struct {
	tx *sql.Tx
}

func (t *Tx) QueryRow(ctx context.Context, query string, args ...any) *sql.Row {
	q, a := translate(query, args)
	return t.tx.QueryRowContext(ctx, q, a...)
}

func (t *Tx) Query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	q, a := translate(query, args)
	return t.tx.QueryContext(ctx, q, a...)
}

func (t *Tx) Exec(ctx context.Context, query string, args ...any) (Result, error) {
	q, a := translate(query, args)
	return exec(t.tx.ExecContext(ctx, q, a...))
}

func (t *Tx) Commit(_ context.Context) error { return t.tx.Commit() }

// Rollback does nothing after a successful Commit, so it is safe to defer.
func (t *Tx) Rollback(_ context.Context) error {
	if err := t.tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
		return err
	}
	return nil
}

func exec(res sql.Result, err error) (Result, error) {
	if err != nil {
		return Result{}, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return Result{}, err
	}
	return Result{affected: n}, nil
}

var (
	cache       sync.Map // query text -> translated text
	reAny       = regexp.MustCompile(`=\s*ANY\(\$(\d+)\)`)
	reCast      = regexp.MustCompile(`::[a-z0-9]+(\[\])?`)
	rePlacehold = regexp.MustCompile(`\$(\d+)`)
	reILike     = regexp.MustCompile(`\bILIKE\b`)
	reNow       = regexp.MustCompile(`\bNOW\(\)`)
)

// translate turns PostgreSQL style SQL into SQLite SQL:
// $1 -> ?1, ILIKE -> LIKE (SQLite LIKE ignores case), NOW() -> CURRENT_TIMESTAMP,
// "= ANY($1)" -> "IN (SELECT value FROM json_each(?1))" and casts like ::date are dropped.
func translate(query string, args []any) (string, []any) {
	q, ok := cache.Load(query)
	if !ok {
		s := reAny.ReplaceAllString(query, "IN (SELECT value FROM json_each($$$1))")
		s = reCast.ReplaceAllString(s, "")
		s = reILike.ReplaceAllString(s, "LIKE")
		s = reNow.ReplaceAllString(s, "CURRENT_TIMESTAMP")
		s = rePlacehold.ReplaceAllString(s, "?$1")
		cache.Store(query, s)
		q = s
	}
	out := make([]any, len(args))
	for i, a := range args {
		out[i] = convertArg(a)
	}
	return q.(string), out
}

// convertArg stores dates as "2006-01-02" text, times as UTC "2006-01-02 15:04:05" and lists as JSON.
func convertArg(a any) any {
	switch v := a.(type) {
	case time.Time:
		return formatTime(v)
	case *time.Time:
		if v == nil {
			return nil
		}
		return formatTime(*v)
	case []int64:
		if v == nil {
			return nil
		}
		b, _ := json.Marshal(v)
		return string(b)
	case []string:
		if v == nil {
			return nil
		}
		b, _ := json.Marshal(v)
		return string(b)
	}
	return a
}

func formatTime(t time.Time) string {
	if t.Hour() == 0 && t.Minute() == 0 && t.Second() == 0 && t.Nanosecond() == 0 {
		return t.Format("2006-01-02")
	}
	return t.UTC().Format("2006-01-02 15:04:05")
}

// SecretFile returns the JWT secret saved next to the database, making a new random one the first time.
func SecretFile(dbPath string) (string, error) {
	file := filepath.Join(filepath.Dir(dbPath), "jwt_secret")
	if b, err := os.ReadFile(file); err == nil && len(strings.TrimSpace(string(b))) >= 32 {
		return strings.TrimSpace(string(b)), nil
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	secret := hex.EncodeToString(buf)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(file, []byte(secret), 0o600); err != nil {
		return "", err
	}
	return secret, nil
}
