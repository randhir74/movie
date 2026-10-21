package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"

	"gorm.io/gorm"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	redisclient "backend/internal/common-pkg/redis"
	"backend/internal/user/models"
	"backend/internal/user/repository"
	"backend/internal/user/utils"
)

// PortalAccount plugs a portal (investor, partner) into the shared OTP login.
// LoginAccount runs inside the login transaction and returns the session fields
// for the user's account on that portal, creating the account if it is new.
type PortalAccount interface {
	LoginAccount(ctx context.Context, tx *gorm.DB, user *models.User) (sess *models.UserSession, isNew bool, err error)
}

// LoginResult is returned by VerifyOTP.
type LoginResult struct {
	SessionID string
	Session   *models.UserSession
	IsNewUser bool
}

// AuthService is the phone + OTP login shared by both portals. Each portal calls
// it with its own userType, so OTPs and sessions never cross portals.
type AuthService struct {
	db          *gorm.DB
	userRepo    *repository.UserRepository
	redisClient *redisclient.Client
	sessions    *SessionService
	portals     map[string]PortalAccount
	cfg         config.AuthConfig
}

func NewAuthService(
	db *gorm.DB,
	userRepo *repository.UserRepository,
	redisClient *redisclient.Client,
	sessions *SessionService,
	portals map[string]PortalAccount,
	cfg config.AuthConfig,
) *AuthService {
	return &AuthService{db: db, userRepo: userRepo, redisClient: redisClient, sessions: sessions, portals: portals, cfg: cfg}
}

// SendOTP generates an OTP for the phone on the given portal and stores its hash
// at otp:{userType}:{phone}.
func (s *AuthService) SendOTP(ctx context.Context, userType, rawPhone string) error {
	if _, ok := s.portals[userType]; !ok {
		return fmt.Errorf("%w: unknown user type %q", apperrors.ErrInvalidInput, userType)
	}
	phone, err := utils.NormalizePhone(rawPhone)
	if err != nil {
		return err
	}

	ok, err := s.redisClient.SetNX(ctx, otpCooldownKey(userType, phone), 1, s.cfg.OTPResendCooldown())
	if err != nil {
		return fmt.Errorf("failed to check otp cooldown: %w", err)
	}
	if !ok {
		return s.cooldownError(ctx, otpCooldownKey(userType, phone))
	}

	otp, err := s.generateOTP()
	if err != nil {
		return err
	}
	entry, err := json.Marshal(models.OTPEntry{PhoneNumber: phone, UserType: userType, OTPHash: hashOTP(userType, phone, otp)})
	if err != nil {
		return fmt.Errorf("failed to encode otp: %w", err)
	}
	if err := s.redisClient.Set(ctx, otpKey(userType, phone), entry, s.cfg.OTPTTL()); err != nil {
		return fmt.Errorf("failed to store otp: %w", err)
	}
	_ = s.redisClient.Del(ctx, otpAttemptsKey(userType, phone))

	// TODO: send the OTP by SMS
	return nil
}

// VerifyOTP checks the OTP, finds or creates the user and their account on the
// portal, and creates a session.
func (s *AuthService) VerifyOTP(ctx context.Context, userType, rawPhone, otp string) (*LoginResult, error) {
	portal, ok := s.portals[userType]
	if !ok {
		return nil, fmt.Errorf("%w: unknown user type %q", apperrors.ErrInvalidInput, userType)
	}
	phone, err := utils.NormalizePhone(rawPhone)
	if err != nil {
		return nil, err
	}
	if err := s.checkOTP(ctx, userType, phone, otp); err != nil {
		return nil, err
	}

	var sess *models.UserSession
	var isNew bool
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, _, err := s.userRepo.WithTx(tx).FindOrCreateByPhone(ctx, phone)
		if err != nil {
			return err
		}
		sess, isNew, err = portal.LoginAccount(ctx, tx, user)
		return err
	})
	if err != nil {
		return nil, err
	}
	if sess.Status != config.StatusActive {
		return nil, apperrors.ErrAccountInactive
	}

	sess.UserType = userType
	sess.PhoneNumber = phone
	sessionID, err := s.sessions.Create(ctx, sess)
	if err != nil {
		return nil, err
	}
	return &LoginResult{SessionID: sessionID, Session: sess, IsNewUser: isNew}, nil
}

func (s *AuthService) Logout(ctx context.Context, sess *models.UserSession) error {
	return s.sessions.Delete(ctx, sess)
}

// checkOTP validates and consumes the OTP. After auth.otp_max_attempts wrong tries the
// OTP is deleted and the user must request a new one.
func (s *AuthService) checkOTP(ctx context.Context, userType, phone, otp string) error {
	key := otpKey(userType, phone)
	raw, err := s.redisClient.Get(ctx, key)
	if redisclient.IsNil(err) {
		return apperrors.ErrOTPExpired
	}
	if err != nil {
		return fmt.Errorf("failed to read otp: %w", err)
	}
	var entry models.OTPEntry
	if err := json.Unmarshal([]byte(raw), &entry); err != nil {
		return apperrors.ErrOTPExpired
	}

	expected := hashOTP(userType, phone, otp)
	if entry.UserType != userType || subtle.ConstantTimeCompare([]byte(entry.OTPHash), []byte(expected)) != 1 {
		attempts, err := s.redisClient.IncrWithTTL(ctx, otpAttemptsKey(userType, phone), s.cfg.OTPTTL())
		if err != nil {
			return fmt.Errorf("failed to record otp attempt: %w", err)
		}
		remaining := s.cfg.OTPMaxAttempts - int(attempts)
		if remaining <= 0 {
			_ = s.redisClient.Del(ctx, key)
			return apperrors.ErrOTPExpired
		}
		return &apperrors.InvalidOTPError{AttemptsRemaining: remaining}
	}

	_ = s.redisClient.Del(ctx, key)
	_ = s.redisClient.Del(ctx, otpAttemptsKey(userType, phone))
	return nil
}

// cooldownError reports how long until another OTP may be requested. If the
// remaining time can't be read, it falls back to the full cooldown.
func (s *AuthService) cooldownError(ctx context.Context, cooldownKey string) error {
	retryAfter, err := s.redisClient.TTL(ctx, cooldownKey)
	if err != nil || retryAfter <= 0 {
		retryAfter = s.cfg.OTPResendCooldown()
	}
	return &apperrors.OTPCooldownError{RetryAfter: retryAfter}
}

func (s *AuthService) generateOTP() (string, error) {
	if s.cfg.UseDefaultOTP {
		return config.DefaultOTP, nil
	}
	max := new(big.Int).Exp(big.NewInt(10), big.NewInt(config.OTPDigits), nil)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", fmt.Errorf("failed to generate otp: %w", err)
	}
	return fmt.Sprintf("%0*d", config.OTPDigits, n.Int64()), nil
}

// hashOTP binds the OTP to the portal and phone so a stored hash is useless elsewhere.
func hashOTP(userType, phone, otp string) string {
	sum := sha256.Sum256([]byte(userType + ":" + phone + ":" + otp))
	return hex.EncodeToString(sum[:])
}

func otpKey(userType, phone string) string { return config.OTPKeyPrefix + userType + ":" + phone }

func otpAttemptsKey(userType, phone string) string {
	return config.OTPAttemptsKeyPrefix + userType + ":" + phone
}

func otpCooldownKey(userType, phone string) string {
	return config.OTPCooldownKeyPrefix + userType + ":" + phone
}
