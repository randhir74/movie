package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	redisclient "backend/internal/common-pkg/redis"
)

const (
	testPhone       = "9876543210"
	testWrongOTP    = "000000"
	testMaxAttempts = 3
	testCooldown    = 30 * time.Second
)

// newOTPAuthService builds an AuthService for the OTP paths, which only use Redis.
func newOTPAuthService(t *testing.T) (*AuthService, *miniredis.Miniredis) {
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
	portals := map[string]PortalAccount{config.Investor: nil}
	return NewAuthService(nil, nil, rc, nil, portals, cfg), mr
}

func TestSendOTPDuringCooldownReportsRemainingWait(t *testing.T) {
	ctx := context.Background()
	svc, mr := newOTPAuthService(t)

	if err := svc.SendOTP(ctx, config.Investor, testPhone); err != nil {
		t.Fatal(err)
	}
	mr.FastForward(10 * time.Second)

	err := svc.SendOTP(ctx, config.Investor, testPhone)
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

	if err := svc.SendOTP(ctx, config.Investor, testPhone); err != nil {
		t.Fatal(err)
	}

	for wantRemaining := testMaxAttempts - 1; wantRemaining > 0; wantRemaining-- {
		_, err := svc.VerifyOTP(ctx, config.Investor, testPhone, testWrongOTP)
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
	if _, err := svc.VerifyOTP(ctx, config.Investor, testPhone, testWrongOTP); !errors.Is(err, apperrors.ErrOTPExpired) {
		t.Fatalf("err = %v, want ErrOTPExpired after the last attempt", err)
	}
	if _, err := svc.VerifyOTP(ctx, config.Investor, testPhone, config.DefaultOTP); !errors.Is(err, apperrors.ErrOTPExpired) {
		t.Fatalf("err = %v, want ErrOTPExpired: the correct code must not work once locked", err)
	}
}
