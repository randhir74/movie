package handler

import (
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
	"backend/internal/user/repository"
)

// KYCHandler owns KYC records together with their verification cases and
// documents. Use it for anything KYC-related instead of the KYC repositories
// directly, so a KYC is never created without the documents it asks for.
type KYCHandler struct {
	kycRepo                   *repository.KYCRepository
	verificationCasesRepo     *repository.VerificationCasesRepository
	verificationDocumentsRepo *repository.VerificationDocumentsRepository
	requiredDocuments         map[string][]models.DocumentType
}

// NewKYCHandler returns an error if kycConfig names an unknown or repeated
// document type, so a bad config stops startup instead of a login.
func NewKYCHandler(
	kycRepo *repository.KYCRepository,
	verificationCasesRepo *repository.VerificationCasesRepository,
	verificationDocumentsRepo *repository.VerificationDocumentsRepository,
	kycConfig config.KYCConfig,
) (*KYCHandler, error) {
	requiredDocuments, err := parseRequiredDocuments(kycConfig.Documents)
	if err != nil {
		return nil, err
	}
	return &KYCHandler{
		kycRepo:                   kycRepo,
		verificationCasesRepo:     verificationCasesRepo,
		verificationDocumentsRepo: verificationDocumentsRepo,
		requiredDocuments:         requiredDocuments,
	}, nil
}

// WithTx returns a handler whose writes run in tx.
func (h *KYCHandler) WithTx(tx *gorm.DB) *KYCHandler {
	return &KYCHandler{
		kycRepo:                   h.kycRepo.WithTx(tx),
		verificationCasesRepo:     h.verificationCasesRepo.WithTx(tx),
		verificationDocumentsRepo: h.verificationDocumentsRepo.WithTx(tx),
		requiredDocuments:         h.requiredDocuments,
	}
}

// CreateKYC creates kyc and, for each document configured for userType, a
// PENDING verification case with its PENDING document (no file yet). Run it in
// a transaction (WithTx) so a KYC never exists without its cases.
func (h *KYCHandler) CreateKYC(ctx context.Context, userType string, kyc *models.KYC) error {
	if err := h.kycRepo.Create(ctx, kyc); err != nil {
		return err
	}
	for _, documentType := range h.requiredDocuments[userType] {
		verificationCase := newPendingCase(kyc.ID, documentType)
		if err := h.verificationCasesRepo.Create(ctx, verificationCase); err != nil {
			return err
		}
		if err := h.verificationDocumentsRepo.Create(ctx, newPendingDocument(verificationCase)); err != nil {
			return err
		}
	}
	return nil
}

// FindByOrganizationID returns the organization's KYC record or ErrKYCNotFound.
func (h *KYCHandler) FindByOrganizationID(ctx context.Context, organizationID uuid.UUID) (*models.KYC, error) {
	return h.kycRepo.FindByOrganizationID(ctx, organizationID)
}

// DocumentReview is a verification document after a decision was applied,
// with its case and KYC record as they are now.
type DocumentReview struct {
	Document         *models.VerificationDocuments
	VerificationCase *models.VerificationCases
	KYC              *models.KYC
}

// ApplyDocumentDecision records decision on the document and rolls the result
// up: the document's case takes the same status (one document per case), and
// the KYC status is recomputed from all of its cases (kycStatusFor). It doesn't
// care who made the decision, so an operator and a provider such as Decentro
// go through the same path. Run it in a transaction (WithTx): it locks the KYC
// row, so decisions on documents of the same KYC apply one at a time.
func (h *KYCHandler) ApplyDocumentDecision(ctx context.Context, documentID uuid.UUID, decision models.VerificationDecision) (*DocumentReview, error) {
	decision, err := normalizeDecision(decision)
	if err != nil {
		return nil, err
	}
	document, err := h.verificationDocumentsRepo.GetByID(ctx, documentID)
	if err != nil {
		return nil, err
	}
	verificationCase, err := h.verificationCasesRepo.GetByID(ctx, document.VerificationCaseID)
	if err != nil {
		return nil, err
	}
	// Lock before reading the other cases, so a concurrent decision on a sibling
	// document can't leave the KYC short of VERIFIED.
	kyc, err := h.kycRepo.GetByIDForUpdate(ctx, verificationCase.KYCID)
	if err != nil {
		return nil, err
	}

	applyDecision(&document.Status, &document.RejectedReason, &document.VerifiedBy, decision)
	if err := h.verificationDocumentsRepo.Update(ctx, document); err != nil {
		return nil, err
	}
	applyDecision(&verificationCase.Status, &verificationCase.RejectedReason, &verificationCase.VerifiedBy, decision)
	if err := h.verificationCasesRepo.Update(ctx, verificationCase); err != nil {
		return nil, err
	}

	verificationCases, err := h.verificationCasesRepo.ListByKYCID(ctx, kyc.ID)
	if err != nil {
		return nil, err
	}
	if status := kycStatusFor(kyc.Status, verificationCases); status != kyc.Status {
		kyc.Status = status
		if status == models.KYCStatusVerified {
			kyc.RejectedReason = nil
		}
		if err := h.kycRepo.Update(ctx, kyc); err != nil {
			return nil, err
		}
	}
	return &DocumentReview{Document: document, VerificationCase: verificationCase, KYC: kyc}, nil
}

func newPendingCase(kycID uuid.UUID, documentType models.DocumentType) *models.VerificationCases {
	return &models.VerificationCases{
		ID:               uuid.New(),
		KYCID:            kycID,
		VerificationType: documentType,
		Status:           models.VerificationStatusPending,
	}
}

func newPendingDocument(verificationCase *models.VerificationCases) *models.VerificationDocuments {
	return &models.VerificationDocuments{
		ID:                 uuid.New(),
		VerificationCaseID: verificationCase.ID,
		DocumentType:       verificationCase.VerificationType,
		Status:             models.VerificationStatusPending,
	}
}

// parseRequiredDocuments checks the configured document lists against
// models.DocumentTypes.
func parseRequiredDocuments(documentsByUserType map[string][]string) (map[string][]models.DocumentType, error) {
	requiredDocuments := make(map[string][]models.DocumentType, len(documentsByUserType))
	for userType, documentNames := range documentsByUserType {
		documentTypes := make([]models.DocumentType, 0, len(documentNames))
		for _, documentName := range documentNames {
			documentType := models.DocumentType(documentName)
			if !slices.Contains(models.DocumentTypes, documentType) {
				return nil, fmt.Errorf("%w: kyc.documents.%s: unknown document type %q", apperrors.ErrInvalidInput, userType, documentName)
			}
			if slices.Contains(documentTypes, documentType) {
				return nil, fmt.Errorf("%w: kyc.documents.%s: %q is listed twice", apperrors.ErrInvalidInput, userType, documentName)
			}
			documentTypes = append(documentTypes, documentType)
		}
		requiredDocuments[userType] = documentTypes
	}
	return requiredDocuments, nil
}
