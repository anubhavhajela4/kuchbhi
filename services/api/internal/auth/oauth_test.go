package auth

import (
	"net/url"
	"testing"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/config"
)

func TestOAuthAuthURLStoresOnlyAllowedRedirectOrigin(t *testing.T) {
	provider := NewProvider("test-secret")
	service := NewOAuthService(config.Config{
		APIPublicBaseURL:   "http://localhost:8081",
		WebBaseURL:         "http://localhost:3000",
		CORSAllowedOrigins: "http://localhost:3000,http://localhost:3001",
	}, nil, provider)

	authURL, err := service.GetAuthURL("google", "http://localhost:3001/custom-path?x=1", true)
	if err != nil {
		t.Fatalf("GetAuthURL returned error: %v", err)
	}

	state := oauthStateFromURL(t, authURL)
	redirectURL, rememberMe, err := provider.ValidateOAuthState(state, "google")
	if err != nil {
		t.Fatalf("ValidateOAuthState returned error: %v", err)
	}
	if redirectURL != "http://localhost:3001" {
		t.Fatalf("redirectURL = %q, want origin only", redirectURL)
	}
	if !rememberMe {
		t.Fatal("rememberMe = false, want true")
	}
}

func TestOAuthAuthURLRejectsUntrustedRedirectOrigin(t *testing.T) {
	service := NewOAuthService(config.Config{
		APIPublicBaseURL:   "http://localhost:8081",
		WebBaseURL:         "http://localhost:3000",
		CORSAllowedOrigins: "http://localhost:3000",
	}, nil, NewProvider("test-secret"))

	if _, err := service.GetAuthURL("google", "https://attacker.example", false); err == nil {
		t.Fatal("expected untrusted redirect origin to be rejected")
	}
}

func TestOAuthAuthURLFallsBackToConfiguredWebBaseURL(t *testing.T) {
	provider := NewProvider("test-secret")
	service := NewOAuthService(config.Config{
		APIPublicBaseURL: "http://localhost:8081",
		WebBaseURL:       "http://localhost:3000",
	}, nil, provider)

	authURL, err := service.GetAuthURL("github", "", false)
	if err != nil {
		t.Fatalf("GetAuthURL returned error: %v", err)
	}

	state := oauthStateFromURL(t, authURL)
	redirectURL, rememberMe, err := provider.ValidateOAuthState(state, "github")
	if err != nil {
		t.Fatalf("ValidateOAuthState returned error: %v", err)
	}
	if redirectURL != "http://localhost:3000" {
		t.Fatalf("redirectURL = %q, want configured web origin", redirectURL)
	}
	if rememberMe {
		t.Fatal("rememberMe = true, want false")
	}
}

func oauthStateFromURL(t *testing.T, rawURL string) string {
	t.Helper()

	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("parse auth url: %v", err)
	}
	state := parsed.Query().Get("state")
	if state == "" {
		t.Fatal("auth url did not include state")
	}

	return state
}
