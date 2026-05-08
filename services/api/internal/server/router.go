package server

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/codeforces"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Dependencies struct {
	Logger              *slog.Logger
	CodeforcesClient    *codeforces.Client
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

	// Codeforces API endpoints
	r.Route("/api/cf", func(r chi.Router) {
		// GET /api/cf/user/{handle} - Get user profile info
		r.Get("/user/{handle}", func(w http.ResponseWriter, req *http.Request) {
			handle := chi.URLParam(req, "handle")
			if handle == "" {
				respondError(w, http.StatusBadRequest, "handle parameter is required")
				return
			}

			user, err := deps.CodeforcesClient.GetUser(handle)
			if err != nil {
				deps.Logger.Error("failed to fetch codeforces user", "error", err, "handle", handle)
				respondError(w, http.StatusInternalServerError, err.Error())
				return
			}

			respondJSON(w, http.StatusOK, user)
		})

		// GET /api/cf/submissions/{handle} - Get user submissions
		r.Get("/submissions/{handle}", func(w http.ResponseWriter, req *http.Request) {
			handle := chi.URLParam(req, "handle")
			if handle == "" {
				respondError(w, http.StatusBadRequest, "handle parameter is required")
				return
			}

			// Optional query param for count
			countStr := req.URL.Query().Get("count")
			count := 100
			if countStr != "" {
				if c, err := strconv.Atoi(countStr); err == nil {
					count = c
				}
			}

			submissions, err := deps.CodeforcesClient.GetSubmissions(handle, count)
			if err != nil {
				deps.Logger.Error("failed to fetch codeforces submissions", "error", err, "handle", handle)
				respondError(w, http.StatusInternalServerError, err.Error())
				return
			}

			respondJSON(w, http.StatusOK, map[string]interface{}{
				"handle":      handle,
				"count":       len(submissions),
				"submissions": submissions,
			})
		})
	})

	return r
}
