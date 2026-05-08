package server

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/platforms/codechef"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Dependencies struct {
	Logger         *slog.Logger
	CodeChefClient *codechef.Client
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

	r.Route("/api/codechef", func(r chi.Router) {
		r.Get("/user/{handle}", func(w http.ResponseWriter, req *http.Request) {
			handle := chi.URLParam(req, "handle")
			if handle == "" {
				respondError(w, http.StatusBadRequest, "handle parameter is required")
				return
			}

			profile, err := deps.CodeChefClient.GetProfile(req.Context(), handle)
			if err != nil {
				deps.Logger.Error("failed to fetch codechef profile", "error", err, "handle", handle)
				respondError(w, http.StatusBadGateway, err.Error())
				return
			}

			respondJSON(w, http.StatusOK, profile)
		})

		r.Get("/recent/{handle}", func(w http.ResponseWriter, req *http.Request) {
			handle := chi.URLParam(req, "handle")
			if handle == "" {
				respondError(w, http.StatusBadRequest, "handle parameter is required")
				return
			}

			page := 1
			if pageValue := req.URL.Query().Get("page"); pageValue != "" {
				parsedPage, err := strconv.Atoi(pageValue)
				if err != nil || parsedPage <= 0 {
					respondError(w, http.StatusBadRequest, "page must be a positive integer")
					return
				}
				page = parsedPage
			}

			recent, err := deps.CodeChefClient.GetRecentActivity(req.Context(), handle, page)
			if err != nil {
				deps.Logger.Error("failed to fetch codechef recent activity", "error", err, "handle", handle, "page", page)
				respondError(w, http.StatusBadGateway, err.Error())
				return
			}

			respondJSON(w, http.StatusOK, recent)
		})
	})

	return r
}
