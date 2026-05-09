package auth

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/lestrrat-go/jwx/v2/jwk"
)

type Middleware struct {
	jwksURL string
	issuer  string
}

func NewMiddleware(jwksURL, issuer string) *Middleware {
	return &Middleware{
		jwksURL: jwksURL,
		issuer:  issuer,
	}
}

func (m *Middleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "authorization header missing", http.StatusUnauthorized)
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			http.Error(w, "invalid authorization header format", http.StatusUnauthorized)
			return
		}

		tokenString := parts[1]

		// For now, if JWKS URL is not set (local dev without Supabase yet), 
		// we can allow a bypass or return a clear error.
		// Given the user hasn't set up Supabase yet, let's return a clear error 
		// unless they are in local mode and we want to mock it.
		if m.jwksURL == "" {
			http.Error(w, "Supabase authentication is not configured. Please set SUPABASE_JWKS_URL in .env", http.StatusServiceUnavailable)
			return
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}

			set, err := jwk.Fetch(r.Context(), m.jwksURL)
			if err != nil {
				return nil, fmt.Errorf("failed to fetch JWKS: %w", err)
			}

			keyID, ok := token.Header["kid"].(string)
			if !ok {
				return nil, errors.New("missing kid header")
			}

			key, ok := set.LookupKeyID(keyID)
			if !ok {
				return nil, fmt.Errorf("key %s not found in JWKS", keyID)
			}

			var rawKey interface{}
			if err := key.Raw(&rawKey); err != nil {
				return nil, fmt.Errorf("failed to get raw key: %w", err)
			}

			return rawKey, nil
		}, jwt.WithIssuer(m.issuer))

		if err != nil {
			http.Error(w, fmt.Sprintf("invalid token: %v", err), http.StatusUnauthorized)
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok || !token.Valid {
			http.Error(w, "invalid token claims", http.StatusUnauthorized)
			return
		}

		userID, ok := claims["sub"].(string)
		if !ok {
			http.Error(w, "missing sub in token", http.StatusUnauthorized)
			return
		}

		ctx := WithUserID(r.Context(), userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
