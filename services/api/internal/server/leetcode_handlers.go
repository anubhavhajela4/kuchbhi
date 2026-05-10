package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/auth"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/leetcode"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/profiles"
)

type createLeetCodeProfileRequest struct {
	Handle string `json:"handle"`
}

type updateLeetCodeProfileRequest struct {
	Handle string `json:"handle"`
}

func handleCreateLeetCodeProfile(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.ProfilesService == nil {
			respondError(w, http.StatusInternalServerError, "profile service is not configured")
			return
		}
		userID, _ := auth.UserIDFromContext(r.Context())

		var request createLeetCodeProfileRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			respondError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}

		profile, err := deps.ProfilesService.CreateLeetCodeProfile(
			r.Context(),
			userID,
			request.Handle,
		)
		if err != nil {
			switch {
			case errors.Is(err, profiles.ErrLeetCodeProfileExists):
				respondError(w, http.StatusConflict, "leetcode profile already connected")
			default:
				respondError(w, http.StatusBadRequest, err.Error())
			}
			return
		}

		respondJSON(w, http.StatusCreated, profile)
	}
}

func handleUpdateLeetCodeProfile(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.ProfilesService == nil {
			respondError(w, http.StatusInternalServerError, "profile service is not configured")
			return
		}
		userID, _ := auth.UserIDFromContext(r.Context())

		var request updateLeetCodeProfileRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			respondError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}

		profile, err := deps.ProfilesService.UpdateLeetCodeProfile(
			r.Context(),
			userID,
			request.Handle,
		)
		if err != nil {
			switch {
			case errors.Is(err, profiles.ErrLeetCodeProfileMissing):
				respondError(w, http.StatusNotFound, "leetcode profile is not connected")
			default:
				respondError(w, http.StatusBadRequest, err.Error())
			}
			return
		}

		respondJSON(w, http.StatusOK, profile)
	}
}

func handleDeleteLeetCodeProfile(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.ProfilesService == nil {
			respondError(w, http.StatusInternalServerError, "profile service is not configured")
			return
		}
		userID, _ := auth.UserIDFromContext(r.Context())

		err := deps.ProfilesService.DeleteLeetCodeProfile(
			r.Context(),
			userID,
		)
		if err != nil {
			switch {
			case errors.Is(err, profiles.ErrLeetCodeProfileMissing):
				respondError(w, http.StatusNotFound, "leetcode profile is not connected")
			default:
				respondError(w, http.StatusBadRequest, err.Error())
			}
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func handleSyncLeetCodeProfile(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.Sync == nil {
			respondError(w, http.StatusInternalServerError, "sync service is not configured")
			return
		}
		userID, _ := auth.UserIDFromContext(r.Context())

		result, err := deps.Sync.SyncLeetCodeProfile(
			r.Context(),
			userID,
		)
		if err != nil {
			switch {
			case errors.Is(err, profiles.ErrLeetCodeProfileMissing):
				respondError(w, http.StatusNotFound, "leetcode profile is not connected")
			case errors.Is(err, leetcode.ErrProfileNotFound):
				respondError(w, http.StatusNotFound, "leetcode profile was not found")
			default:
				respondError(w, http.StatusBadGateway, err.Error())
			}
			return
		}

		respondJSON(w, http.StatusOK, result)
	}
}
