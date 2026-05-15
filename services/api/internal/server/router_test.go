package server

import (
	"net/url"
	"testing"
)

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
