package server

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/auth"
	"github.com/go-chi/chi/v5"
)

func handleTodayStudyPlan(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.Planner == nil {
			respondError(w, http.StatusInternalServerError, "study plan service is not configured")
			return
		}

		userID, _ := auth.UserIDFromContext(r.Context())
		result, err := deps.Planner.Today(r.Context(), userID)
		if err != nil {
			deps.Logger.Error("failed to build study plan", "error", err, "userID", userID)
			respondError(w, http.StatusInternalServerError, "failed to load study plan")
			return
		}

		respondJSON(w, http.StatusOK, result)
	}
}

func handleStudyPlanTopic(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.Planner == nil {
			respondError(w, http.StatusInternalServerError, "study plan service is not configured")
			return
		}

		userID, _ := auth.UserIDFromContext(r.Context())
		result, err := deps.Planner.Topic(r.Context(), userID)
		if err != nil {
			deps.Logger.Error("failed to build study plan topic", "error", err, "userID", userID)
			respondError(w, http.StatusInternalServerError, "failed to load study plan topic")
			return
		}

		respondJSON(w, http.StatusOK, result)
	}
}

func handleStudyPlanQuestions(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.Planner == nil {
			respondError(w, http.StatusInternalServerError, "study plan service is not configured")
			return
		}

		userID, _ := auth.UserIDFromContext(r.Context())
		result, err := deps.Planner.Questions(r.Context(), userID)
		if err != nil {
			deps.Logger.Error("failed to build study plan questions", "error", err, "userID", userID)
			respondError(w, http.StatusInternalServerError, "failed to load study plan questions")
			return
		}

		respondJSON(w, http.StatusOK, result)
	}
}

func handleStudyPlanVideos(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.Planner == nil {
			respondError(w, http.StatusInternalServerError, "study plan service is not configured")
			return
		}

		userID, _ := auth.UserIDFromContext(r.Context())
		result, err := deps.Planner.Videos(r.Context(), userID)
		if err != nil {
			deps.Logger.Error("failed to build study plan videos", "error", err, "userID", userID)
			respondError(w, http.StatusInternalServerError, "failed to load study plan videos")
			return
		}

		respondJSON(w, http.StatusOK, result)
	}
}

func handleStudyPlanHistory(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.Planner == nil {
			respondError(w, http.StatusInternalServerError, "study plan service is not configured")
			return
		}

		days := 7
		if rawDays := r.URL.Query().Get("days"); rawDays != "" {
			parsed, err := strconv.Atoi(rawDays)
			if err != nil || parsed <= 0 || parsed > 30 {
				respondError(w, http.StatusBadRequest, "days must be between 1 and 30")
				return
			}
			days = parsed
		}

		userID, _ := auth.UserIDFromContext(r.Context())
		result, err := deps.Planner.History(r.Context(), userID, days)
		if err != nil {
			deps.Logger.Error("failed to load study plan history", "error", err, "userID", userID)
			respondError(w, http.StatusInternalServerError, "failed to load study plan history")
			return
		}

		respondJSON(w, http.StatusOK, result)
	}
}

func handleStudyPlanCompletion(deps Dependencies) http.HandlerFunc {
	type request struct {
		Completed bool `json:"completed"`
	}

	return func(w http.ResponseWriter, r *http.Request) {
		if deps.Planner == nil {
			respondError(w, http.StatusInternalServerError, "study plan service is not configured")
			return
		}

		itemID := chi.URLParam(r, "itemID")
		if itemID == "" {
			respondError(w, http.StatusBadRequest, "study plan item id is required")
			return
		}

		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		userID, _ := auth.UserIDFromContext(r.Context())
		result, err := deps.Planner.SetCompletion(r.Context(), userID, itemID, req.Completed)
		if err != nil {
			deps.Logger.Error("failed to update study plan completion", "error", err, "userID", userID, "itemID", itemID)
			respondError(w, http.StatusInternalServerError, "failed to update study plan completion")
			return
		}

		respondJSON(w, http.StatusOK, result)
	}
}
