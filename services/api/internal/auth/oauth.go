package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/config"
	"github.com/anubhavhajela4/kuchbhi/services/api/internal/db/generated"
	"github.com/google/uuid"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
	"golang.org/x/oauth2/google"
)

type OAuthService struct {
	githubConfig *oauth2.Config
	googleConfig *oauth2.Config
	queries      *generated.Queries
	provider     *Provider
}

func NewOAuthService(cfg config.Config, queries *generated.Queries, provider *Provider) *OAuthService {
	return &OAuthService{
		githubConfig: &oauth2.Config{
			ClientID:     cfg.GithubClientID,
			ClientSecret: cfg.GithubClientSecret,
			Endpoint:     github.Endpoint,
			Scopes:       []string{"user:email"},
			RedirectURL:  fmt.Sprintf("%s/auth/oauth/github/callback", cfg.APIPublicBaseURL),
		},
		googleConfig: &oauth2.Config{
			ClientID:     cfg.GoogleClientID,
			ClientSecret: cfg.GoogleClientSecret,
			Endpoint:     google.Endpoint,
			Scopes:       []string{"https://www.googleapis.com/auth/userinfo.email"},
			RedirectURL:  fmt.Sprintf("%s/auth/oauth/google/callback", cfg.APIPublicBaseURL),
		},
		queries:  queries,
		provider: provider,
	}
}

func (s *OAuthService) GetAuthURL(provider string, redirectURL string) (string, error) {
	state, err := s.provider.GenerateOAuthState(provider, redirectURL)
	if err != nil {
		return "", err
	}

	switch provider {
	case "github":
		return s.githubConfig.AuthCodeURL(state), nil
	case "google":
		return s.googleConfig.AuthCodeURL(state), nil
	default:
		return "", errors.New("unsupported provider")
	}
}

func (s *OAuthService) HandleCallback(ctx context.Context, provider, code, state string) (string, string, error) {
	redirectURL, err := s.provider.ValidateOAuthState(state, provider)
	if err != nil {
		return "", "", err
	}

	var conf *oauth2.Config
	switch provider {
	case "github":
		conf = s.githubConfig
	case "google":
		conf = s.googleConfig
	default:
		return "", errors.New("unsupported provider")
	}

	token, err := conf.Exchange(ctx, code)
	if err != nil {
		return "", err
	}

	client := conf.Client(ctx, token)
	email, externalID, err := s.getUserInfo(ctx, provider, client)
	if err != nil {
		return "", err
	}

	// Find or Create User
	var user generated.User
	if provider == "github" {
		user, err = s.queries.GetUserByGithubID(ctx, &externalID)
	} else {
		user, err = s.queries.GetUserByGoogleID(ctx, &externalID)
	}

	if err != nil {
		// Create new user with social identity
		username := usernameFromEmail(email)
		params := generated.UpsertUserParams{
			ID:         uuid.New().String(),
			Email:      email,
			Username:   username,
			IsVerified: true, // OAuth users are automatically verified
		}
		if provider == "github" {
			params.GithubID = &externalID
		} else {
			params.GoogleID = &externalID
		}

		user, err = s.queries.UpsertUser(ctx, params)
		if err != nil {
			return "", err
		}
	}

	tokenString, err := s.provider.GenerateToken(user.ID)
	return tokenString, redirectURL, err
}

func (s *OAuthService) getUserInfo(ctx context.Context, provider string, client *http.Client) (string, string, error) {
	if provider == "github" {
		resp, err := client.Get("https://api.github.com/user")
		if err != nil {
			return "", "", err
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return "", "", fmt.Errorf("github user info request failed with status %d", resp.StatusCode)
		}
		var res struct {
			ID    int    `json:"id"`
			Email string `json:"email"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
			return "", "", fmt.Errorf("decode github user info: %w", err)
		}

		email := res.Email
		// GitHub users with private emails return null — fetch from /user/emails
		if email == "" {
			emailResp, err := client.Get("https://api.github.com/user/emails")
			if err == nil {
				defer emailResp.Body.Close()
				if emailResp.StatusCode < 200 || emailResp.StatusCode >= 300 {
					return "", "", fmt.Errorf("github email request failed with status %d", emailResp.StatusCode)
				}
				var emails []struct {
					Email    string `json:"email"`
					Primary  bool   `json:"primary"`
					Verified bool   `json:"verified"`
				}
				if err := json.NewDecoder(emailResp.Body).Decode(&emails); err != nil {
					return "", "", fmt.Errorf("decode github emails: %w", err)
				}
				for _, e := range emails {
					if e.Primary && e.Verified {
						email = e.Email
						break
					}
				}
			}
		}
		if email == "" || res.ID == 0 {
			return "", "", fmt.Errorf("github user info missing verified email or id")
		}

		return email, fmt.Sprintf("%d", res.ID), nil
	}

	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", "", fmt.Errorf("google user info request failed with status %d", resp.StatusCode)
	}
	var res struct {
		ID            string `json:"id"`
		Email         string `json:"email"`
		VerifiedEmail bool   `json:"verified_email"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return "", "", fmt.Errorf("decode google user info: %w", err)
	}
	if res.Email == "" || res.ID == "" {
		return "", "", fmt.Errorf("google user info missing email or id")
	}
	if !res.VerifiedEmail {
		return "", "", fmt.Errorf("google user info email is not verified")
	}

	return res.Email, res.ID, nil
}
