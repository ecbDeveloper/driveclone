-- +goose Up
CREATE TABLE IF NOT EXISTS sync_history (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	folder_id   INTEGER NOT NULL REFERENCES folders(id) ON DELETE CASCADE,
	manual      BOOLEAN NOT NULL,
	started_at  INTEGER NOT NULL,
	finished_at INTEGER,
	status      TEXT NOT NULL,
	error       TEXT NOT NULL DEFAULT '',
	changes     INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS sync_history_folder ON sync_history(folder_id, started_at DESC);

-- +goose Down
DROP TABLE sync_history;
