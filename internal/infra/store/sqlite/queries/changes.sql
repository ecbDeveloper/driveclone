-- name: CreateChange :exec
INSERT INTO changes (entry_id, action, path, detail) VALUES (?, ?, ?, ?);

-- name: ListChanges :many
SELECT action, path, detail FROM changes WHERE entry_id = ? ORDER BY id;
