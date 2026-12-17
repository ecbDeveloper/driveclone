-- name: CreateEntry :one
INSERT INTO sync_history (folder_id, manual, started_at, status)
VALUES (?, ?, ?, ?)
RETURNING id;

-- name: FinishEntry :exec
UPDATE sync_history SET finished_at = ?, status = ?, error = ?, changes = ? WHERE id = ?;

-- name: AbortRunningEntries :exec
UPDATE sync_history SET status = sqlc.arg(new_status), error = sqlc.arg(error), finished_at = started_at
WHERE status = sqlc.arg(old_status);

-- name: LastEntry :one
SELECT * FROM sync_history WHERE folder_id = ? ORDER BY started_at DESC, id DESC LIMIT 1;

-- name: ListEntries :many
SELECT * FROM sync_history ORDER BY started_at DESC, id DESC LIMIT ?;

-- name: ListEntriesByFolder :many
SELECT * FROM sync_history WHERE folder_id = ? ORDER BY started_at DESC, id DESC LIMIT ?;

-- name: HasEntryWithStatus :one
SELECT EXISTS(SELECT 1 FROM sync_history WHERE folder_id = ? AND status = ?);
