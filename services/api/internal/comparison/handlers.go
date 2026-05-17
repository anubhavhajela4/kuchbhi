package comparison

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	pool    *pgxpool.Pool
	service *Service
}

func NewHandler(pool *pgxpool.Pool, service *Service) *Handler {
	return &Handler{
		pool:    pool,
		service: service,
	}
}

func (h *Handler) Compare(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	userA := strings.TrimSpace(query.Get("userA"))
	userB := strings.TrimSpace(query.Get("userB"))
	platform := strings.TrimSpace(query.Get("platform"))

	if userA == "" || userB == "" {
		http.Error(w, "userA and userB query parameters are required", http.StatusBadRequest)
		return
	}
	if platform == "" {
		platform = "all"
	}

	userAId := userA
	userBId := userB

	if platform == "all" {
		var err error
		userAId, err = h.resolveUserID(r.Context(), userA, platform)
		if err != nil || userAId == "" {
			http.Error(w, "could not resolve user A in database", http.StatusNotFound)
			return
		}

		userBId, err = h.resolveUserID(r.Context(), userB, platform)
		if err != nil || userBId == "" {
			http.Error(w, "could not resolve user B in database", http.StatusNotFound)
			return
		}
	}

	resp, err := h.service.CompareProfiles(r.Context(), userAId, userBId, userA, userB, platform)
	if err != nil {
		http.Error(w, "internal server error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *Handler) resolveUserID(ctx context.Context, username, platform string) (string, error) {
	var userID string
	if platform == "all" {
		err := h.pool.QueryRow(ctx, "SELECT id FROM users WHERE username = $1", username).Scan(&userID)
		return userID, err
	} else {
		err := h.pool.QueryRow(ctx, "SELECT user_id FROM connected_profiles WHERE handle = $1 AND platform = $2 LIMIT 1", username, platform).Scan(&userID)
		return userID, err
	}
}
