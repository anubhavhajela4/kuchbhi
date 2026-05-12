-- +goose Up
ALTER TABLE users ADD COLUMN IF NOT EXISTS username TEXT NOT NULL DEFAULT '';

UPDATE users
SET username = split_part(email, '@', 1)
WHERE username = '';

-- +goose Down
ALTER TABLE users DROP COLUMN IF EXISTS username;