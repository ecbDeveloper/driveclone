-- +goose Up
ALTER TABLE folders ADD COLUMN bisync_gen INTEGER NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE folders DROP COLUMN bisync_gen;
