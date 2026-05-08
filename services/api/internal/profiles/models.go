package profiles

import "time"

type ConnectedProfile struct {
	ID             string     `json:"id"`
	UserID         string     `json:"userId"`
	Platform       string     `json:"platform"`
	Handle         string     `json:"handle"`
	Status         string     `json:"status"`
	DataConfidence string     `json:"dataConfidence"`
	LastSyncedAt   *time.Time `json:"lastSyncedAt"`
	LastError      *string    `json:"lastError,omitempty"`
}
