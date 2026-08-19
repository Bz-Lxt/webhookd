package store

// schemaSQL creates the durable tables if they do not already exist.
// meta holds schema-level key/value pairs (e.g. the high-water sequence).
// endpoints and deliveries are the two domain tables. Indexes on
// deliveries(status) and deliveries(endpoint_id) cover the hot paths:
// listing pending, inbox, and failed deliveries, and joining to an
// endpoint's secret during a flush.
const schemaSQL = `
CREATE TABLE IF NOT EXISTS meta(
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS endpoints(
	id TEXT PRIMARY KEY,
	url TEXT NOT NULL UNIQUE,
	secret TEXT NOT NULL,
	created TEXT NOT NULL,
	updated TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS deliveries(
	id TEXT PRIMARY KEY,
	endpoint_id TEXT NOT NULL,
	body TEXT NOT NULL,
	signature TEXT NOT NULL,
	status TEXT NOT NULL,
	tries INTEGER NOT NULL,
	reason TEXT NOT NULL DEFAULT '',
	created TEXT NOT NULL,
	updated TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_deliveries_status ON deliveries(status);
CREATE INDEX IF NOT EXISTS idx_deliveries_endpoint ON deliveries(endpoint_id);
CREATE INDEX IF NOT EXISTS idx_deliveries_created ON deliveries(created);
`
