package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/admin"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/analysis"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/auth"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/comparison"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/config"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/dashboard"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/debugduel"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/planner"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/profiles"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/queue"
	profilesync "github.com/anubhavhajela4/kuchbhi/services/api/internal/sync"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/rs/cors"
)

type Dependencies struct {
	Admin           *admin.Service
	AdminToken      string
	Analysis        *analysis.Service
	Comparison      *comparison.Handler
	Logger          *slog.Logger
	Config          config.Config
	AuthMiddleware  *auth.Middleware
	AuthService     *auth.Service
	Dashboard       *dashboard.Service
	DebugDuel       *debugduel.Service
	OAuthService    *auth.OAuthService
	Planner         *planner.Service
	ProfilesService *profiles.Service
	SyncQueue       *queue.Repository
	Sync            *profilesync.Service
	AuthProvider    *auth.Provider
}

func NewRouter(deps Dependencies) http.Handler {
	r := chi.NewRouter()

	c := cors.New(cors.Options{
		AllowedOrigins:   splitCSV(deps.Config.CORSAllowedOrigins),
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
	r.Use(timeoutExceptDebugDuelWebSocket(120 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		respondJSON(w, http.StatusOK, map[string]string{
			"status": "ok",
		})
	})

	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", handleRegister(deps))
		r.Post("/login", handleLogin(deps))
		r.Post("/verify", handleVerify(deps))
		r.Post("/forgot-password", handleForgotPassword(deps))
		r.Post("/reset-password", handleResetPassword(deps))
		r.Post("/logout", handleLogout(deps))
		r.Get("/oauth/{provider}", handleOAuthLogin(deps))
		r.Get("/oauth/{provider}/callback", handleOAuthCallback(deps))
	})

	r.Group(func(r chi.Router) {
		r.Use(deps.AuthMiddleware.Authenticate)

		r.Get("/me", handleCurrentUser(deps))
		r.Get("/dashboard", handleDashboard(deps))
		r.Get("/profiles", handleListProfiles(deps))
		r.Post("/profiles/codechef", handleCreateCodeChefProfile(deps))
		r.Patch("/profiles/codechef", handleUpdateCodeChefProfile(deps))
		r.Delete("/profiles/codechef", handleDeleteCodeChefProfile(deps))
		r.Post("/profiles/codechef/sync", handleSyncCodeChefProfile(deps))
		r.Post("/profiles/codeforces", handleCreateCodeforcesProfile(deps))
		r.Patch("/profiles/codeforces", handleUpdateCodeforcesProfile(deps))
		r.Delete("/profiles/codeforces", handleDeleteCodeforcesProfile(deps))
		r.Post("/profiles/codeforces/sync", handleSyncCodeforcesProfile(deps))
		r.Post("/profiles/leetcode", handleCreateLeetCodeProfile(deps))
		r.Patch("/profiles/leetcode", handleUpdateLeetCodeProfile(deps))
		r.Delete("/profiles/leetcode", handleDeleteLeetCodeProfile(deps))
		r.Post("/profiles/leetcode/sync", handleSyncLeetCodeProfile(deps))
		r.Get("/sync-jobs/{jobID}", handleGetSyncJob(deps))
		r.Get("/analysis/profile", handleProfileAnalysis(deps))
		r.Get("/flex-card", handleFlexCard(deps))
		r.Get("/analysis/codeforces/tags", handleCodeforcesTags(deps))
		r.Get("/analysis/codeforces/solved-problems", handleCodeforcesSolvedProblems(deps))
		r.Get("/analysis/codeforces/summary", handleCodeforcesSummary(deps))
		r.Get("/compare", deps.Comparison.Compare)
		r.Get("/study-plan/today", handleTodayStudyPlan(deps))
		r.Get("/study-plan/topic", handleStudyPlanTopic(deps))
		r.Get("/study-plan/questions", handleStudyPlanQuestions(deps))
		r.Get("/study-plan/videos", handleStudyPlanVideos(deps))
		r.Get("/study-plan/history", handleStudyPlanHistory(deps))
		r.Patch("/study-plan/questions/{itemID}/completion", handleStudyPlanCompletion(deps))
		r.Route("/debug-duel", func(r chi.Router) {
			r.Get("/state", handleDebugDuelState(deps))
			r.Get("/challenges", handleDebugDuelChallenges(deps))
			r.Get("/leaderboard", handleDebugDuelLeaderboard(deps))
			r.Post("/queue", handleDebugDuelJoinQueue(deps))
			r.Delete("/queue", handleDebugDuelLeaveQueue(deps))
			r.Get("/matches/{matchID}", handleDebugDuelMatch(deps))
			r.Post("/matches/{matchID}/submit", handleDebugDuelSubmit(deps))
		})
	})

	r.Get("/debug-duel/ws/{matchID}", handleDebugDuelWebSocket(deps))

	r.Get("/admin", handleAdminPage())
	r.Get("/admin/api/tables", handleAdminListTables(deps))
	r.Get("/admin/api/tables/{table}/rows", handleAdminReadTable(deps))

	return r
}

func timeoutExceptDebugDuelWebSocket(timeout time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		timed := middleware.Timeout(timeout)(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/debug-duel/ws/") {
				next.ServeHTTP(w, r)
				return
			}
			timed.ServeHTTP(w, r)
		})
	}
}

func handleCurrentUser(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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
	}
}

func handleDashboard(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := auth.UserIDFromContext(r.Context())
		response, err := deps.Dashboard.Get(r.Context(), userID)
		if err != nil {
			deps.Logger.Error("failed to build dashboard", "error", err, "userID", userID)
			respondError(w, http.StatusInternalServerError, "failed to load dashboard")
			return
		}

		respondJSON(w, http.StatusOK, response)
	}
}

