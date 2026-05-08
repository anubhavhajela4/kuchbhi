package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/profiles"
	profilesync "github.com/anubhavhajela4/kuchbhi/services/api/internal/sync"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Dependencies struct {
	Logger   *slog.Logger
	Profiles *profiles.Service
	Sync     *profilesync.Service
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

	r.Get("/me", func(w http.ResponseWriter, r *http.Request) {
		_ = deps
		respondError(w, http.StatusNotImplemented, "auth is not wired yet")
	})

	r.Post("/profiles/leetcode", handleCreateLeetCodeProfile(deps))
	r.Patch("/profiles/leetcode", handleUpdateLeetCodeProfile(deps))
	r.Delete("/profiles/leetcode", handleDeleteLeetCodeProfile(deps))
	r.Post("/profiles/leetcode/sync", handleSyncLeetCodeProfile(deps))

	return r
}
