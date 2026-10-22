package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	redisclient "backend/internal/common-pkg/redis"
	"backend/internal/user/models"
)

// SessionService stores logged-in sessions in Redis.
//
//	session:{sessionID}                -> UserSession JSON   (ttl: auth.session_ttl_hours)
//	user_sessions:{userType}:{userID}  -> SET of sessionIDs  (lets us update every session of a user)
type SessionService struct {
	redisClient *redisclient.Client
	ttl         time.Duration
}

func NewSessionService(redisClient *redisclient.Client, ttl time.Duration) *SessionService {
	return &SessionService{redisClient: redisClient, ttl: ttl}
}

// TTL is how long a new session lives.
func (s *SessionService) TTL() time.Duration { return s.ttl }

// Create stores a new session and returns its ID (the cookie value).
func (s *SessionService) Create(ctx context.Context, sess *models.UserSession) (string, error) {
	payload, err := json.Marshal(sess)
	if err != nil {
		return "", fmt.Errorf("failed to encode session: %w", err)
	}
	sessionID := uuid.New().String()
	if err := s.redisClient.Set(ctx, config.SessionKeyPrefix+sessionID, payload, s.ttl); err != nil {
		return "", fmt.Errorf("failed to create session: %w", err)
	}
	if err := s.redisClient.SAddWithTTL(ctx, userSessionsKey(sess.UserType, sess.ProfileID), s.ttl, sessionID); err != nil {
		return "", fmt.Errorf("failed to index session: %w", err)
	}
	sess.SessionID = sessionID
	return sessionID, nil
}

func (s *SessionService) Get(ctx context.Context, sessionID string) (*models.UserSession, error) {
	raw, err := s.redisClient.Get(ctx, config.SessionKeyPrefix+sessionID)
	if redisclient.IsNil(err) {
		return nil, apperrors.ErrUnauthenticated
	}
	if err != nil {
		return nil, fmt.Errorf("failed to load session: %w", err)
	}
	var sess models.UserSession
	if err := json.Unmarshal([]byte(raw), &sess); err != nil {
		return nil, apperrors.ErrUnauthenticated
	}
	sess.SessionID = sessionID
	return &sess, nil
}

func (s *SessionService) Delete(ctx context.Context, sess *models.UserSession) error {
	if err := s.redisClient.Del(ctx, config.SessionKeyPrefix+sess.SessionID); err != nil {
		return err
	}
	return s.redisClient.SRem(ctx, userSessionsKey(sess.UserType, sess.ProfileID), sess.SessionID)
}

// UpdateUserSessions applies update to every live session of the user on the
// given portal, keeping each session's remaining TTL. Call it whenever a field
// served by /me changes (KYC status, name, account status).
func (s *SessionService) UpdateUserSessions(ctx context.Context, userType, profileID string, update func(*models.UserSession)) error {
	setKey := userSessionsKey(userType, profileID)
	sessionIDs, err := s.redisClient.SMembers(ctx, setKey)
	if err != nil {
		return fmt.Errorf("failed to list sessions: %w", err)
	}
	for _, sessionID := range sessionIDs {
		sess, err := s.Get(ctx, sessionID)
		if err == apperrors.ErrUnauthenticated {
			_ = s.redisClient.SRem(ctx, setKey, sessionID) // expired; drop from the index
			continue
		}
		if err != nil {
			return err
		}
		update(sess)
		payload, err := json.Marshal(sess)
		if err != nil {
			return fmt.Errorf("failed to encode session: %w", err)
		}
		if err := s.redisClient.SetKeepTTL(ctx, config.SessionKeyPrefix+sessionID, payload); err != nil {
			return fmt.Errorf("failed to update session: %w", err)
		}
	}
	return nil
}

func userSessionsKey(userType, profileID string) string {
	return config.UserSessionsKeyPrefix + userType + ":" + profileID
}
