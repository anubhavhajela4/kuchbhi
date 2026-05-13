package generated

import (
	"context"
)

const listConnectedProfilesByUser = `-- name: ListConnectedProfilesByUser :many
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
ORDER BY created_at ASC
`

func (q *Queries) ListConnectedProfilesByUser(ctx context.Context, userID string) ([]ConnectedProfile, error) {
	rows, err := q.db.Query(ctx, listConnectedProfilesByUser, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []ConnectedProfile
	for rows.Next() {
		var i ConnectedProfile
		if err := rows.Scan(
			&i.ID,
			&i.UserID,
			&i.Platform,
			&i.Handle,
			&i.Status,
			&i.DataConfidence,
			&i.LastSyncedAt,
			&i.LastError,
			&i.CreatedAt,
			&i.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

const upsertConnectedProfile = `-- name: UpsertConnectedProfile :one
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
RETURNING id, user_id, platform, handle, status, data_confidence, last_synced_at, last_error, created_at, updated_at
`

type UpsertConnectedProfileParams struct {
	UserID         string `json:"user_id"`
	Platform       string `json:"platform"`
	Handle         string `json:"handle"`
}

func (q *Queries) UpsertConnectedProfile(ctx context.Context, arg UpsertConnectedProfileParams) (ConnectedProfile, error) {
	row := q.db.QueryRow(ctx, upsertConnectedProfile, arg.UserID, arg.Platform, arg.Handle)
	var i ConnectedProfile
	err := row.Scan(
		&i.ID,
		&i.UserID,
		&i.Platform,
		&i.Handle,
		&i.Status,
		&i.DataConfidence,
		&i.LastSyncedAt,
		&i.LastError,
		&i.CreatedAt,
		&i.UpdatedAt,
	)
	return i, err
}
