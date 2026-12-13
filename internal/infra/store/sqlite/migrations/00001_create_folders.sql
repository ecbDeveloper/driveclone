-- +goose Up
CREATE TABLE IF NOT EXISTS folders (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	local_path   TEXT NOT NULL,
	remote_path  TEXT NOT NULL,
	direction    TEXT NOT NULL,
	autosync     BOOLEAN NOT NULL DEFAULT 1,
	interval_sec INTEGER NOT NULL DEFAULT 7200,
	bisync_ready BOOLEAN NOT NULL DEFAULT 0,
	created_at   INTEGER NOT NULL
);

-- +goose Down
DROP TABLE folders;
