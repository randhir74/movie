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

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	redisclient "backend/internal/common-pkg/redis"
	"backend/internal/user/models"
	"backend/internal/user/utils"
)

// OTPService sends and checks one-time codes for a contact (phone number or
// email). Codes are scoped by user type and purpose, so a code sent to log in
// can't be used to add a contact, and vice versa.
//
//	otp:{userType}:{purpose}:{contactType}:{value}           -> OTPEntry JSON (ttl: auth.otp_ttl_seconds)
//	otp_attempts:{userType}:{purpose}:{contactType}:{value}  -> wrong tries so far
//	otp_cooldown:{userType}:{purpose}:{contactType}:{value}  -> set while a resend is not allowed
type OTPService struct {
	redisClient *redisclient.Client
	cfg         config.AuthConfig
}

func NewOTPService(redisClient *redisclient.Client, cfg config.AuthConfig) *OTPService {
	return &OTPService{redisClient: redisClient, cfg: cfg}
}

// Send generates a code for the contact, stores its hash and delivers it.
// Returns OTPCooldownError if a code was sent too recently.
func (s *OTPService) Send(ctx context.Context, userType, purpose string, contact models.LoginIdentifier) error {
	cooldownKey := otpCooldownKey(userType, purpose, contact)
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
	entry := models.OTPEntry{UserType: userType, OTPHash: hashOTP(userType, purpose, contact, otp)}
	if contact.Type == config.Email {
		entry.Email = contact.Value
	} else {
		entry.PhoneNumber = contact.Value
	}
	payload, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("failed to encode otp: %w", err)
	}
	if err := s.redisClient.Set(ctx, otpKey(userType, purpose, contact), payload, s.cfg.OTPTTL()); err != nil {
		return fmt.Errorf("failed to store otp: %w", err)
	}
	_ = s.redisClient.Del(ctx, otpAttemptsKey(userType, purpose, contact))

	return s.deliverOTP(ctx, contact, otp)
}

// Verify validates and consumes the code. A malformed code is rejected without
// using up an attempt. After auth.otp_max_attempts wrong tries the code is
// deleted and the user must request a new one.
func (s *OTPService) Verify(ctx context.Context, userType, purpose string, contact models.LoginIdentifier, otp string) error {
	if !isWellFormedOTP(otp) {
		return fmt.Errorf("%w: otp must be %d digits", apperrors.ErrInvalidInput, config.OTPDigits)
	}
	key := otpKey(userType, purpose, contact)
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

	attemptsKey := otpAttemptsKey(userType, purpose, contact)
	expected := hashOTP(userType, purpose, contact, otp)
	if entry.UserType != userType || subtle.ConstantTimeCompare([]byte(entry.OTPHash), []byte(expected)) != 1 {
		attempts, err := s.redisClient.IncrWithTTL(ctx, attemptsKey, s.cfg.OTPTTL())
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
	_ = s.redisClient.Del(ctx, attemptsKey)
	return nil
}

// cooldownError reports how long until another OTP may be requested. If the
// remaining time can't be read, it falls back to the full cooldown.
func (s *OTPService) cooldownError(ctx context.Context, cooldownKey string) error {
	retryAfter, err := s.redisClient.TTL(ctx, cooldownKey)
	if err != nil || retryAfter <= 0 {
		retryAfter = s.cfg.OTPResendCooldown()
	}
	return &apperrors.OTPCooldownError{RetryAfter: retryAfter}
}

func (s *OTPService) generateOTP() (string, error) {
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

// deliverOTP sends the OTP by SMS or email depending on the contact.
func (s *OTPService) deliverOTP(_ context.Context, contact models.LoginIdentifier, _ string) error {
	switch contact.Type {
	case config.Email:
		// TODO: send the OTP by email (no email provider integrated yet)
	default:
		// TODO: send the OTP by SMS (no SMS provider integrated yet)
	}
	return nil
}

// resolveContact decides whether the request is for a phone number or an email.
// The phone number wins if both are given; the result is normalized.
// contactResolver reads the phone number or email a request logs in with.
type contactResolver struct {
	phones phoneNormalizer
}

// resolve returns the normalized contact; if both are sent, the phone number is used.
func (r contactResolver) resolve(rawPhone, rawEmail string) (models.LoginIdentifier, error) {
	hasPhone := strings.TrimSpace(rawPhone) != config.EmptyString
	hasEmail := strings.TrimSpace(rawEmail) != config.EmptyString
	switch {
	case hasPhone:
		phone, err := r.phones.Normalize(rawPhone)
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

// hashOTP binds the OTP to the portal, purpose and contact so a stored hash is
// useless anywhere else.
func hashOTP(userType, purpose string, contact models.LoginIdentifier, otp string) string {
	sum := sha256.Sum256([]byte(otpScope(userType, purpose, contact) + ":" + otp))
	return hex.EncodeToString(sum[:])
}

func otpKey(userType, purpose string, contact models.LoginIdentifier) string {
	return config.OTPKeyPrefix + otpScope(userType, purpose, contact)
}

func otpAttemptsKey(userType, purpose string, contact models.LoginIdentifier) string {
	return config.OTPAttemptsKeyPrefix + otpScope(userType, purpose, contact)
}

func otpCooldownKey(userType, purpose string, contact models.LoginIdentifier) string {
	return config.OTPCooldownKeyPrefix + otpScope(userType, purpose, contact)
}

// otpScope is e.g. investor:login:phone_number:+919876543210.
func otpScope(userType, purpose string, contact models.LoginIdentifier) string {
	return userType + ":" + purpose + ":" + contact.Type + ":" + contact.Value
}
