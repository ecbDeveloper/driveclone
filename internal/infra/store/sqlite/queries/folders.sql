-- name: ListFolders :many
SELECT * FROM folders ORDER BY id;

-- name: GetFolder :one
SELECT * FROM folders WHERE id = ?;

-- name: CreateFolder :one
INSERT INTO folders (local_path, remote_path, direction, autosync, interval_sec, created_at)
VALUES (?, ?, ?, ?, ?, ?)
RETURNING id;

-- name: UpdateFolder :exec
UPDATE folders
SET local_path = ?, remote_path = ?, direction = ?, autosync = ?, interval_sec = ?, bisync_ready = ?
WHERE id = ?;

-- name: SetBisyncReady :exec
UPDATE folders SET bisync_ready = ? WHERE id = ?;

-- name: ResetBisync :exec
UPDATE folders SET bisync_ready = 0;

-- name: DeleteFolder :exec
DELETE FROM folders WHERE id = ?;
