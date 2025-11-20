-- +goose Up
CREATE TABLE channels_tasks (
  id INTEGER PRIMARY KEY,
  task_name TEXT NOT NULL,
  channel_id TEXT NOT NULL,
  server_id TEXT NOT NULL
);

CREATE UNIQUE INDEX idx_channels_tasks_task_name_channel_id ON channels_tasks (task_name, channel_id);
CREATE INDEX idx_channels_tasks_server_id ON channels_tasks (server_id);

-- +goose Down
DROP INDEX idx_channels_tasks_task_name_channel_id;
DROP INDEX idx_channels_tasks_server_id;
DROP TABLE channels_tasks;
