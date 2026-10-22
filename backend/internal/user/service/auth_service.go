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
	"strings"

	"gorm.io/gorm"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	redisclient "backend/internal/common-pkg/redis"
	"backend/internal/user/models"
	"backend/internal/user/utils"
)

// PortalAccount plugs a portal (investor, partner) into the shared OTP login.
// LoginAccount runs inside the login transaction and returns the session fields
// for the user's account on that portal (found by phone number or email),
// creating the account if it is new.
type PortalAccount interface {
	LoginAccount(ctx context.Context, tx *gorm.DB, id models.LoginIdentifier) (sess *models.UserSession, isNew bool, err error)
}

// LoginResult is returned by VerifyOTP.
type LoginResult struct {
	SessionID string
	Session   *models.UserSession
	IsNewUser bool
}

// AuthService is the OTP login (by phone number or email) shared by both portals.
// Each portal calls it with its own userType, so OTPs and sessions never cross
// portals.
type AuthService struct {
	db          *gorm.DB
	redisClient *redisclient.Client
	sessions    *SessionService
	portals     map[string]PortalAccount
	cfg         config.AuthConfig
}

func NewAuthService(
	db *gorm.DB,
	redisClient *redisclient.Client,
	sessions *SessionService,
	portals map[string]PortalAccount,
	cfg config.AuthConfig,
) *AuthService {
	return &AuthService{db: db, redisClient: redisClient, sessions: sessions, portals: portals, cfg: cfg}
}

// SendOTP sends an OTP to the phone number or email in the request (exactly one
// must be given) and stores its hash at otp:{userType}:{identifierType}:{value}.
func (s *AuthService) SendOTP(ctx context.Context, userType, rawPhone, rawEmail string) error {
	if _, ok := s.portals[userType]; !ok {
		return fmt.Errorf("%w: unknown user type %q", apperrors.ErrInvalidInput, userType)
	}
	loginIdentifier, err := resolveLoginIdentifier(rawPhone, rawEmail)
	if err != nil {
		return err
	}

	cooldownKey := otpCooldownKey(userType, loginIdentifier)
	ok, err := s.redisClient.SetNX(ctx, cooldownKey, 1, s.cfg.OTPResendCooldown())
	if err != nil {
		return fmt.Errorf("failed to check otp cooldown: %w", err)
	}
	if !ok {
		return s.cooldownError(ctx, cooldownKey)
	}

	otp, err := s.generateOTP()
	if err != nil {
		return err
	}
	entry := models.OTPEntry{UserType: userType, OTPHash: hashOTP(userType, loginIdentifier, otp)}
	if loginIdentifier.Type == config.Email {
		entry.Email = loginIdentifier.Value
	} else {
		entry.PhoneNumber = loginIdentifier.Value
	}
	payload, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("failed to encode otp: %w", err)
	}
	if err := s.redisClient.Set(ctx, otpKey(userType, loginIdentifier), payload, s.cfg.OTPTTL()); err != nil {
		return fmt.Errorf("failed to store otp: %w", err)
	}
	_ = s.redisClient.Del(ctx, otpAttemptsKey(userType, loginIdentifier))

	return s.deliverOTP(ctx, loginIdentifier, otp)
}

// VerifyOTP checks the OTP for the phone number or email, finds or creates the
// user's account on the portal, and creates a session.
func (s *AuthService) VerifyOTP(ctx context.Context, userType, rawPhone, rawEmail, otp string) (*LoginResult, error) {
	portal, ok := s.portals[userType]
	if !ok {
		return nil, fmt.Errorf("%w: unknown user type %q", apperrors.ErrInvalidInput, userType)
	}
	loginIdentifier, err := resolveLoginIdentifier(rawPhone, rawEmail)
	if err != nil {
		return nil, err
	}
	// A malformed OTP is rejected before the check so it doesn't use up an attempt.
	if !isWellFormedOTP(otp) {
		return nil, fmt.Errorf("%w: otp must be %d digits", apperrors.ErrInvalidInput, config.OTPDigits)
	}
	if err := s.checkOTP(ctx, userType, loginIdentifier, otp); err != nil {
		return nil, err
	}

	var sess *models.UserSession
	var isNew bool
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		sess, isNew, err = portal.LoginAccount(ctx, tx, loginIdentifier)
		return err
	})
	if err != nil {
		return nil, err
	}
	if sess.Status != config.StatusActive {
		return nil, apperrors.ErrAccountInactive
	}

	sess.UserType = userType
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
func (s *AuthService) checkOTP(ctx context.Context, userType string, id models.LoginIdentifier, otp string) error {
	key := otpKey(userType, id)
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

	expected := hashOTP(userType, id, otp)
	if entry.UserType != userType || subtle.ConstantTimeCompare([]byte(entry.OTPHash), []byte(expected)) != 1 {
		attempts, err := s.redisClient.IncrWithTTL(ctx, otpAttemptsKey(userType, id), s.cfg.OTPTTL())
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
	_ = s.redisClient.Del(ctx, otpAttemptsKey(userType, id))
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

// resolveLoginIdentifier decides whether the user is logging in with a phone
// number or an email. Exactly one of them must be given; it is returned normalized.
func resolveLoginIdentifier(rawPhone, rawEmail string) (models.LoginIdentifier, error) {
	hasPhone := strings.TrimSpace(rawPhone) != config.EmptyString
	hasEmail := strings.TrimSpace(rawEmail) != config.EmptyString
	switch {
	case hasPhone:
		phone, err := utils.NormalizePhone(rawPhone)
		if err != nil {
			return models.LoginIdentifier{}, err
		}
		return models.LoginIdentifier{Type: config.PhoneNumber, Value: phone}, nil
	case hasEmail:
		email, err := utils.NormalizeEmail(rawEmail)
		if err != nil {
			return models.LoginIdentifier{}, err
		}
		return models.LoginIdentifier{Type: config.Email, Value: email}, nil
	default:
		return models.LoginIdentifier{}, fmt.Errorf("%w: phone_number or email is required", apperrors.ErrInvalidInput)
	}
}

func isWellFormedOTP(otp string) bool {
	if len(otp) != config.OTPDigits {
		return false
	}
	for _, r := range otp {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// deliverOTP sends the OTP by SMS or email depending on how the user logs in.
func (s *AuthService) deliverOTP(_ context.Context, id models.LoginIdentifier, _ string) error {
	switch id.Type {
	case config.Email:
		// TODO: send the OTP by email (no email provider integrated yet)
	default:
		// TODO: send the OTP by SMS (no SMS provider integrated yet)
	}
	return nil
}

// hashOTP binds the OTP to the portal and the phone/email so a stored hash is useless elsewhere.
func hashOTP(userType string, id models.LoginIdentifier, otp string) string {
	sum := sha256.Sum256([]byte(userType + ":" + id.Type + ":" + id.Value + ":" + otp))
	return hex.EncodeToString(sum[:])
}

// Redis keys are scoped by portal and identifier type, e.g.
// otp:investor:phone_number:+919876543210 or otp:investor:email:a@b.com.
func otpKey(userType string, id models.LoginIdentifier) string {
	return config.OTPKeyPrefix + identifierKey(userType, id)
}

func otpAttemptsKey(userType string, id models.LoginIdentifier) string {
	return config.OTPAttemptsKeyPrefix + identifierKey(userType, id)
}

func otpCooldownKey(userType string, id models.LoginIdentifier) string {
	return config.OTPCooldownKeyPrefix + identifierKey(userType, id)
}

func identifierKey(userType string, id models.LoginIdentifier) string {
	return userType + ":" + id.Type + ":" + id.Value
}
