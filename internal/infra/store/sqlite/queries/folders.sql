-- name: ListFolders :many
SELECT * FROM folders ORDER BY id;

-- name: GetFolder :one
SELECT * FROM folders WHERE id = ?;

-- name: CreateFolder :one
INSERT INTO folders (local_path, remote_path, direction, autosync, interval_sec, created_at)
VALUES (?, ?, ?, ?, ?, ?)
RETURNING id;

-- name: UpdateFolder :exec
-- Keeps the bisync state only when the paths and the direction are unchanged;
-- the CASE reads the row as it was before this update.
UPDATE folders
SET local_path   = @local_path,
    remote_path  = @remote_path,
    direction    = @direction,
    autosync     = @autosync,
    interval_sec = @interval_sec,
    bisync_ready = CASE WHEN local_path = @local_path AND remote_path = @remote_path AND direction = @direction
                        THEN bisync_ready ELSE 0 END,
    bisync_gen   = CASE WHEN local_path = @local_path AND remote_path = @remote_path AND direction = @direction
                        THEN bisync_gen ELSE bisync_gen + 1 END
WHERE id = @id;

-- name: MarkBisyncReady :exec
UPDATE folders SET bisync_ready = 1 WHERE id = ? AND bisync_gen = ?;

-- name: InvalidateBisync :exec
UPDATE folders SET bisync_ready = 0, bisync_gen = bisync_gen + 1 WHERE id = ?;

-- name: ResetBisync :exec
UPDATE folders SET bisync_ready = 0, bisync_gen = bisync_gen + 1;

-- name: DeleteFolder :exec
DELETE FROM folders WHERE id = ?;
