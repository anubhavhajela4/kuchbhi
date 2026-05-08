package server

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/admin"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/profiles"
	profilesync "github.com/anubhavhajela4/kuchbhi/services/api/internal/sync"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Dependencies struct {
	Admin      *admin.Service
	AdminToken string
	Logger     *slog.Logger
	Profiles   *profiles.Service
	Sync       *profilesync.Service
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

	r.Get("/admin", handleAdminPage())
	r.Get("/admin/api/tables", handleAdminListTables(deps))
	r.Get("/admin/api/tables/{table}/rows", handleAdminReadTable(deps))

	return r
}
