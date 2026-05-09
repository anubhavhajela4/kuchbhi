package server

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/auth"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/profiles"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/rs/cors"
)

type Dependencies struct {
	Logger          *slog.Logger
	AuthMiddleware  *auth.Middleware
	AuthService     *auth.Service
	OAuthService    *auth.OAuthService
	ProfilesService *profiles.Service
}

func NewRouter(deps Dependencies) http.Handler {
	r := chi.NewRouter()

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://localhost:3001"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	})
	r.Use(c.Handler)

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		respondJSON(w, http.StatusOK, map[string]string{
			"status": "ok",
		})
	})

	// Public Auth Routes
	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", handleRegister(deps))
		r.Post("/login", handleLogin(deps))
		r.Post("/verify", handleVerify(deps))

		// OAuth Routes
		r.Get("/oauth/{provider}", handleOAuthLogin(deps))
		r.Get("/oauth/{provider}/callback", handleOAuthCallback(deps))
	})

	// Protected Routes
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
	})

	return r
}

func handleRegister(deps Dependencies) http.HandlerFunc {
	type request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if err := deps.AuthService.Register(r.Context(), req.Email, req.Password); err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
		respondJSON(w, http.StatusCreated, map[string]string{"message": "verification code sent"})
	}
}

func handleLogin(deps Dependencies) http.HandlerFunc {
	type request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		token, err := deps.AuthService.Login(r.Context(), req.Email, req.Password)
		if err != nil {
			respondError(w, http.StatusUnauthorized, err.Error())
			return
		}
		respondJSON(w, http.StatusOK, map[string]string{"token": token})
	}
}

func handleVerify(deps Dependencies) http.HandlerFunc {
	type request struct {
		Email string `json:"email"`
		Code  string `json:"code"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		token, err := deps.AuthService.VerifyOTP(r.Context(), req.Email, req.Code)
		if err != nil {
			respondError(w, http.StatusUnauthorized, err.Error())
			return
		}
		respondJSON(w, http.StatusOK, map[string]string{"token": token, "message": "email verified"})
	}
}

func handleOAuthLogin(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		provider := chi.URLParam(r, "provider")
		url, err := deps.OAuthService.GetAuthURL(provider)
		if err != nil {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		http.Redirect(w, r, url, http.StatusTemporaryRedirect)
	}
}

func handleOAuthCallback(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		provider := chi.URLParam(r, "provider")
		code := r.URL.Query().Get("code")
		
		token, err := deps.OAuthService.HandleCallback(r.Context(), provider, code)
		if err != nil {
			deps.Logger.Error("OAuth callback failed", "error", err, "provider", provider)
			http.Redirect(w, r, "http://localhost:3000/?error=oauth_failed", http.StatusTemporaryRedirect)
			return
		}

		// Redirect back to frontend with the token
		// In production, you might use a more secure way to pass the token
		target := fmt.Sprintf("http://localhost:3000/dashboard?token=%s", token)
		http.Redirect(w, r, target, http.StatusTemporaryRedirect)
	}
}
