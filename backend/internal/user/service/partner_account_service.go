package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
	"backend/internal/user/repository"
)

// PartnerAccountService is the partner portal's PortalAccount. Signup asks for
// nothing beyond the verified contact: the first login creates the partner, an
// empty organization and the organization's PENDING KYC record, all in the login
// transaction, so a partner never exists without them.
type PartnerAccountService struct {
	newLoginStore func(tx *gorm.DB) partnerLoginStore
	contacts      contactAttacher
}

func NewPartnerAccount(
	partnerRepo *repository.PartnerRepository,
	organizationRepo *repository.OrganizationRepository,
	kycRepo *repository.KYCRepository,
) *PartnerAccountService {
	newLoginStore := func(tx *gorm.DB) partnerLoginStore {
		return &partnerLoginRepositories{
			partnersRepo:      partnerRepo.WithTx(tx),
			organizationsRepo: organizationRepo.WithTx(tx),
			kyc:               kycRepo.WithTx(tx),
		}
	}
	return &PartnerAccountService{newLoginStore: newLoginStore, contacts: partnerRepo}
}

func (a *PartnerAccountService) LoginAccount(ctx context.Context, tx *gorm.DB, contact models.LoginIdentifier) (*models.UserSession, bool, error) {
	store := a.newLoginStore(tx)
	partner, isNew, err := store.FindOrCreatePartner(ctx, contact)
	if err != nil {
		return nil, false, err
	}

	var kyc *models.KYC
	if isNew {
		kyc, err = createOrganizationWithPendingKYC(ctx, store, partner.ID)
	} else {
		kyc, err = store.FindOrganizationKYC(ctx, partner.ID)
	}
	if err != nil {
		return nil, false, err
	}

	return &models.UserSession{
		ProfileID:   partner.ID.String(),
		PhoneNumber: deref(partner.PhoneNumber),
		Email:       deref(partner.Email),
		KYCStatus:   string(kyc.Status),
		Status:      partner.Status,
		CreatedAt:   partner.CreatedAt,
	}, isNew, nil
}

func (a *PartnerAccountService) AttachContact(ctx context.Context, profileID string, contact models.LoginIdentifier) error {
	return a.contacts.AttachContact(ctx, profileID, contact)
}

// createOrganizationWithPendingKYC creates the partner's empty organization and
// its KYC record (type ORGANIZATION, status PENDING).
func createOrganizationWithPendingKYC(ctx context.Context, store partnerLoginStore, partnerUserID uuid.UUID) (*models.KYC, error) {
	organization, err := store.CreateEmptyOrganization(ctx, partnerUserID)
	if err != nil {
		return nil, err
	}
	kyc := &models.KYC{
		ID:               uuid.New(),
		OrganizationID:   &organization.ID,
		VerificationType: models.VerificationTypeOrganization,
		Status:           models.KYCStatusPending,
	}
	if err := store.CreateKYC(ctx, kyc); err != nil {
		return nil, err
	}
	return kyc, nil
}

// partnerLoginRepositories is the partnerLoginStore backed by the repositories.
type partnerLoginRepositories struct {
	partnersRepo      *repository.PartnerRepository
	organizationsRepo *repository.OrganizationRepository
	kyc               *repository.KYCRepository
}

func (r *partnerLoginRepositories) FindOrCreatePartner(ctx context.Context, contact models.LoginIdentifier) (*models.PartnerUser, bool, error) {
	switch contact.Type {
	case config.PhoneNumber:
		return r.partnersRepo.FindOrCreateByPhone(ctx, contact.Value)
	case config.Email:
		return r.partnersRepo.FindOrCreateByEmail(ctx, contact.Value)
	default:
		return nil, false, fmt.Errorf("unsupported contact type %q", contact.Type)
	}
}

func (r *partnerLoginRepositories) CreateEmptyOrganization(ctx context.Context, partnerUserID uuid.UUID) (*models.Organization, error) {
	return r.organizationsRepo.CreateEmpty(ctx, partnerUserID)
}

func (r *partnerLoginRepositories) CreateKYC(ctx context.Context, kyc *models.KYC) error {
	return r.kyc.Create(ctx, kyc)
}

func (r *partnerLoginRepositories) FindOrganizationKYC(ctx context.Context, partnerUserID uuid.UUID) (*models.KYC, error) {
	organization, err := r.organizationsRepo.GetByPartnerUserID(ctx, partnerUserID)
	if err != nil {
		return nil, err
	}
	kyc, err := r.kyc.FindByOrganizationID(ctx, organization.ID)
	if errors.Is(err, apperrors.ErrKYCNotFound) {
		return nil, fmt.Errorf("organization %s has no kyc record: %w", organization.ID, err)
	}
	return kyc, err
}
