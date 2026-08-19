package store

import (
	"context"
	"database/sql"

	"github.com/Bz-Lxt/webhookd/types"
)

// PutDelivery upserts a delivery by id. The ON CONFLICT branch re-applies
// every mutable column so a replay or a status transition overwrites the
// prior row exactly.
func (db *DB) PutDelivery(ctx context.Context, d types.Delivery) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO deliveries(
		id,endpoint_id,body,signature,status,tries,reason,created,updated)
		VALUES(?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET
			endpoint_id=excluded.endpoint_id,
			body=excluded.body,
			signature=excluded.signature,
			status=excluded.status,
			tries=excluded.tries,
			reason=excluded.reason,
			updated=excluded.updated`,
		d.ID, d.EndpointID, d.Body, d.Signature, d.Status, d.Tries, d.Reason, d.Created, d.Updated)
	return err
}

// GetDelivery loads a delivery by id.
func (db *DB) GetDelivery(ctx context.Context, id string) (types.Delivery, error) {
	var d types.Delivery
	err := db.sql.QueryRowContext(ctx,
		`SELECT id,endpoint_id,body,signature,status,tries,reason,created,updated
		FROM deliveries WHERE id=?`, id).
		Scan(&d.ID, &d.EndpointID, &d.Body, &d.Signature, &d.Status, &d.Tries, &d.Reason, &d.Created, &d.Updated)
	if err == sql.ErrNoRows {
		return d, types.ErrNotFound
	}
	return d, err
}

// ListByStatus returns deliveries in a given lifecycle status, ordered by
// creation time. limit caps the result; a non-positive limit means no cap.
func (db *DB) ListByStatus(ctx context.Context, status string, limit int) ([]types.Delivery, error) {
	q := `SELECT id,endpoint_id,body,signature,status,tries,reason,created,updated
		FROM deliveries WHERE status=? ORDER BY created`
	args := []any{status}
	if limit > 0 {
		q += ` LIMIT ?`
		args = append(args, limit)
	}
	rows, err := db.sql.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Delivery
	for rows.Next() {
		var d types.Delivery
		if err := rows.Scan(&d.ID, &d.EndpointID, &d.Body, &d.Signature, &d.Status, &d.Tries, &d.Reason, &d.Created, &d.Updated); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// ListPending returns up to limit pending deliveries, oldest first.
func (db *DB) ListPending(ctx context.Context, limit int) ([]types.Delivery, error) {
	return db.ListByStatus(ctx, types.StatusPending, limit)
}

// ListInbox returns deliveries currently in the local inbox.
func (db *DB) ListInbox(ctx context.Context) ([]types.Delivery, error) {
	return db.ListByStatus(ctx, types.StatusInbox, 0)
}

// ListFailures returns deliveries that exhausted their retry budget.
func (db *DB) ListFailures(ctx context.Context) ([]types.Delivery, error) {
	return db.ListByStatus(ctx, types.StatusFailed, 0)
}

// CountByStatus returns the population of each lifecycle status. It
// drives the ops page counters without a separate scan per status.
func (db *DB) CountByStatus(ctx context.Context) (map[string]int, error) {
	rows, err := db.sql.QueryContext(ctx,
		`SELECT status, COUNT(1) FROM deliveries GROUP BY status`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var status string
		var n int
		if err := rows.Scan(&status, &n); err != nil {
			return nil, err
		}
		out[status] = n
	}
	return out, rows.Err()
}

// DeleteDelivery removes a delivery by id. Used by ack-to-remove policies
// when an acked delivery should be pruned rather than retained.
func (db *DB) DeleteDelivery(ctx context.Context, id string) error {
	res, err := db.sql.ExecContext(ctx, `DELETE FROM deliveries WHERE id=?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return types.ErrNotFound
	}
	return nil
}

// ListByEndpoint returns deliveries bound to endpointID, newest first.
// limit caps the result; a non-positive limit returns up to 256 rows.
func (db *DB) ListByEndpoint(ctx context.Context, endpointID string, limit int) ([]types.Delivery, error) {
	if limit <= 0 {
		limit = 256
	}
	rows, err := db.sql.QueryContext(ctx,
		`SELECT id,endpoint_id,body,signature,status,tries,reason,created,updated
		FROM deliveries WHERE endpoint_id=? ORDER BY created DESC LIMIT ?`,
		endpointID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Delivery
	for rows.Next() {
		var d types.Delivery
		if err := rows.Scan(&d.ID, &d.EndpointID, &d.Body, &d.Signature, &d.Status, &d.Tries, &d.Reason, &d.Created, &d.Updated); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// Recent returns the most recently updated deliveries across all statuses.
func (db *DB) Recent(ctx context.Context, limit int) ([]types.Delivery, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := db.sql.QueryContext(ctx,
		`SELECT id,endpoint_id,body,signature,status,tries,reason,created,updated
		FROM deliveries ORDER BY updated DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Delivery
	for rows.Next() {
		var d types.Delivery
		if err := rows.Scan(&d.ID, &d.EndpointID, &d.Body, &d.Signature, &d.Status, &d.Tries, &d.Reason, &d.Created, &d.Updated); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// PurgeAcked removes acked deliveries, returning how many were pruned.
// It bounds the store growth under a sustained workload.
func (db *DB) PurgeAcked(ctx context.Context) (int64, error) {
	res, err := db.sql.ExecContext(ctx, `DELETE FROM deliveries WHERE status=?`, types.StatusAcked)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// Total returns the number of deliveries in every status combined.
func (db *DB) Total(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM deliveries`).Scan(&n)
	return n, err
}
