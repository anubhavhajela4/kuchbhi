package comparison

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errAmbiguousUsername = errors.New("ambiguous username")

const maxUsernameMatches = 2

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
	userAIDOverride := strings.TrimSpace(query.Get("userAId"))
	userBIDOverride := strings.TrimSpace(query.Get("userBId"))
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
		if userAIDOverride != "" {
			if _, parseErr := uuid.Parse(userAIDOverride); parseErr != nil {
				http.Error(w, "userAId must be a valid UUID", http.StatusBadRequest)
				return
			}
			userAId = userAIDOverride
		} else {
			userAId, err = h.resolveUserID(r.Context(), userA, platform)
		}
		if errors.Is(err, errAmbiguousUsername) {
			http.Error(w, "multiple users matched userA; provide userAId to disambiguate", http.StatusBadRequest)
			return
		}
		if err != nil || userAId == "" {
			http.Error(w, "could not resolve user A in database", http.StatusNotFound)
			return
		}

		if userBIDOverride != "" {
			if _, parseErr := uuid.Parse(userBIDOverride); parseErr != nil {
				http.Error(w, "userBId must be a valid UUID", http.StatusBadRequest)
				return
			}
			userBId = userBIDOverride
		} else {
			userBId, err = h.resolveUserID(r.Context(), userB, platform)
		}
		if errors.Is(err, errAmbiguousUsername) {
			http.Error(w, "multiple users matched userB; provide userBId to disambiguate", http.StatusBadRequest)
			return
		}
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
		rows, err := h.pool.Query(ctx, "SELECT id FROM users WHERE username = $1 ORDER BY id ASC LIMIT $2", username, maxUsernameMatches)
		if err != nil {
			return "", err
		}
		defer rows.Close()

		ids := make([]string, 0, maxUsernameMatches)
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				return "", err
			}
			ids = append(ids, id)
		}
		if err := rows.Err(); err != nil {
			return "", err
		}

		if len(ids) == 0 {
			return "", pgx.ErrNoRows
		}
		if len(ids) > 1 {
			return "", errAmbiguousUsername
		}

		return ids[0], nil
	} else {
		err := h.pool.QueryRow(ctx, "SELECT user_id FROM connected_profiles WHERE handle = $1 AND platform = $2 LIMIT 1", username, platform).Scan(&userID)
		return userID, err
	}
}
