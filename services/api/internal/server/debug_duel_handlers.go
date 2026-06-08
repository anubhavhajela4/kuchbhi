package server

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/auth"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/debugduel"
	"github.com/go-chi/chi/v5"
)

func handleDebugDuelChallenges(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.DebugDuel == nil {
			respondError(w, http.StatusInternalServerError, "debug duel service is not configured")
			return
		}
		challenges, err := deps.DebugDuel.ListChallenges(r.Context())
		if err != nil {
			respondError(w, http.StatusInternalServerError, "failed to load debug duel challenges")
			return
		}
		respondJSON(w, http.StatusOK, map[string]any{"challenges": challenges})
	}
}

func handleDebugDuelState(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.DebugDuel == nil {
			respondError(w, http.StatusInternalServerError, "debug duel service is not configured")
			return
		}
		userID, _ := auth.UserIDFromContext(r.Context())
		event, queue, match, err := deps.DebugDuel.CurrentState(r.Context(), userID)
		if err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
		respondJSON(w, http.StatusOK, map[string]any{
			"event": event,
			"queue": queue,
			"match": match,
		})
	}
}

func handleDebugDuelLeaderboard(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.DebugDuel == nil {
			respondError(w, http.StatusInternalServerError, "debug duel service is not configured")
			return
		}
		entries, err := deps.DebugDuel.Leaderboard(r.Context(), 25)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "failed to load debug duel leaderboard")
			return
		}
		respondJSON(w, http.StatusOK, map[string]any{"entries": entries})
	}
}

func handleDebugDuelJoinQueue(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.DebugDuel == nil {
			respondError(w, http.StatusInternalServerError, "debug duel service is not configured")
			return
		}
		userID, _ := auth.UserIDFromContext(r.Context())
		var req debugduel.JoinQueueRequest
		if err := decodeRequest(r, &req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		req.Language = strings.TrimSpace(req.Language)
		result, err := deps.DebugDuel.JoinQueue(r.Context(), userID, req)
		if err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
		respondJSON(w, http.StatusOK, result)
	}
}

func handleDebugDuelLeaveQueue(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.DebugDuel == nil {
			respondError(w, http.StatusInternalServerError, "debug duel service is not configured")
			return
		}
		userID, _ := auth.UserIDFromContext(r.Context())
		if err := deps.DebugDuel.LeaveQueue(r.Context(), userID); err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
		respondJSON(w, http.StatusOK, map[string]string{"status": "left"})
	}
}

func handleDebugDuelMatch(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.DebugDuel == nil {
			respondError(w, http.StatusInternalServerError, "debug duel service is not configured")
			return
		}
		userID, _ := auth.UserIDFromContext(r.Context())
		matchID := chi.URLParam(r, "matchID")
		snapshot, err := deps.DebugDuel.GetMatchForUser(r.Context(), userID, matchID)
		if err != nil || snapshot == nil {
			respondError(w, http.StatusNotFound, "match not found")
			return
		}
		respondJSON(w, http.StatusOK, snapshot)
	}
}

func handleDebugDuelSubmit(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.DebugDuel == nil {
			respondError(w, http.StatusInternalServerError, "debug duel service is not configured")
			return
		}
		userID, _ := auth.UserIDFromContext(r.Context())
		matchID := chi.URLParam(r, "matchID")
		var req debugduel.SubmitRequest
		if err := decodeRequest(r, &req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		result, err := deps.DebugDuel.Submit(r.Context(), userID, matchID, req)
		if err != nil {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondJSON(w, http.StatusOK, result)
	}
}

func handleDebugDuelWebSocket(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.DebugDuel == nil {
			respondError(w, http.StatusServiceUnavailable, "debug duel service is not configured")
			return
		}
		if deps.AuthProvider == nil {
			respondError(w, http.StatusServiceUnavailable, "auth provider is not configured")
			return
		}
		if !isAllowedDebugDuelOrigin(r.Header.Get("Origin"), deps.Config.CORSAllowedOrigins) {
			respondError(w, http.StatusForbidden, "websocket origin is not allowed")
			return
		}
		token := strings.TrimSpace(r.URL.Query().Get("access_token"))
		if token == "" {
			respondError(w, http.StatusUnauthorized, "missing access token")
			return
		}
		userID, err := deps.AuthProvider.ValidateToken(token)
		if err != nil {
			respondError(w, http.StatusUnauthorized, err.Error())
			return
		}
		matchID := chi.URLParam(r, "matchID")
		if err := deps.DebugDuel.HandleWebSocket(w, r, userID); err != nil {
			if deps.Logger != nil {
				deps.Logger.Error("debug duel websocket failed", "error", err, "matchID", matchID, "userID", userID)
			}
		}
	}
}

func decodeRequest(r *http.Request, target any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(target)
}

func isAllowedDebugDuelOrigin(origin string, allowedOrigins string) bool {
	origin = strings.TrimRight(strings.TrimSpace(origin), "/")
	if origin == "" {
		return true
	}
	for _, allowed := range strings.Split(allowedOrigins, ",") {
		allowed = strings.TrimRight(strings.TrimSpace(allowed), "/")
		if allowed == "*" || strings.EqualFold(origin, allowed) {
			return true
		}
	}
	return false
}
