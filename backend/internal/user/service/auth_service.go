package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"backend/config"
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

func (s *AuthService) Signup(ctx context.Context, name, email, password string) (*models.User, error) {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)

	if name == "" {
		return nil, fmt.Errorf("%w: name is required", apperrors.ErrInvalidInput)
	}
	if !strings.Contains(email, "@") {
		return nil, fmt.Errorf("%w: invalid email", apperrors.ErrInvalidInput)
	}
	if len(password) < 8 {
		return nil, fmt.Errorf("%w: password must be at least 8 characters", apperrors.ErrInvalidInput)
	}

	user, err := s.userRepo.CreateUser(ctx, name, email, password)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
			return nil, apperrors.ErrEmailInUse
		}
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

func (s *AuthService) Signin(ctx context.Context, email, password string) (string, *models.User, error) {
	user, err := s.userRepo.FindByEmail(ctx, strings.TrimSpace(email))
	if err != nil {
		return "", nil, apperrors.ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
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

func (s *AuthService) SessionTTLSeconds() int {
	return int(config.SessionTTL.Seconds())
}
