-- +goose Up
-- Classification is visible to readers. The owner's existing folder remains private.
ALTER TABLE posts ADD COLUMN topic_path text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE posts DROP COLUMN topic_path;
