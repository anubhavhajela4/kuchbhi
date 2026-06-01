package auth

import (
	"crypto/rand"
	"fmt"
	"io"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Provider struct {
	secret []byte
}

const (
	StandardSessionDuration   = 72 * time.Hour
	RememberedSessionDuration = 30 * 24 * time.Hour
)

func NewProvider(secret string) *Provider {
	return &Provider{
		secret: []byte(secret),
	}
}

func TokenDuration(rememberMe bool) time.Duration {
	if rememberMe {
		return RememberedSessionDuration
	}

	return StandardSessionDuration
}

// HashPassword creates a bcrypt hash of the password.
func (p *Provider) HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPasswordHash compares a password with a hash.
func (p *Provider) CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GenerateOTP creates a 6-digit numeric string.
func (p *Provider) GenerateOTP() string {
	max := 6
	b := make([]byte, max)
	n, err := io.ReadAtLeast(rand.Reader, b, max)
	if n != max || err != nil {
		// Fallback for security
		return fmt.Sprintf("%06d", time.Now().UnixNano()%1000000)
	}
	for i := 0; i < len(b); i++ {
		b[i] = table[int(b[i])%len(table)]
	}
	return string(b)
}

var table = [...]byte{'1', '2', '3', '4', '5', '6', '7', '8', '9', '0'}

// GenerateToken creates a JWT for a user ID.
func (p *Provider) GenerateToken(userID string) (string, error) {
	return p.GenerateTokenWithDuration(userID, StandardSessionDuration)
}

// GenerateTokenWithDuration creates a JWT with the requested lifetime.
func (p *Provider) GenerateTokenWithDuration(userID string, duration time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(duration).Unix(),
		"iat": time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(p.secret)
}

func (p *Provider) GenerateOAuthState(provider string, redirectURL string, rememberMe bool) (string, error) {
	claims := jwt.MapClaims{
		"provider":     provider,
		"redirect_url": redirectURL,
		"remember_me":  rememberMe,
		"exp":          time.Now().Add(10 * time.Minute).Unix(),
		"iat":          time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(p.secret)
}

func (p *Provider) ValidateOAuthState(state string, expectedProvider string) (string, bool, error) {
	token, err := jwt.Parse(state, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return p.secret, nil
	})
	if err != nil || !token.Valid {
		return "", false, fmt.Errorf("invalid oauth state")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", false, fmt.Errorf("invalid oauth state claims")
	}

	provider, ok := claims["provider"].(string)
	if !ok || provider != expectedProvider {
		return "", false, fmt.Errorf("oauth state provider mismatch")
	}

	redirectURL, _ := claims["redirect_url"].(string)
	rememberMe, _ := claims["remember_me"].(bool)
	return redirectURL, rememberMe, nil
}

func (p *Provider) ValidateToken(tokenString string) (string, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return p.secret, nil
	})
	if err != nil || !token.Valid {
		return "", fmt.Errorf("invalid token")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", fmt.Errorf("invalid token claims")
	}
	userID, ok := claims["sub"].(string)
	if !ok || userID == "" {
		return "", fmt.Errorf("missing sub claim")
	}
	return userID, nil
}
