-- +goose Up
CREATE TABLE IF NOT EXISTS changes (
	id       INTEGER PRIMARY KEY AUTOINCREMENT,
	entry_id INTEGER NOT NULL REFERENCES sync_history(id) ON DELETE CASCADE,
	action   TEXT NOT NULL,
	path     TEXT NOT NULL,
	detail   TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS changes_entry ON changes(entry_id);

-- +goose Down
DROP TABLE changes;
