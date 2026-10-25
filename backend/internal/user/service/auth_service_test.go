package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	redisclient "backend/internal/common-pkg/redis"
	"backend/internal/user/models"
)

const (
	testPhone       = "9876543210"
	testEmail       = "Investor@Example.com"
	testWrongOTP    = "000000"
	testMaxAttempts = 3
	testCooldown    = 30 * time.Second
)

// newOTPService builds an OTPService on miniredis that always sends DefaultOTP.
func newOTPService(t *testing.T) (*OTPService, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	rc, err := redisclient.NewClient(redisclient.Config{Host: mr.Host(), Port: mr.Server().Addr().Port})
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.AuthConfig{
		OTPTTLSeconds:            300,
		OTPResendCooldownSeconds: int(testCooldown.Seconds()),
		OTPMaxAttempts:           testMaxAttempts,
		UseDefaultOTP:            true,
	}
	return NewOTPService(rc, cfg), mr
}

// newOTPAuthService builds an AuthService for the OTP paths, which only use Redis.
// Its portals are nil, so tests must not reach a successful login.
func newOTPAuthService(t *testing.T) (*AuthService, *miniredis.Miniredis) {
	t.Helper()
	otpService, mr := newOTPService(t)
	portals := map[string]PortalAccount{config.Investor: nil}
	return NewAuthService(nil, otpService, nil, portals), mr
}

func TestSendOTPDuringCooldownReportsRemainingWait(t *testing.T) {
	ctx := context.Background()
	svc, mr := newOTPAuthService(t)

	if err := svc.SendOTP(ctx, config.Investor, testPhone, ""); err != nil {
		t.Fatal(err)
	}
	mr.FastForward(10 * time.Second)

	err := svc.SendOTP(ctx, config.Investor, testPhone, "")
	var cooldownErr *apperrors.OTPCooldownError
	if !errors.As(err, &cooldownErr) {
		t.Fatalf("err = %v, want OTPCooldownError", err)
	}
	if !errors.Is(err, apperrors.ErrOTPRateLimited) {
		t.Error("cooldown error should still match ErrOTPRateLimited")
	}
	if want := testCooldown - 10*time.Second; cooldownErr.RetryAfter != want {
		t.Errorf("RetryAfter = %v, want %v", cooldownErr.RetryAfter, want)
	}
}

func TestVerifyOTPWrongCodeCountsDownAttempts(t *testing.T) {
	ctx := context.Background()
	svc, _ := newOTPAuthService(t)

	if err := svc.SendOTP(ctx, config.Investor, testPhone, ""); err != nil {
		t.Fatal(err)
	}

	for wantRemaining := testMaxAttempts - 1; wantRemaining > 0; wantRemaining-- {
		_, err := svc.VerifyOTP(ctx, config.Investor, testPhone, "", testWrongOTP)
		var invalidErr *apperrors.InvalidOTPError
		if !errors.As(err, &invalidErr) {
			t.Fatalf("err = %v, want InvalidOTPError", err)
		}
		if !errors.Is(err, apperrors.ErrInvalidOTP) {
			t.Error("invalid OTP error should still match ErrInvalidOTP")
		}
		if invalidErr.AttemptsRemaining != wantRemaining {
			t.Errorf("AttemptsRemaining = %d, want %d", invalidErr.AttemptsRemaining, wantRemaining)
		}
	}

	// The last allowed attempt burns the OTP.
	if _, err := svc.VerifyOTP(ctx, config.Investor, testPhone, "", testWrongOTP); !errors.Is(err, apperrors.ErrOTPExpired) {
		t.Fatalf("err = %v, want ErrOTPExpired after the last attempt", err)
	}
	if _, err := svc.VerifyOTP(ctx, config.Investor, testPhone, "", config.DefaultOTP); !errors.Is(err, apperrors.ErrOTPExpired) {
		t.Fatalf("err = %v, want ErrOTPExpired: the correct code must not work once locked", err)
	}
}

func TestOTPRequestNeedsAValidPhoneOrEmail(t *testing.T) {
	ctx := context.Background()
	svc, _ := newOTPAuthService(t)

	cases := []struct{ name, phone, email string }{
		{"neither", "", ""},
		{"blank", "  ", " "},
		{"invalid email", "", "not-an-email"},
		{"invalid phone", "12345", ""},
	}
	for _, tc := range cases {
		if err := svc.SendOTP(ctx, config.Investor, tc.phone, tc.email); !errors.Is(err, apperrors.ErrInvalidInput) {
			t.Errorf("SendOTP %s: err = %v, want ErrInvalidInput", tc.name, err)
		}
		if _, err := svc.VerifyOTP(ctx, config.Investor, tc.phone, tc.email, config.DefaultOTP); !errors.Is(err, apperrors.ErrInvalidInput) {
			t.Errorf("VerifyOTP %s: err = %v, want ErrInvalidInput", tc.name, err)
		}
	}
}

