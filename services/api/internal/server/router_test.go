package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/auth"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/config"
)

func TestTimeoutExceptDebugDuelWebSocket(t *testing.T) {
	handler := timeoutExceptDebugDuelWebSocket(time.Minute)(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			_, hasDeadline := r.Context().Deadline()
			if hasDeadline {
				w.WriteHeader(http.StatusAccepted)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		},
	))

	normal := httptest.NewRecorder()
	handler.ServeHTTP(normal, httptest.NewRequest(http.MethodGet, "/health", nil))
	if normal.Code != http.StatusAccepted {
		t.Fatalf("normal request status = %d, want %d", normal.Code, http.StatusAccepted)
	}

	websocket := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/debug-duel/ws/match-id", nil)
	request = request.WithContext(context.Background())
	handler.ServeHTTP(websocket, request)
	if websocket.Code != http.StatusNoContent {
		t.Fatalf("websocket request status = %d, want %d", websocket.Code, http.StatusNoContent)
	}
}

func TestBuildOAuthDashboardRedirectPlacesTokenInFragment(t *testing.T) {
	redirectURL, err := buildOAuthDashboardRedirect("http://localhost:3000", "jwt-token")
	if err != nil {
		t.Fatalf("buildOAuthDashboardRedirect returned error: %v", err)
	}

	parsed, err := url.Parse(redirectURL)
	if err != nil {
		t.Fatalf("parse redirect url: %v", err)
	}
	if parsed.String() != "http://localhost:3000/dashboard#token=jwt-token" {
		t.Fatalf("redirectURL = %q", redirectURL)
	}
	if parsed.RawQuery != "" {
		t.Fatalf("token should not be placed in query string: %q", parsed.RawQuery)
	}
	if parsed.Fragment == "" {
		t.Fatal("expected token fragment")
	}
}

func TestAuthCookieUsesSessionLifetimeUnlessRemembered(t *testing.T) {
	sessionCookie := authCookie("jwt-token", false, config.Config{Env: "local"})
	if sessionCookie.MaxAge != 0 {
		t.Fatalf("session cookie MaxAge = %d, want 0", sessionCookie.MaxAge)
	}

	rememberedCookie := authCookie("jwt-token", true, config.Config{Env: "local"})
	expectedMaxAge := int(auth.RememberedSessionDuration.Seconds())
	if rememberedCookie.MaxAge != expectedMaxAge {
		t.Fatalf("remembered cookie MaxAge = %d, want %d", rememberedCookie.MaxAge, expectedMaxAge)
	}
}

func TestHandleLogoutExpiresOAuthCookie(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	response := httptest.NewRecorder()

	handleLogout(Dependencies{Config: config.Config{Env: "local"}})(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}

	cookies := response.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got %d cookies, want 1", len(cookies))
	}
	cookie := cookies[0]
	if cookie.Name != "auth_token" {
		t.Fatalf("cookie name = %q, want auth_token", cookie.Name)
	}
	if cookie.Value != "" {
		t.Fatalf("cookie value = %q, want empty", cookie.Value)
	}
	if cookie.MaxAge >= 0 {
		t.Fatalf("cookie MaxAge = %d, want negative expiration", cookie.MaxAge)
	}
}
