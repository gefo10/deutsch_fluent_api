-- +goose Up
ALTER TABLE users ADD COLUMN profile_score INTEGER NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE users DROP COLUMN IF EXISTS profile_score;
