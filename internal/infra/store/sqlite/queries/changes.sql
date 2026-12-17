-- name: CreateChange :exec
INSERT INTO changes (sync_id, action, path, detail) VALUES (?, ?, ?, ?);

-- name: ListChanges :many
SELECT action, path, detail FROM changes WHERE sync_id = ? ORDER BY id;
