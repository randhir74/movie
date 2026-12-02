package service

import (
	"context"
	"errors"
	"testing"

	"gorm.io/gorm"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
)

// fakeOTPCodes accepts only acceptedOTP and records what was sent.
type fakeOTPCodes struct {
	acceptedOTP string
	sentTo      []models.LoginIdentifier
	sentFor     []string
}

func (f *fakeOTPCodes) Send(_ context.Context, _, purpose string, contact models.LoginIdentifier) error {
	f.sentTo = append(f.sentTo, contact)
	f.sentFor = append(f.sentFor, purpose)
	return nil
}

func (f *fakeOTPCodes) Verify(_ context.Context, _, purpose string, _ models.LoginIdentifier, otp string) error {
	if purpose != config.OTPPurposeAddContact || otp != f.acceptedOTP {
		return &apperrors.InvalidOTPError{AttemptsRemaining: 1}
	}
	return nil
}

// fakePortalAccount attaches contacts in memory, failing with attachErr if set.
type fakePortalAccount struct {
	attachErr error
	attached  []models.LoginIdentifier
}

func (f *fakePortalAccount) LoginAccount(context.Context, *gorm.DB, models.LoginIdentifier) (*models.UserSession, bool, error) {
	return nil, false, errors.New("not used")
}

func (f *fakePortalAccount) AttachContact(_ context.Context, _ string, contact models.LoginIdentifier) error {
	if f.attachErr != nil {
		return f.attachErr
	}
	f.attached = append(f.attached, contact)
	return nil
}

type fakeSessionUpdater struct{ sessions []*models.UserSession }

func (f *fakeSessionUpdater) UpdateUserSessions(_ context.Context, _, _ string, update func(*models.UserSession)) error {
	for _, sess := range f.sessions {
		update(sess)
	}
	return nil
}

func newTestContactService(portal *fakePortalAccount, sessions *fakeSessionUpdater) (*ContactService, *fakeOTPCodes) {
	codes := &fakeOTPCodes{acceptedOTP: config.DefaultOTP}
	portals := map[string]PortalAccount{config.Investor: portal}
	return NewContactService(codes, portals, sessions), codes
}

func investorSessionWithEmail() *models.UserSession {
	return &models.UserSession{UserType: config.Investor, ProfileID: "investor-1", Email: "investor@example.com"}
}

func TestAddContactAttachesPhoneAndUpdatesSessions(t *testing.T) {
	ctx := context.Background()
	portal := &fakePortalAccount{}
	otherSession := investorSessionWithEmail()
	svc, codes := newTestContactService(portal, &fakeSessionUpdater{sessions: []*models.UserSession{otherSession}})
	sess := investorSessionWithEmail()

	if err := svc.SendOTPCode(ctx, sess, "9876543210", ""); err != nil {
		t.Fatal(err)
	}
	if len(codes.sentFor) != 1 || codes.sentFor[0] != config.OTPPurposeAddContact {
		t.Fatalf("sent for %v, want one add_contact code", codes.sentFor)
	}

	updated, err := svc.VerifyOTPCode(ctx, sess, "9876543210", "", config.DefaultOTP)
	if err != nil {
		t.Fatal(err)
	}
	want := models.LoginIdentifier{Type: config.PhoneNumber, Value: "+919876543210"}
	if len(portal.attached) != 1 || portal.attached[0] != want {
		t.Errorf("attached %v, want %v", portal.attached, want)
	}
	if updated.PhoneNumber != want.Value || otherSession.PhoneNumber != want.Value {
		t.Errorf("phone on returned session %q, other session %q; want %q on both", updated.PhoneNumber, otherSession.PhoneNumber, want.Value)
	}
	if sess.PhoneNumber != "" {
		t.Error("the caller's session must not be mutated")
	}
}

func TestAddContactRefusesATypeTheAccountAlreadyHas(t *testing.T) {
	ctx := context.Background()
	portal := &fakePortalAccount{}
	svc, codes := newTestContactService(portal, &fakeSessionUpdater{})
	sess := investorSessionWithEmail()

	if err := svc.SendOTPCode(ctx, sess, "", "other@example.com"); !errors.Is(err, apperrors.ErrContactAlreadySet) {
		t.Errorf("SendOTPCode: err = %v, want ErrContactAlreadySet", err)
	}
	if _, err := svc.VerifyOTPCode(ctx, sess, "", "other@example.com", config.DefaultOTP); !errors.Is(err, apperrors.ErrContactAlreadySet) {
		t.Errorf("VerifyCode: err = %v, want ErrContactAlreadySet", err)
	}
	if len(codes.sentTo) != 0 || len(portal.attached) != 0 {
		t.Error("nothing should be sent or attached")
	}
}

func TestAddContactWithWrongCodeAttachesNothing(t *testing.T) {
	portal := &fakePortalAccount{}
	svc, _ := newTestContactService(portal, &fakeSessionUpdater{})

	_, err := svc.VerifyOTPCode(context.Background(), investorSessionWithEmail(), "9876543210", "", "000000")
	if !errors.Is(err, apperrors.ErrInvalidOTP) {
		t.Fatalf("err = %v, want ErrInvalidOTP", err)
	}
	if len(portal.attached) != 0 {
		t.Error("a wrong code must not attach the contact")
	}
}

func TestAddContactOwnedByAnotherAccountIsRefused(t *testing.T) {
	inUse := &apperrors.ContactInUseError{ContactLabel: "mobile number"}
	svc, _ := newTestContactService(&fakePortalAccount{attachErr: inUse}, &fakeSessionUpdater{})

	_, err := svc.VerifyOTPCode(context.Background(), investorSessionWithEmail(), "9876543210", "", config.DefaultOTP)
	if !errors.Is(err, apperrors.ErrContactInUse) {
		t.Fatalf("err = %v, want ErrContactInUse", err)
	}
	if want := "This mobile number is linked to another account. Log in with it instead."; err.Error() != want {
		t.Errorf("message = %q, want %q", err.Error(), want)
	}
}
