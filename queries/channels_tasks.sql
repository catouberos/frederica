-- name: CreateChannelTask :one
INSERT INTO channels_tasks (task_name, channel_id, server_id) VALUES (?, ?, ?) RETURNING *;

-- name: ListChannelsTasks :many
SELECT * FROM channels_tasks
WHERE task_name = COALESCE(sqlc.narg('task_name'), task_name)
  AND channel_id = COALESCE(sqlc.narg('channel_id'), channel_id)
  AND server_id = COALESCE(sqlc.narg('server_id'), server_id);

-- name: RemoveChannelTask :exec
DELETE FROM channels_tasks WHERE id = ?;
