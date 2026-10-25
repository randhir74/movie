package handler

import (
	"fmt"
	"slices"
	"strings"

	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
)

// decisionStatuses are the statuses a review can set. PENDING is only the
// starting state, never a decision.
var decisionStatuses = []models.VerificationStatus{
	models.VerificationStatusVerified,
	models.VerificationStatusRejected,
	models.VerificationStatusRequiresAction,
}

// normalizeDecision trims the decision and checks it: a known status, who
// decided, and a reason unless the document is VERIFIED (the reason is shown to
// the partner). A VERIFIED decision drops any reason.
func normalizeDecision(decision models.VerificationDecision) (models.VerificationDecision, error) {
	if !slices.Contains(decisionStatuses, decision.Status) {
		return decision, fmt.Errorf("%w: status must be one of %v", apperrors.ErrInvalidInput, decisionStatuses)
	}
	decision.VerifiedBy = strings.TrimSpace(decision.VerifiedBy)
	if decision.VerifiedBy == "" {
		decision.VerifiedBy = "SYSTEM"
	}
	if decision.Status == models.VerificationStatusVerified {
		decision.RejectedReason = nil
		return decision, nil
	}
	if decision.RejectedReason == nil || strings.TrimSpace(*decision.RejectedReason) == "" {
		return decision, fmt.Errorf("%w: rejected_reason is required when status is %s", apperrors.ErrInvalidInput, decision.Status)
	}
	reason := strings.TrimSpace(*decision.RejectedReason)
	decision.RejectedReason = &reason
	return decision, nil
}

// applyDecision writes a decision onto the status fields shared by documents
// and cases.
func applyDecision(status *models.VerificationStatus, rejectedReason, verifiedBy **string, decision models.VerificationDecision) {
	*status = decision.Status
	*rejectedReason = decision.RejectedReason
	*verifiedBy = &decision.VerifiedBy
}

// kycStatusFor is the KYC status implied by its cases:
//   - any case REJECTED or REQUIRES_ACTION → REQUIRES_ACTION (the partner fixes that document)
//   - every case VERIFIED → VERIFIED
//   - otherwise the KYC is still in progress: it keeps its status, except that
//     VERIFIED or REQUIRES_ACTION no longer hold and fall back to PENDING.
//
// A REJECTED KYC is a final decision on the whole KYC and is never changed here.
func kycStatusFor(current models.KYCStatus, verificationCases []models.VerificationCases) models.KYCStatus {
	if current == models.KYCStatusRejected {
		return current
	}
	allVerified := len(verificationCases) > 0
	for _, verificationCase := range verificationCases {
		switch verificationCase.Status {
		case models.VerificationStatusRejected, models.VerificationStatusRequiresAction:
			return models.KYCStatusRequiresAction
		case models.VerificationStatusVerified:
		default:
			allVerified = false
		}
	}
	if allVerified {
		return models.KYCStatusVerified
	}
	if current == models.KYCStatusVerified || current == models.KYCStatusRequiresAction {
		return models.KYCStatusPending
	}
	return current
}
