package generated

import "time"

type User struct {
	ID           string     `json:"id" db:"id"`
	Email        string     `json:"email" db:"email"`
	Username     string     `json:"username" db:"username"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
	PasswordHash *string    `json:"password_hash" db:"password_hash"`
	OtpCode      *string    `json:"otp_code" db:"otp_code"`
	OtpExpiresAt *time.Time `json:"otp_expires_at" db:"otp_expires_at"`
	IsVerified   bool       `json:"is_verified" db:"is_verified"`
	GithubID     *string    `json:"github_id" db:"github_id"`
	GoogleID     *string    `json:"google_id" db:"google_id"`
}

type ConnectedProfile struct {
	ID             string     `json:"id" db:"id"`
	UserID         string     `json:"user_id" db:"user_id"`
	Platform       string     `json:"platform" db:"platform"`
	Handle         string     `json:"handle" db:"handle"`
	Status         string     `json:"status" db:"status"`
	DataConfidence string     `json:"data_confidence" db:"data_confidence"`
	LastSyncedAt   *time.Time `json:"last_synced_at" db:"last_synced_at"`
	LastError      *string    `json:"last_error" db:"last_error"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at" db:"updated_at"`
}
