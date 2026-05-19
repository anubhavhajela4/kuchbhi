package server

import (
	"context"
	"net/http"
	"strings"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/auth"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/profiles"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/queue"
	"github.com/go-chi/chi/v5"
)

func enqueueProfileSync(ctx context.Context, w http.ResponseWriter, deps Dependencies, profile *profiles.ConnectedProfile) bool {
	if deps.SyncQueue == nil {
		respondError(w, http.StatusInternalServerError, "sync queue is not configured")
		return false
	}
	if profile == nil {
		respondError(w, http.StatusNotFound, "profile is not connected")
		return false
	}

	job, err := deps.SyncQueue.EnqueueProfileSync(ctx, *profile)
	if err != nil {
		if deps.Logger != nil {
			deps.Logger.Error("failed to queue profile sync", "error", err, "profileID", profile.ID, "platform", profile.Platform)
		}
		respondError(w, http.StatusInternalServerError, "failed to queue profile sync")
		return false
	}

	respondJSON(w, http.StatusAccepted, queue.EnqueueSyncResponse{
		JobID:              job.ID,
		ConnectedProfileID: profile.ID,
		Platform:           profile.Platform,
		Status:             job.Status,
		Message:            "profile sync queued",
	})
	return true
}

func handleGetSyncJob(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.SyncQueue == nil {
			respondError(w, http.StatusInternalServerError, "sync queue is not configured")
			return
		}

		jobID := strings.TrimSpace(chi.URLParam(r, "jobID"))
		if jobID == "" {
			respondError(w, http.StatusBadRequest, "sync job id is required")
			return
		}

		userID, _ := auth.UserIDFromContext(r.Context())
		job, err := deps.SyncQueue.GetProfileSyncJob(r.Context(), userID, jobID)
		if err != nil {
			if deps.Logger != nil {
				deps.Logger.Error("failed to load profile sync job", "error", err, "jobID", jobID, "userID", userID)
			}
			respondError(w, http.StatusInternalServerError, "failed to load sync job")
			return
		}
		if job == nil {
			respondError(w, http.StatusNotFound, "sync job not found")
			return
		}

		respondJSON(w, http.StatusOK, job)
	}
}
