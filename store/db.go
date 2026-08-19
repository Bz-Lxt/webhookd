package store

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"

	"github.com/Bz-Lxt/webhookd/clock"

	_ "modernc.org/sqlite"
)

// DB is the SQLite-backed durable store. It owns a single *sql.DB whose
// MaxOpenConns is pinned to 1 so writes are serialised at the database
// layer as well as by the engine mutex; that keeps modernc/sqlite's
// file locking simple on a local directory.
type DB struct {
	sql   *sql.DB
	clock clock.Clock
	path  string
}

// Open creates or opens the database at path and applies the schema. clk
// may be nil, in which case the Beijing clock is used. The parent
// directory is created if missing so a fresh data dir works on first run.
func Open(path string, clk clock.Clock) (*DB, error) {
	if clk == nil {
		clk = clock.Beijing{}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	sqlDB, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	if _, err := sqlDB.Exec(schemaSQL); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return &DB{sql: sqlDB, clock: clk, path: path}, nil
}

// Close releases the database handle. Double-close is a no-op.
func (db *DB) Close() error {
	if db == nil || db.sql == nil {
		return nil
	}
	return db.sql.Close()
}

// SQL exposes the underlying *sql.DB for callers (the engine) that need
// to run ad-hoc queries inside a transaction.
func (db *DB) SQL() *sql.DB { return db.sql }

// Clock returns the clock the store was opened with.
func (db *DB) Clock() clock.Clock { return db.clock }

// Path returns the database file location.
func (db *DB) Path() string { return db.path }

// SetMeta upserts a key/value pair into the meta table.
func (db *DB) SetMeta(ctx context.Context, key, value string) error {
	_, err := db.sql.ExecContext(ctx,
		`INSERT INTO meta(key,value) VALUES(?,?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

// Meta fetches a meta value. A missing key returns ("", nil) rather than
// an error, matching the "absent means default" convention.
func (db *DB) Meta(ctx context.Context, key string) (string, error) {
	var v string
	err := db.sql.QueryRowContext(ctx, `SELECT value FROM meta WHERE key=?`, key).Scan(&v)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return v, err
}

// InTx runs fn inside a read/write transaction. Because MaxOpenConns is 1
// the transaction is the natural serialisation point for a multi-statement
// state transition. A non-nil error from fn rolls the transaction back.
func (db *DB) InTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
