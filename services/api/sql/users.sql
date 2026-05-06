-- name: UpsertUser :one
INSERT INTO users (
  id,
  email
)
VALUES ($1, $2)
ON CONFLICT (id)
DO UPDATE SET
  email = EXCLUDED.email,
  updated_at = now()
RETURNING *;

-- name: GetUser :one
SELECT
  id,
  email,
  created_at,
  updated_at
FROM users
WHERE id = $1;
