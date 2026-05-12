package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/anubhavhajela4/kuchbhi/services/api/internal/db/generated"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var ErrEmailAlreadyRegistered = errors.New("email already registered")

type Service struct {
	queries     *generated.Queries
	provider    *Provider
	emailSender *EmailSender
}

func NewService(queries *generated.Queries, provider *Provider, emailSender *EmailSender) *Service {
	return &Service{
		queries:     queries,
		provider:    provider,
		emailSender: emailSender,
	}
}

func (s *Service) Register(ctx context.Context, username, email, password string) error {
	username = normalizeUsername(username, email)
	email = strings.TrimSpace(email)
	if email == "" || password == "" {
		return errors.New("email and password are required")
	}

	if _, err := s.queries.GetUserByEmail(ctx, email); err == nil {
		return ErrEmailAlreadyRegistered
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("failed to check existing user: %w", err)
	}

	hash, err := s.provider.HashPassword(password)
	if err != nil {
		return err
	}

	otp := s.provider.GenerateOTP()
	expires := time.Now().Add(15 * time.Minute)

	_, err = s.queries.UpsertUser(ctx, generated.UpsertUserParams{
		ID:           uuid.New().String(),
		Email:        email,
		Username:     username,
		PasswordHash: &hash,
		OtpCode:      &otp,
		OtpExpiresAt: &expires,
	})

	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	// Send OTP via email if configured, otherwise mock
	if s.emailSender != nil {
		if err := s.emailSender.SendOTP(email, otp); err != nil {
			fmt.Printf("[WARN] Failed to send email: %v\n", err)
			fmt.Printf("\n--- [EMAIL FALLBACK] ---\nTo: %s\nOTP: %s\n------------------------\n\n", email, otp)
		}
	} else {
		fmt.Printf("\n--- [EMAIL MOCK] ---\nTo: %s\nOTP: %s\n--------------------\n\n", email, otp)
	}

	return nil
}

func (s *Service) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.queries.GetUserByEmail(ctx, email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	if user.PasswordHash == nil || !s.provider.CheckPasswordHash(password, *user.PasswordHash) {
		return "", errors.New("invalid credentials")
	}

	if !user.IsVerified {
		return "", errors.New("please verify your email first")
	}

	return s.provider.GenerateToken(user.ID)
}

func (s *Service) VerifyOTP(ctx context.Context, email, code string) (string, error) {
	user, err := s.queries.GetUserByEmail(ctx, email)
	if err != nil {
		return "", errors.New("user not found")
	}

	if user.OtpCode == nil || *user.OtpCode != code {
		return "", errors.New("invalid OTP")
	}

	if user.OtpExpiresAt != nil && time.Now().After(*user.OtpExpiresAt) {
		return "", errors.New("OTP expired")
	}

	err = s.queries.VerifyUser(ctx, user.ID)
	if err != nil {
		return "", err
	}

	return s.provider.GenerateToken(user.ID)
}
