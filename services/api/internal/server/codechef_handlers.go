package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/auth"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/codechef"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/profiles"
)

type createCodeChefProfileRequest struct {
	Handle string `json:"handle"`
}

type updateCodeChefProfileRequest struct {
	Handle string `json:"handle"`
}

func handleCreateCodeChefProfile(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.ProfilesService == nil {
			respondError(w, http.StatusInternalServerError, "profile service is not configured")
			return
		}

		userID, _ := auth.UserIDFromContext(r.Context())
		var request createCodeChefProfileRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			respondError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}

		profile, err := deps.ProfilesService.CreateCodeChefProfile(r.Context(), userID, request.Handle)
		if err != nil {
			switch {
			case errors.Is(err, profiles.ErrCodeChefProfileExists):
				respondError(w, http.StatusConflict, "codechef profile already connected")
			default:
				respondError(w, http.StatusBadRequest, err.Error())
			}
			return
		}

		respondJSON(w, http.StatusCreated, profile)
	}
}

func handleUpdateCodeChefProfile(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.ProfilesService == nil {
			respondError(w, http.StatusInternalServerError, "profile service is not configured")
			return
		}

		userID, _ := auth.UserIDFromContext(r.Context())
		var request updateCodeChefProfileRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			respondError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}

		profile, err := deps.ProfilesService.UpdateCodeChefProfile(r.Context(), userID, request.Handle)
		if err != nil {
			switch {
			case errors.Is(err, profiles.ErrCodeChefProfileMissing):
				respondError(w, http.StatusNotFound, "codechef profile is not connected")
			default:
				respondError(w, http.StatusBadRequest, err.Error())
			}
			return
		}

		respondJSON(w, http.StatusOK, profile)
	}
}

func handleDeleteCodeChefProfile(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.ProfilesService == nil {
			respondError(w, http.StatusInternalServerError, "profile service is not configured")
			return
		}

		userID, _ := auth.UserIDFromContext(r.Context())
		err := deps.ProfilesService.DeleteCodeChefProfile(r.Context(), userID)
		if err != nil {
			switch {
			case errors.Is(err, profiles.ErrCodeChefProfileMissing):
				respondError(w, http.StatusNotFound, "codechef profile is not connected")
			default:
				respondError(w, http.StatusBadRequest, err.Error())
			}
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func handleSyncCodeChefProfile(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.Sync == nil {
			respondError(w, http.StatusInternalServerError, "sync service is not configured")
			return
		}

		userID, _ := auth.UserIDFromContext(r.Context())
		result, err := deps.Sync.SyncCodeChefProfile(r.Context(), userID)
		if err != nil {
			switch {
			case errors.Is(err, profiles.ErrCodeChefProfileMissing):
				respondError(w, http.StatusNotFound, "codechef profile is not connected")
			case errors.Is(err, codechef.ErrProfileNotFound):
				respondError(w, http.StatusNotFound, "codechef profile was not found")
			default:
				respondError(w, http.StatusBadGateway, err.Error())
			}
			return
		}

		respondJSON(w, http.StatusOK, result)
	}
}
