package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"backend/config"
	"backend/internal/user/models"
)

// fakePartnerLoginStore records what the partner login asks of the database.
type fakePartnerLoginStore struct {
	partner               *models.PartnerUser
	isNew                 bool
	existingKYC           *models.KYC
	createOrgErr          error
	createdOrgFor         []uuid.UUID
	createdOrgEmails      []string
	createdKYCs           []*models.KYC
	createdOrganizationID uuid.UUID
}

func (f *fakePartnerLoginStore) FindOrCreatePartner(_ context.Context, _ models.LoginIdentifier) (*models.PartnerUser, bool, error) {
	return f.partner, f.isNew, nil
}

func (f *fakePartnerLoginStore) CreateEmptyOrganization(_ context.Context, partnerUserID uuid.UUID, email string) (*models.Organization, error) {
	if f.createOrgErr != nil {
		return nil, f.createOrgErr
	}
	f.createdOrgFor = append(f.createdOrgFor, partnerUserID)
	f.createdOrgEmails = append(f.createdOrgEmails, email)
	f.createdOrganizationID = uuid.New()
	return &models.Organization{ID: f.createdOrganizationID, PartnerUserID: partnerUserID, Email: &email}, nil
}

func (f *fakePartnerLoginStore) CreateKYC(_ context.Context, kyc *models.KYC) error {
	f.createdKYCs = append(f.createdKYCs, kyc)
	return nil
}

func (f *fakePartnerLoginStore) FindOrganizationKYC(_ context.Context, _ uuid.UUID) (*models.KYC, error) {
	return f.existingKYC, nil
}

func newTestPartnerAccount(store *fakePartnerLoginStore) *PartnerAccountService {
	return &PartnerAccountService{newLoginStore: func(*gorm.DB) partnerLoginStore { return store }}
}

func testPartner() *models.PartnerUser {
	email := "partner@example.com"
	return &models.PartnerUser{ID: uuid.New(), Email: &email, Status: config.StatusActive}
}

func TestNewPartnerGetsOrganizationWithPendingKYC(t *testing.T) {
	partner := testPartner()
	store := &fakePartnerLoginStore{partner: partner, isNew: true}

	sess, isNew, err := newTestPartnerAccount(store).LoginAccount(context.Background(), nil, models.LoginIdentifier{Type: config.Email, Value: *partner.Email})
	if err != nil {
		t.Fatal(err)
	}
	if !isNew {
		t.Error("isNew = false, want true")
	}
	if len(store.createdOrgFor) != 1 || store.createdOrgFor[0] != partner.ID {
		t.Fatalf("organizations created for %v, want one for %s", store.createdOrgFor, partner.ID)
	}
	if store.createdOrgEmails[0] != *partner.Email {
		t.Errorf("organization email = %q, want the partner's login email %q", store.createdOrgEmails[0], *partner.Email)
	}
	if len(store.createdKYCs) != 1 {
		t.Fatalf("created %d kyc records, want 1", len(store.createdKYCs))
	}
	kyc := store.createdKYCs[0]
	if kyc.Status != models.KYCStatusPending || kyc.VerificationType != models.VerificationTypeOrganization {
		t.Errorf("kyc = %s/%s, want PENDING/ORGANIZATION", kyc.Status, kyc.VerificationType)
	}
	if kyc.OrganizationID == nil || *kyc.OrganizationID != store.createdOrganizationID || kyc.InvestorUserID != nil {
		t.Errorf("kyc subject = org %v investor %v, want the new organization only", kyc.OrganizationID, kyc.InvestorUserID)
	}
	if sess.KYCStatus != string(models.KYCStatusPending) || sess.Email != *partner.Email || sess.ProfileID != partner.ID.String() {
		t.Errorf("session = %+v, want PENDING kyc, partner email and id", sess)
	}
}

func TestReturningPartnerDoesNotGetAnotherOrganization(t *testing.T) {
	store := &fakePartnerLoginStore{
		partner:     testPartner(),
		existingKYC: &models.KYC{Status: models.KYCStatusSubmitted},
	}

	sess, isNew, err := newTestPartnerAccount(store).LoginAccount(context.Background(), nil, models.LoginIdentifier{Type: config.Email, Value: "partner@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if isNew || len(store.createdOrgFor) != 0 || len(store.createdKYCs) != 0 {
		t.Errorf("isNew=%v orgs=%d kycs=%d, want an existing login with nothing created", isNew, len(store.createdOrgFor), len(store.createdKYCs))
	}
	if sess.KYCStatus != string(models.KYCStatusSubmitted) {
		t.Errorf("KYCStatus = %q, want the organization's current status", sess.KYCStatus)
	}
}

func TestPartnerLoginFailsWhenOrganizationCannotBeCreated(t *testing.T) {
	createErr := errors.New("db down")
	store := &fakePartnerLoginStore{partner: testPartner(), isNew: true, createOrgErr: createErr}

	_, _, err := newTestPartnerAccount(store).LoginAccount(context.Background(), nil, models.LoginIdentifier{Type: config.Email, Value: "partner@example.com"})
	if !errors.Is(err, createErr) {
		t.Fatalf("err = %v, want the creation error (so the login transaction rolls back)", err)
	}
	if len(store.createdKYCs) != 0 {
		t.Error("no KYC record should be created without an organization")
	}
}
