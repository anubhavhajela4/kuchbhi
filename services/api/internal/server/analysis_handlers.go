package server

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/analysis"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/auth"
)

type flexCardResponse struct {
	GeneratedAt string            `json:"generatedAt"`
	Card        analysis.FlexCard `json:"card"`
}

func handleProfileAnalysis(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.Analysis == nil {
			respondError(w, http.StatusInternalServerError, "analysis service is not configured")
			return
		}

		userID, _ := auth.UserIDFromContext(r.Context())
		result, err := deps.Analysis.GetProfileAnalysis(r.Context(), userID, r.URL.Query().Get("platform"))
		if err != nil {
			respondError(w, http.StatusInternalServerError, "failed to load profile analysis")
			return
		}

		respondJSON(w, http.StatusOK, result)
	}
}

func handleFlexCard(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.Analysis == nil {
			respondError(w, http.StatusInternalServerError, "analysis service is not configured")
			return
		}

		userID, _ := auth.UserIDFromContext(r.Context())
		result, err := deps.Analysis.GetProfileAnalysis(r.Context(), userID, "all")
		if err != nil {
			if deps.Logger != nil {
				deps.Logger.Error("failed to build flex card", "error", err, "userID", userID)
			}
			respondError(w, http.StatusInternalServerError, "failed to load flex card")
			return
		}

		respondJSON(w, http.StatusOK, flexCardResponse{
			GeneratedAt: result.GeneratedAt,
			Card:        result.FlexCard,
		})
	}
}

func handleCodeforcesTags(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.Analysis == nil {
			respondError(w, http.StatusInternalServerError, "analysis service is not configured")
			return
		}

		userID, _ := auth.UserIDFromContext(r.Context())
		limit := parsePositiveInt(r.URL.Query().Get("limit"), 20)
		result, err := deps.Analysis.GetCodeforcesTags(r.Context(), userID, limit)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "failed to load codeforces tag analysis")
			return
		}

		respondJSON(w, http.StatusOK, result)
	}
}

func handleCodeforcesSolvedProblems(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.Analysis == nil {
			respondError(w, http.StatusInternalServerError, "analysis service is not configured")
			return
		}

		userID, _ := auth.UserIDFromContext(r.Context())
		filters := analysis.SolvedProblemFilters{
			Tag:    strings.TrimSpace(r.URL.Query().Get("tag")),
			Limit:  parsePositiveInt(r.URL.Query().Get("limit"), 50),
			Offset: parsePositiveInt(r.URL.Query().Get("offset"), 0),
			Sort:   strings.TrimSpace(r.URL.Query().Get("sort")),
		}

		if ratingMin, ok := parseOptionalInt(r.URL.Query().Get("rating_min")); ok {
			filters.RatingMin = &ratingMin
		}
		if ratingMax, ok := parseOptionalInt(r.URL.Query().Get("rating_max")); ok {
			filters.RatingMax = &ratingMax
		}

		result, err := deps.Analysis.ListCodeforcesSolvedProblems(r.Context(), userID, filters)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "failed to load codeforces solved problems")
			return
		}

		respondJSON(w, http.StatusOK, result)
	}
}

func handleCodeforcesSummary(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.Analysis == nil {
			respondError(w, http.StatusInternalServerError, "analysis service is not configured")
			return
		}

		userID, _ := auth.UserIDFromContext(r.Context())
		result, err := deps.Analysis.GetCodeforcesSummary(r.Context(), userID)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "failed to load codeforces summary")
			return
		}

		respondJSON(w, http.StatusOK, result)
	}
}

func parseOptionalInt(value string) (int, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, false
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, false
	}

	return parsed, true
}
