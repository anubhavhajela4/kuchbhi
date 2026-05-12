package generated

import (
	"context"
	"time"
)

const upsertUser = `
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
RETURNING id, email, username, created_at, updated_at, password_hash, otp_code, otp_expires_at, is_verified, github_id, google_id
`

type UpsertUserParams struct {
	ID           string
	Email        string
	Username     string
	PasswordHash *string
	OtpCode      *string
	OtpExpiresAt *time.Time
	GithubID     *string
	GoogleID     *string
	IsVerified   bool
}

func (q *Queries) UpsertUser(ctx context.Context, arg UpsertUserParams) (User, error) {
	row := q.db.QueryRow(ctx, upsertUser,
		arg.ID,
		arg.Email,
		arg.Username,
		arg.PasswordHash,
		arg.OtpCode,
		arg.OtpExpiresAt,
		arg.GithubID,
		arg.GoogleID,
		arg.IsVerified,
	)
	var i User
	err := row.Scan(
		&i.ID,
		&i.Email,
		&i.Username,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.PasswordHash,
		&i.OtpCode,
		&i.OtpExpiresAt,
		&i.IsVerified,
		&i.GithubID,
		&i.GoogleID,
	)
	return i, err
}

const getUser = `
SELECT id, email, username, created_at, updated_at, password_hash, otp_code, otp_expires_at, is_verified, github_id, google_id
FROM users
WHERE id = $1
`

func (q *Queries) GetUser(ctx context.Context, id string) (User, error) {
	row := q.db.QueryRow(ctx, getUser, id)
	var i User
	err := row.Scan(
		&i.ID,
		&i.Email,
		&i.Username,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.PasswordHash,
		&i.OtpCode,
		&i.OtpExpiresAt,
		&i.IsVerified,
		&i.GithubID,
		&i.GoogleID,
	)
	return i, err
}

const getUserByEmail = `
SELECT id, email, username, created_at, updated_at, password_hash, otp_code, otp_expires_at, is_verified, github_id, google_id
FROM users
WHERE email = $1
`

func (q *Queries) GetUserByEmail(ctx context.Context, email string) (User, error) {
	row := q.db.QueryRow(ctx, getUserByEmail, email)
	var i User
	err := row.Scan(
		&i.ID,
		&i.Email,
		&i.Username,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.PasswordHash,
		&i.OtpCode,
		&i.OtpExpiresAt,
		&i.IsVerified,
		&i.GithubID,
		&i.GoogleID,
	)
	return i, err
}

const updateUserOTP = `
UPDATE users
SET otp_code = $2, otp_expires_at = $3
WHERE email = $1
`

func (q *Queries) UpdateUserOTP(ctx context.Context, email string, otpCode *string, otpExpiresAt *time.Time) error {
	_, err := q.db.Exec(ctx, updateUserOTP, email, otpCode, otpExpiresAt)
	return err
}

const verifyUser = `
UPDATE users
SET is_verified = TRUE, otp_code = NULL, otp_expires_at = NULL
WHERE id = $1
`

func (q *Queries) VerifyUser(ctx context.Context, id string) error {
	_, err := q.db.Exec(ctx, verifyUser, id)
	return err
}

const getUserByGithubID = `
SELECT id, email, username, created_at, updated_at, password_hash, otp_code, otp_expires_at, is_verified, github_id, google_id
FROM users
WHERE github_id = $1
`

func (q *Queries) GetUserByGithubID(ctx context.Context, githubID *string) (User, error) {
	row := q.db.QueryRow(ctx, getUserByGithubID, githubID)
	var i User
	err := row.Scan(
		&i.ID,
		&i.Email,
		&i.Username,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.PasswordHash,
		&i.OtpCode,
		&i.OtpExpiresAt,
		&i.IsVerified,
		&i.GithubID,
		&i.GoogleID,
	)
	return i, err
}

const getUserByGoogleID = `
SELECT id, email, username, created_at, updated_at, password_hash, otp_code, otp_expires_at, is_verified, github_id, google_id
FROM users
WHERE google_id = $1
`

func (q *Queries) GetUserByGoogleID(ctx context.Context, googleID *string) (User, error) {
	row := q.db.QueryRow(ctx, getUserByGoogleID, googleID)
	var i User
	err := row.Scan(
		&i.ID,
		&i.Email,
		&i.Username,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.PasswordHash,
		&i.OtpCode,
		&i.OtpExpiresAt,
		&i.IsVerified,
		&i.GithubID,
		&i.GoogleID,
	)
	return i, err
}
