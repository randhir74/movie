package service

import (
	"context"
	"errors"
	"testing"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
)

func TestOTPIsOnlyValidForItsPurpose(t *testing.T) {
	ctx := context.Background()
	svc, _ := newOTPService(t)
	contact := models.LoginIdentifier{Type: config.Email, Value: "user@example.com"}

	if err := svc.Send(ctx, config.AppUserType, config.OTPPurposeLogin, contact); err != nil {
		t.Fatal(err)
	}
	if err := svc.Verify(ctx, config.AppUserType, config.OTPPurposeAddContact, contact, config.DefaultOTP); !errors.Is(err, apperrors.ErrOTPExpired) {
		t.Errorf("login code used to add a contact: err = %v, want ErrOTPExpired", err)
	}
	// The add-contact purpose has its own cooldown, so sending is not blocked.
	if err := svc.Send(ctx, config.AppUserType, config.OTPPurposeAddContact, contact); err != nil {
		t.Errorf("add-contact send blocked by login cooldown: %v", err)
	}
	if err := svc.Verify(ctx, config.AppUserType, config.OTPPurposeLogin, contact, config.DefaultOTP); err != nil {
		t.Errorf("login code should still be valid for login: %v", err)
	}
}

func TestResolveContact(t *testing.T) {
	cases := []struct {
		name, phone, email string
		want               models.LoginIdentifier
		wantErr            bool
	}{
		{name: "phone", phone: "098765 43210", want: models.LoginIdentifier{Type: config.PhoneNumber, Value: "+919876543210"}},
		{name: "email lower-cased", email: " Asha@Studio.in ", want: models.LoginIdentifier{Type: config.Email, Value: "asha@studio.in"}},
		{name: "neither", wantErr: true},
		{name: "both: phone wins", phone: "9876543210", email: "asha@studio.in", want: models.LoginIdentifier{Type: config.PhoneNumber, Value: "+919876543210"}},
		{name: "invalid email", email: "asha@", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := contactResolver{phones: testPhoneNormalizer()}.resolve(tc.phone, tc.email)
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
