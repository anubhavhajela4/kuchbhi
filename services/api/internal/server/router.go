package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/auth"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/profiles"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Dependencies struct {
	Logger          *slog.Logger
	AuthMiddleware  *auth.Middleware
	ProfilesService *profiles.Service
}

func NewRouter(deps Dependencies) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		respondJSON(w, http.StatusOK, map[string]string{
			"status": "ok",
		})
	})

	r.Group(func(r chi.Router) {
		r.Use(deps.AuthMiddleware.Authenticate)

		r.Get("/me", func(w http.ResponseWriter, r *http.Request) {
			userID, _ := auth.UserIDFromContext(r.Context())

			profiles, err := deps.ProfilesService.List(r.Context(), userID)
			if err != nil {
				deps.Logger.Error("failed to list profiles", "error", err, "userID", userID)
				respondError(w, http.StatusInternalServerError, "failed to fetch user profiles")
				return
			}

			respondJSON(w, http.StatusOK, map[string]interface{}{
				"id":       userID,
				"profiles": profiles,
			})
		})

		r.Post("/profiles", func(w http.ResponseWriter, r *http.Request) {
			// In a real app, you'd parse platform/handle from request body
			// For this task, we just show how it connects
			respondError(w, http.StatusNotImplemented, "upsert profile body parsing not implemented yet")
		})
	})

	return r
}
