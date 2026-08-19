package store

import (
	"context"
	"database/sql"

	"github.com/Bz-Lxt/webhookd/types"
)

// PutEndpoint upserts an endpoint by id. The url UNIQUE constraint means
// a re-registration of the same url updates the secret in place; the
// ON CONFLICT(id) branch covers the idempotent replay path where the
// same endpoint row is re-applied from the WAL.
func (db *DB) PutEndpoint(ctx context.Context, ep types.Endpoint) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO endpoints(id,url,secret,created,updated)
		VALUES(?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET
			url=excluded.url, secret=excluded.secret, updated=excluded.updated`,
		ep.ID, ep.URL, ep.Secret, ep.Created, ep.Updated)
	if isUniqueViolation(err) {
		return types.ErrConflict
	}
	return err
}

// GetEndpoint loads an endpoint by id.
func (db *DB) GetEndpoint(ctx context.Context, id string) (types.Endpoint, error) {
	var ep types.Endpoint
	err := db.sql.QueryRowContext(ctx,
		`SELECT id,url,secret,created,updated FROM endpoints WHERE id=?`, id).
		Scan(&ep.ID, &ep.URL, &ep.Secret, &ep.Created, &ep.Updated)
	if err == sql.ErrNoRows {
		return ep, types.ErrNotFound
	}
	return ep, err
}

// EndpointByURL loads an endpoint by its normalised url label.
func (db *DB) EndpointByURL(ctx context.Context, url string) (types.Endpoint, error) {
	var ep types.Endpoint
	err := db.sql.QueryRowContext(ctx,
		`SELECT id,url,secret,created,updated FROM endpoints WHERE url=?`, url).
		Scan(&ep.ID, &ep.URL, &ep.Secret, &ep.Created, &ep.Updated)
	if err == sql.ErrNoRows {
		return ep, types.ErrNotFound
	}
	return ep, err
}

// ListEndpoints returns every endpoint ordered by creation time.
func (db *DB) ListEndpoints(ctx context.Context) ([]types.Endpoint, error) {
	rows, err := db.sql.QueryContext(ctx,
		`SELECT id,url,secret,created,updated FROM endpoints ORDER BY created`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Endpoint
	for rows.Next() {
		var ep types.Endpoint
		if err := rows.Scan(&ep.ID, &ep.URL, &ep.Secret, &ep.Created, &ep.Updated); err != nil {
			return nil, err
		}
		out = append(out, ep)
	}
	return out, rows.Err()
}

// CountEndpoints returns the number of registered endpoints.
func (db *DB) CountEndpoints(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM endpoints`).Scan(&n)
	return n, err
}

// DeleteEndpoint removes an endpoint by id.
func (db *DB) DeleteEndpoint(ctx context.Context, id string) error {
	res, err := db.sql.ExecContext(ctx, `DELETE FROM endpoints WHERE id=?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return types.ErrNotFound
	}
	return nil
}

// isUniqueViolation returns true if err is a SQLite UNIQUE constraint
// violation. modernc.org/sqlite surfaces these as a text error, so the
// check is by substring; it is only used to map a conflict into a
// sentinel the caller can branch on.
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return contains(msg, "UNIQUE constraint failed") || contains(msg, "constraint failed: UNIQUE")
}

func contains(s, sub string) bool {
	if len(sub) == 0 {
		return true
	}
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
