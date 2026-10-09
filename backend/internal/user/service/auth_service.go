package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"backend/config"
	"backend/internal/common-pkg/crypto"
	apperrors "backend/internal/common-pkg/errors"
	redisclient "backend/internal/common-pkg/redis"
	"backend/internal/user/models"
	"backend/internal/user/repository"
)

type AuthService struct {
	userRepo    *repository.UserRepository
	redisClient *redisclient.Client
}

func NewAuthService(userRepo *repository.UserRepository, redisClient *redisclient.Client) *AuthService {
	return &AuthService{userRepo: userRepo, redisClient: redisClient}
}

func (s *AuthService) Signup(ctx context.Context, signupSessionID, firstName, lastName, password string) (*models.User, error) {
	firstName = strings.TrimSpace(firstName)
	lastName = strings.TrimSpace(lastName)
	if firstName == "" {
		return nil, fmt.Errorf("%w: first name is required", apperrors.ErrInvalidInput)
	}
	if lastName == "" {
		return nil, fmt.Errorf("%w: last name is required", apperrors.ErrInvalidInput)
	}
	if len(password) < 8 {
		return nil, fmt.Errorf("%w: password must be at least 8 characters", apperrors.ErrInvalidInput)
	}

	// Resolve the verified contact from the signup session
	sessionKey := config.SignupSessionKeyPrefix + signupSessionID
	contact, err := s.redisClient.Get(ctx, sessionKey)
	if err != nil {
		return nil, apperrors.ErrSignupSessionNotFound
	}

	isPhone := !strings.Contains(contact, "@")

	user, err := s.userRepo.CreateUser(ctx, firstName, lastName, contact, password, isPhone)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
			return nil, apperrors.ErrContactInUse
		}
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	_ = s.redisClient.Del(ctx, sessionKey)
	return user, nil
}

func (s *AuthService) Signin(ctx context.Context, email, password string) (string, *models.User, error) {
	user, err := s.userRepo.FindByEmail(ctx, strings.TrimSpace(email))
	if err != nil {
		return "", nil, apperrors.ErrInvalidCredentials
	}

	if !crypto.CheckPassword(password, user.PasswordHash) {
		return "", nil, apperrors.ErrInvalidCredentials
	}

	sessionID := uuid.New().String()
	if err := s.redisClient.Set(ctx, config.SessionKeyPrefix+sessionID, user.ID.String(), config.SessionTTL); err != nil {
		return "", nil, fmt.Errorf("failed to create session: %w", err)
	}

	return sessionID, user, nil
}

func (s *AuthService) Signout(ctx context.Context, sessionID string) error {
	return s.redisClient.Del(ctx, config.SessionKeyPrefix+sessionID)
}

func (s *AuthService) SendOTP(ctx context.Context, email, phone string) error {
	target := resolveTarget(email, phone)
	if target == "" {
		return fmt.Errorf("%w: email or phone number is required", apperrors.ErrInvalidInput)
	}

	otpKey := config.OTPKeyPrefix + ":" + target
	if err := s.redisClient.Set(ctx, otpKey, config.DefaultOTP, config.OTPTTL); err != nil {
		return fmt.Errorf("failed to send otp: %w", err)
	}
	// TODO: dispatch OTP based on target type (email → email provider, phone → SMS provider)
	return nil
}

func (s *AuthService) VerifyOTP(ctx context.Context, email, phone, otp string) (string, error) {
	target := resolveTarget(email, phone)
	if target == "" {
		return "", fmt.Errorf("%w: email or phone number is required", apperrors.ErrInvalidInput)
	}

	otpKey := config.OTPKeyPrefix + ":" + target
	value, err := s.redisClient.Get(ctx, otpKey)
	if err != nil || value != otp {
		return "", apperrors.ErrInvalidOTP
	}
	_ = s.redisClient.Del(ctx, otpKey)

	signupSessionID := uuid.New().String()
	sessionKey := config.SignupSessionKeyPrefix + signupSessionID
	if err := s.redisClient.Set(ctx, sessionKey, target, config.SignupSessionTTL); err != nil {
		return "", fmt.Errorf("failed to create signup session: %w", err)
	}

	return signupSessionID, nil
}

// resolveTarget returns phone if provided, otherwise email.
func resolveTarget(email, phone string) string {
	phone = strings.TrimSpace(phone)
	if phone != "" {
		return phone
	}
	return strings.TrimSpace(email)
}

func (s *AuthService) SessionTTLSeconds() int {
	return int(config.SessionTTL.Seconds())
}
