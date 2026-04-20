-- +goose Up
ALTER TABLE conversations ADD COLUMN IF NOT EXISTS summary TEXT;

-- +goose Down
ALTER TABLE conversations DROP COLUMN IF EXISTS summary;
