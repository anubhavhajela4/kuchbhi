package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/auth"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/codeforces"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/profiles"
)

type createCodeforcesProfileRequest struct {
	Handle string `json:"handle"`
}

type updateCodeforcesProfileRequest struct {
	Handle string `json:"handle"`
}

func handleCreateCodeforcesProfile(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.ProfilesService == nil {
			respondError(w, http.StatusInternalServerError, "profile service is not configured")
			return
		}

		userID, _ := auth.UserIDFromContext(r.Context())
		var request createCodeforcesProfileRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			respondError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}

		profile, err := deps.ProfilesService.CreateCodeforcesProfile(r.Context(), userID, request.Handle)
		if err != nil {
			switch {
			case errors.Is(err, profiles.ErrCodeforcesProfileExists):
				respondError(w, http.StatusConflict, "codeforces profile already connected")
			default:
				respondError(w, http.StatusBadRequest, err.Error())
			}
			return
		}

		respondJSON(w, http.StatusCreated, profile)
	}
}

func handleUpdateCodeforcesProfile(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.ProfilesService == nil {
			respondError(w, http.StatusInternalServerError, "profile service is not configured")
			return
		}

		userID, _ := auth.UserIDFromContext(r.Context())
		var request updateCodeforcesProfileRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			respondError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}

		profile, err := deps.ProfilesService.UpdateCodeforcesProfile(r.Context(), userID, request.Handle)
		if err != nil {
			switch {
			case errors.Is(err, profiles.ErrCodeforcesProfileMissing):
				respondError(w, http.StatusNotFound, "codeforces profile is not connected")
			default:
				respondError(w, http.StatusBadRequest, err.Error())
			}
			return
		}

		respondJSON(w, http.StatusOK, profile)
	}
}

func handleDeleteCodeforcesProfile(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.ProfilesService == nil {
			respondError(w, http.StatusInternalServerError, "profile service is not configured")
			return
		}

		userID, _ := auth.UserIDFromContext(r.Context())
		err := deps.ProfilesService.DeleteCodeforcesProfile(r.Context(), userID)
		if err != nil {
			switch {
			case errors.Is(err, profiles.ErrCodeforcesProfileMissing):
				respondError(w, http.StatusNotFound, "codeforces profile is not connected")
			default:
				respondError(w, http.StatusBadRequest, err.Error())
			}
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func handleSyncCodeforcesProfile(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.Sync == nil {
			respondError(w, http.StatusInternalServerError, "sync service is not configured")
			return
		}

		userID, _ := auth.UserIDFromContext(r.Context())
		result, err := deps.Sync.SyncCodeforcesProfile(r.Context(), userID)
		if err != nil {
			switch {
			case errors.Is(err, profiles.ErrCodeforcesProfileMissing):
				respondError(w, http.StatusNotFound, "codeforces profile is not connected")
			case errors.Is(err, codeforces.ErrProfileNotFound):
				respondError(w, http.StatusNotFound, "codeforces profile was not found")
			default:
				respondError(w, http.StatusBadGateway, err.Error())
			}
			return
		}

		respondJSON(w, http.StatusOK, result)
	}
}
