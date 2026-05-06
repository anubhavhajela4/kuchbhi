-- name: ListConnectedProfilesByUser :many
SELECT
  id,
  user_id,
  platform,
  handle,
  status,
  data_confidence,
  last_synced_at,
  last_error,
  created_at,
  updated_at
FROM connected_profiles
WHERE user_id = $1
ORDER BY created_at ASC;

-- name: UpsertConnectedProfile :one
INSERT INTO connected_profiles (
  user_id,
  platform,
  handle,
  status,
  data_confidence
)
VALUES ($1, $2, $3, 'pending', 'low')
ON CONFLICT (user_id, platform)
DO UPDATE SET
  handle = EXCLUDED.handle,
  status = 'pending',
  updated_at = now()
RETURNING *;