func TestSendEmailOTPStoresNormalizedEntry(t *testing.T) {
	ctx := context.Background()
	svc, mr := newOTPAuthService(t)

	if err := svc.SendOTP(ctx, config.Investor, "", testEmail); err != nil {
		t.Fatal(err)
	}
	key := config.OTPKeyPrefix + config.Investor + ":" + config.OTPPurposeLogin + ":" + config.Email + ":investor@example.com"
	raw, err := mr.Get(key)
	if err != nil {
		t.Fatalf("otp not stored under %s: %v", key, err)
	}
	var entry struct {
		Email, PhoneNumber, OTPHash string
	}
	if err := json.Unmarshal([]byte(raw), &entry); err != nil {
		t.Fatal(err)
	}
	if entry.Email != "investor@example.com" || entry.PhoneNumber != "" {
		t.Errorf("entry = %+v, want lower-cased email and no phone", entry)
	}
	if strings.Contains(raw, config.DefaultOTP) {
		t.Error("plain OTP must not be stored")
	}

	// The email has its own cooldown, independent of any phone number.
	if err := svc.SendOTP(ctx, config.Investor, "", "INVESTOR@example.com"); !errors.Is(err, apperrors.ErrOTPRateLimited) {
		t.Errorf("second email send: err = %v, want ErrOTPRateLimited", err)
	}
	if err := svc.SendOTP(ctx, config.Investor, testPhone, ""); err != nil {
		t.Errorf("phone send should not be blocked by email cooldown: %v", err)
	}
}

func TestEmailOTPCannotBeUsedForPhoneOrOtherPortal(t *testing.T) {
	ctx := context.Background()
	svc, _ := newOTPAuthService(t)
	svc.portals[config.Partner] = nil

	if err := svc.SendOTP(ctx, config.Investor, "", testEmail); err != nil {
		t.Fatal(err)
	}
	// No OTP was sent to the phone, so the email's OTP must not log the phone in.
	if _, err := svc.VerifyOTP(ctx, config.Investor, testPhone, "", config.DefaultOTP); !errors.Is(err, apperrors.ErrOTPExpired) {
		t.Errorf("phone verify with email OTP: err = %v, want ErrOTPExpired", err)
	}
	// Same email on the partner portal has no OTP either.
	if _, err := svc.VerifyOTP(ctx, config.Partner, "", testEmail, config.DefaultOTP); !errors.Is(err, apperrors.ErrOTPExpired) {
		t.Errorf("partner verify with investor OTP: err = %v, want ErrOTPExpired", err)
	}
	// Wrong code for the email counts down attempts like a phone OTP.
	_, err := svc.VerifyOTP(ctx, config.Investor, "", testEmail, testWrongOTP)
	var invalidErr *apperrors.InvalidOTPError
	if !errors.As(err, &invalidErr) || invalidErr.AttemptsRemaining != testMaxAttempts-1 {
		t.Errorf("wrong email OTP: err = %v, want InvalidOTPError with %d attempts left", err, testMaxAttempts-1)
	}
}

func TestMalformedOTPDoesNotUseAnAttempt(t *testing.T) {
	ctx := context.Background()
	svc, _ := newOTPAuthService(t)

	if err := svc.SendOTP(ctx, config.Investor, testPhone, ""); err != nil {
		t.Fatal(err)
	}
	for _, otp := range []string{"", "12ab56", "12345", "1234567"} {
		if _, err := svc.VerifyOTP(ctx, config.Investor, testPhone, "", otp); !errors.Is(err, apperrors.ErrInvalidInput) {
			t.Errorf("otp %q: err = %v, want ErrInvalidInput", otp, err)
		}
	}
	_, err := svc.VerifyOTP(ctx, config.Investor, testPhone, "", testWrongOTP)
	var invalidErr *apperrors.InvalidOTPError
	if !errors.As(err, &invalidErr) || invalidErr.AttemptsRemaining != testMaxAttempts-1 {
		t.Errorf("first real wrong attempt: err = %v, want %d attempts left", err, testMaxAttempts-1)
	}
}

func TestPartnerPortalLogsInByEmailOnly(t *testing.T) {
	cases := []struct {
		name, phone, email string
		want               models.LoginIdentifier
		wantErr            bool
	}{
		{name: "phone only is rejected", phone: testPhone, wantErr: true},
		{name: "email is used", email: "Studio@Example.com", want: models.LoginIdentifier{Type: config.Email, Value: "studio@example.com"}},
		{name: "phone is ignored when email is sent", phone: testPhone, email: "studio@example.com", want: models.LoginIdentifier{Type: config.Email, Value: "studio@example.com"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveLoginContact(config.Partner, tc.phone, tc.email)
			if tc.wantErr {
				if !errors.Is(err, apperrors.ErrInvalidInput) {
					t.Fatalf("err = %v, want ErrInvalidInput", err)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("got %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}
}

func TestInvestorPortalStillPrefersPhone(t *testing.T) {
	got, err := resolveLoginContact(config.Investor, testPhone, "investor@example.com")
	if err != nil || got.Type != config.PhoneNumber {
		t.Fatalf("got %+v, %v; want the phone number", got, err)
	}
}
