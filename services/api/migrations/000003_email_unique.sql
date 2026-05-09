-- +goose Up
-- First remove duplicate emails keeping only the latest row
DELETE FROM users a USING users b
WHERE a.email = b.email AND a.created_at < b.created_at;

-- Add unique constraint on email for upsert support
ALTER TABLE users ADD CONSTRAINT users_email_unique UNIQUE (email);

-- +goose Down
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_email_unique;
