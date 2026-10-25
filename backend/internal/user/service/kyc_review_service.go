package service

import (
	"context"
	"fmt"
	"log"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/handler"
	"backend/internal/user/models"
)

// KYCReviewService records verification decisions on documents and rolls them
// up to the case and the KYC (KYCHandler.ApplyDocumentDecision).
//
// Every source of decisions goes through ReviewDocument: the on-call API today.
// To verify documents with a provider such as Decentro, add an adapter that
// calls the provider (or receives its webhook), turns the result into a
// models.VerificationDecision with VerifiedBy set to the provider, and calls
// ReviewDocument. Nothing here changes.
type KYCReviewService struct {
	transactions   TransactionRunner
	newReviewStore func(tx *gorm.DB) documentReviewer
	organizations  organizationFinder
	sessions       sessionUpdater
}

func NewKYCReviewService(
	transactions TransactionRunner,
	kycHandler *handler.KYCHandler,
	organizations organizationFinder,
	sessions sessionUpdater,
) *KYCReviewService {
	newReviewStore := func(tx *gorm.DB) documentReviewer { return kycHandler.WithTx(tx) }
	return &KYCReviewService{
		transactions:   transactions,
		newReviewStore: newReviewStore,
		organizations:  organizations,
		sessions:       sessions,
	}
}

// ReviewDocument applies decision to the document and returns the document,
// its case and its KYC as they are now.
func (s *KYCReviewService) ReviewDocument(ctx context.Context, documentID string, decision models.VerificationDecision) (*handler.DocumentReview, error) {
	documentId, err := uuid.Parse(documentID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid document id", apperrors.ErrInvalidInput)
	}

	var review *handler.DocumentReview
	err = s.transactions.InTransaction(ctx, func(tx *gorm.DB) error {
		review, err = s.newReviewStore(tx).ApplyDocumentDecision(ctx, documentId, decision)
		return err
	})
	if err != nil {
		return nil, err
	}

	if err := s.syncPartnerSessions(ctx, review.KYC); err != nil {
		// The DB is already updated; /partner/me shows the new status after the next login.
		log.Printf("[KYC] failed to update sessions for kyc %s: %v", review.KYC.ID, err)
	}
	return review, nil
}

// syncPartnerSessions copies the KYC status into the organization's partner's
// live sessions, which /partner/me reads.
func (s *KYCReviewService) syncPartnerSessions(ctx context.Context, kyc *models.KYC) error {
	if kyc.OrganizationID == nil {
		return nil // investor KYC isn't created yet
	}
	organization, err := s.organizations.GetByID(ctx, kyc.OrganizationID.String())
	if err != nil {
		return err
	}
	setKYCStatus := func(userSession *models.UserSession) { userSession.KYCStatus = string(kyc.Status) }
	return s.sessions.UpdateUserSessions(ctx, config.Partner, organization.PartnerUserID.String(), setKYCStatus)
}
