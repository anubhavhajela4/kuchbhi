-- name: UpsertUser :one
INSERT INTO users (
  id,
  email,
  username,
  password_hash,
  otp_code,
  otp_expires_at,
  github_id,
  google_id,
  is_verified
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (email)
DO UPDATE SET
  username = COALESCE(EXCLUDED.username, users.username),
  password_hash = COALESCE(EXCLUDED.password_hash, users.password_hash),
  otp_code = COALESCE(EXCLUDED.otp_code, users.otp_code),
  otp_expires_at = COALESCE(EXCLUDED.otp_expires_at, users.otp_expires_at),
  github_id = COALESCE(EXCLUDED.github_id, users.github_id),
  google_id = COALESCE(EXCLUDED.google_id, users.google_id),
  is_verified = COALESCE(EXCLUDED.is_verified, users.is_verified),
  updated_at = now()
RETURNING *;

-- name: GetUser :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: UpdateUserOTP :exec
UPDATE users
SET otp_code = $2, otp_expires_at = $3
WHERE email = $1;

-- name: VerifyUser :exec
UPDATE users
SET is_verified = TRUE, otp_code = NULL, otp_expires_at = NULL
WHERE id = $1;

-- name: GetUserByGithubID :one
SELECT * FROM users WHERE github_id = $1;

-- name: GetUserByGoogleID :one
SELECT * FROM users WHERE google_id = $1;

-- name: UpdateUserPasswordByEmail :exec
UPDATE users
SET password_hash = $2, otp_code = NULL, otp_expires_at = NULL
WHERE email = $1;