func handleListProfiles(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, _ := auth.UserIDFromContext(r.Context())
		profiles, err := deps.ProfilesService.List(r.Context(), userID)
		if err != nil {
			deps.Logger.Error("failed to list profiles", "error", err, "userID", userID)
			respondError(w, http.StatusInternalServerError, "failed to fetch profiles")
			return
		}
		respondJSON(w, http.StatusOK, profiles)
	}
}

func handleRegister(deps Dependencies) http.HandlerFunc {
	type request struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if err := deps.AuthService.Register(r.Context(), req.Username, req.Email, req.Password); err != nil {
			if errors.Is(err, auth.ErrEmailAlreadyRegistered) {
				respondError(w, http.StatusConflict, err.Error())
				return
			}
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
		respondJSON(w, http.StatusCreated, map[string]string{"message": "verification code sent"})
	}
}

func handleLogin(deps Dependencies) http.HandlerFunc {
	type request struct {
		Email      string `json:"email"`
		Password   string `json:"password"`
		RememberMe bool   `json:"remember_me"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		token, err := deps.AuthService.Login(r.Context(), req.Email, req.Password, req.RememberMe)
		if err != nil {
			respondError(w, http.StatusUnauthorized, err.Error())
			return
		}
		respondJSON(w, http.StatusOK, map[string]string{"token": token})
	}
}

func handleVerify(deps Dependencies) http.HandlerFunc {
	type request struct {
		Email      string `json:"email"`
		Code       string `json:"code"`
		RememberMe bool   `json:"remember_me"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		token, err := deps.AuthService.VerifyOTP(r.Context(), req.Email, req.Code, req.RememberMe)
		if err != nil {
			respondError(w, http.StatusUnauthorized, err.Error())
			return
		}
		respondJSON(w, http.StatusOK, map[string]string{"token": token, "message": "email verified"})
	}
}

func handleForgotPassword(deps Dependencies) http.HandlerFunc {
	type request struct {
		Email string `json:"email"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if err := deps.AuthService.ForgotPassword(r.Context(), req.Email); err != nil {
			respondError(w, http.StatusInternalServerError, err.Error())
			return
		}
		// Always respond with 200 to prevent email enumeration
		respondJSON(w, http.StatusOK, map[string]string{"message": "if that email exists, a reset code has been sent"})
	}
}

func handleResetPassword(deps Dependencies) http.HandlerFunc {
	type request struct {
		Email       string `json:"email"`
		Code        string `json:"code"`
		NewPassword string `json:"new_password"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if err := deps.AuthService.ResetPassword(r.Context(), req.Email, req.Code, req.NewPassword); err != nil {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondJSON(w, http.StatusOK, map[string]string{"message": "password updated successfully"})
	}
}

func handleLogout(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, expiredAuthCookie(deps.Config))
		w.WriteHeader(http.StatusNoContent)
	}
}

func handleOAuthLogin(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		provider := chi.URLParam(r, "provider")
		redirectURL := r.URL.Query().Get("redirect_url")
		rememberMe := strings.EqualFold(r.URL.Query().Get("remember_me"), "true")
		url, err := deps.OAuthService.GetAuthURL(provider, redirectURL, rememberMe)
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
		state := r.URL.Query().Get("state")
		if code == "" || state == "" {
			http.Redirect(w, r, fmt.Sprintf("%s/?error=oauth_failed", deps.Config.WebBaseURL), http.StatusTemporaryRedirect)
			return
		}

		token, redirectURL, rememberMe, err := deps.OAuthService.HandleCallback(r.Context(), provider, code, state)
		if err != nil {
			deps.Logger.Error("OAuth callback failed", "error", err, "provider", provider)
			http.Redirect(w, r, fmt.Sprintf("%s/?error=oauth_failed", deps.Config.WebBaseURL), http.StatusTemporaryRedirect)
			return
		}

		http.SetCookie(w, authCookie(token, rememberMe, deps.Config))

		finalRedirectURL, err := buildOAuthDashboardRedirect(redirectURL, token)
		if err != nil {
			deps.Logger.Error("OAuth redirect URL build failed", "error", err, "provider", provider)
			http.Redirect(w, r, fmt.Sprintf("%s/?error=oauth_failed", deps.Config.WebBaseURL), http.StatusTemporaryRedirect)
			return
		}
		http.Redirect(w, r, finalRedirectURL, http.StatusTemporaryRedirect)
	}
}

func authCookie(token string, rememberMe bool, cfg config.Config) *http.Cookie {
	cookie := &http.Cookie{
		Name:     "auth_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteNoneMode,
		Secure:   cfg.Env != "local",
	}
	if rememberMe {
		cookie.MaxAge = int(auth.RememberedSessionDuration.Seconds())
	}

	return cookie
}

func expiredAuthCookie(cfg config.Config) *http.Cookie {
	cookie := authCookie("", false, cfg)
	cookie.MaxAge = -1
	cookie.Expires = time.Unix(0, 0)
	return cookie
}

func buildOAuthDashboardRedirect(baseURL string, token string) (string, error) {
	parsed, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}
	if parsed.Scheme == "" || parsed.Host == "" {
		return "", fmt.Errorf("invalid redirect base url")
	}

	parsed.Path = "/dashboard"
	parsed.RawQuery = ""
	parsed.Fragment = url.Values{"token": []string{token}}.Encode()
	return parsed.String(), nil
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			items = append(items, part)
		}
	}
	return items
}
