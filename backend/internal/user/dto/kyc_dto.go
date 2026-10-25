package dto

import (
	"time"

	"backend/internal/user/handler"
	"backend/internal/user/models"
)

// ReviewDocumentRequest is a verification decision on one document.
// rejected_reason is required unless status is VERIFIED; verified_by names the
// operator who checked the document.
type ReviewDocumentRequest struct {
	Status         string  `json:"status"`
	RejectedReason *string `json:"rejected_reason"`
	VerifiedBy     string  `json:"verified_by"`
}

func (r ReviewDocumentRequest) ToDecision() models.VerificationDecision {
	return models.VerificationDecision{
		Status:         models.VerificationStatus(r.Status),
		RejectedReason: r.RejectedReason,
		VerifiedBy:     r.VerifiedBy,
	}
}

// DocumentReviewResponse shows the reviewed document with its case and KYC as
// they are after the decision, so the caller sees how far it rolled up.
type DocumentReviewResponse struct {
	Document         VerificationDocumentResponse `json:"document"`
	VerificationCase VerificationCaseResponse     `json:"verification_case"`
	KYC              KYCResponse                  `json:"kyc"`
}

// The responses below use "" for values that aren't set yet.

type VerificationDocumentResponse struct {
	ID                 string    `json:"id"`
	VerificationCaseID string    `json:"verification_case_id"`
	DocumentType       string    `json:"document_type"`
	DocumentLink       string    `json:"document_link"`
	Status             string    `json:"status"`
	RejectedReason     string    `json:"rejected_reason"`
	VerifiedBy         string    `json:"verified_by"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type VerificationCaseResponse struct {
	ID               string    `json:"id"`
	KYCID            string    `json:"kyc_id"`
	VerificationType string    `json:"verification_type"`
	Status           string    `json:"status"`
	RejectedReason   string    `json:"rejected_reason"`
	VerifiedBy       string    `json:"verified_by"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type KYCResponse struct {
	ID               string    `json:"id"`
	VerificationType string    `json:"verification_type"`
	Status           string    `json:"status"`
	RejectedReason   string    `json:"rejected_reason"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func ToDocumentReviewResponse(review *handler.DocumentReview) DocumentReviewResponse {
	document, verificationCase, kyc := review.Document, review.VerificationCase, review.KYC
	return DocumentReviewResponse{
		Document: VerificationDocumentResponse{
			ID:                 document.ID.String(),
			VerificationCaseID: document.VerificationCaseID.String(),
			DocumentType:       string(document.DocumentType),
			DocumentLink:       valueOrEmpty(document.DocumentLink),
			Status:             string(document.Status),
			RejectedReason:     valueOrEmpty(document.RejectedReason),
			VerifiedBy:         valueOrEmpty(document.VerifiedBy),
			UpdatedAt:          document.UpdatedAt,
		},
		VerificationCase: VerificationCaseResponse{
			ID:               verificationCase.ID.String(),
			KYCID:            verificationCase.KYCID.String(),
			VerificationType: string(verificationCase.VerificationType),
			Status:           string(verificationCase.Status),
			RejectedReason:   valueOrEmpty(verificationCase.RejectedReason),
			VerifiedBy:       valueOrEmpty(verificationCase.VerifiedBy),
			UpdatedAt:        verificationCase.UpdatedAt,
		},
		KYC: KYCResponse{
			ID:               kyc.ID.String(),
			VerificationType: string(kyc.VerificationType),
			Status:           string(kyc.Status),
			RejectedReason:   valueOrEmpty(kyc.RejectedReason),
			UpdatedAt:        kyc.UpdatedAt,
		},
	}
}
