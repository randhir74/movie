package handler

import (
	"errors"
	"testing"

	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
)

func TestNormalizeDecision(t *testing.T) {
	reason := func(text string) *string { return &text }
	cases := []struct {
		name       string
		decision   models.VerificationDecision
		wantReason *string
		wantErr    bool
	}{
		{
			name:     "verified drops any reason",
			decision: models.VerificationDecision{Status: models.VerificationStatusVerified, RejectedReason: reason("old"), VerifiedBy: " ops@filmxfund.in "},
		},
		{
			name:       "rejected keeps the trimmed reason",
			decision:   models.VerificationDecision{Status: models.VerificationStatusRejected, RejectedReason: reason("  PAN is blurred "), VerifiedBy: "ops"},
			wantReason: reason("PAN is blurred"),
		},
		{name: "rejected needs a reason", decision: models.VerificationDecision{Status: models.VerificationStatusRejected, VerifiedBy: "ops"}, wantErr: true},
		{name: "requires action needs a non-blank reason", decision: models.VerificationDecision{Status: models.VerificationStatusRequiresAction, RejectedReason: reason("  "), VerifiedBy: "ops"}, wantErr: true},
		{name: "pending is not a decision", decision: models.VerificationDecision{Status: models.VerificationStatusPending, VerifiedBy: "ops"}, wantErr: true},
		{name: "unknown status", decision: models.VerificationDecision{Status: "APPROVED", VerifiedBy: "ops"}, wantErr: true},
		{name: "verified_by is required", decision: models.VerificationDecision{Status: models.VerificationStatusVerified, VerifiedBy: " "}, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeDecision(tc.decision)
			if tc.wantErr {
				if !errors.Is(err, apperrors.ErrInvalidInput) {
					t.Fatalf("err = %v, want ErrInvalidInput", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.VerifiedBy == "" || got.VerifiedBy[0] == ' ' {
				t.Errorf("VerifiedBy = %q, want it trimmed", got.VerifiedBy)
			}
			if (got.RejectedReason == nil) != (tc.wantReason == nil) ||
				(got.RejectedReason != nil && *got.RejectedReason != *tc.wantReason) {
				t.Errorf("RejectedReason = %v, want %v", got.RejectedReason, tc.wantReason)
			}
		})
	}
}

func TestKYCStatusFor(t *testing.T) {
	withStatuses := func(statuses ...models.VerificationStatus) []models.VerificationCases {
		verificationCases := make([]models.VerificationCases, 0, len(statuses))
		for _, status := range statuses {
			verificationCases = append(verificationCases, models.VerificationCases{Status: status})
		}
		return verificationCases
	}
	const (
		pending        = models.VerificationStatusPending
		verified       = models.VerificationStatusVerified
		rejected       = models.VerificationStatusRejected
		requiresAction = models.VerificationStatusRequiresAction
	)
	cases := []struct {
		name    string
		current models.KYCStatus
		cases   []models.VerificationCases
		want    models.KYCStatus
	}{
		{"every case verified", models.KYCStatusPending, withStatuses(verified, verified, verified), models.KYCStatusVerified},
		{"some cases still pending", models.KYCStatusPending, withStatuses(verified, pending), models.KYCStatusPending},
		{"submitted stays submitted while in review", models.KYCStatusSubmitted, withStatuses(verified, pending), models.KYCStatusSubmitted},
		{"a rejected document needs action", models.KYCStatusPending, withStatuses(verified, rejected, pending), models.KYCStatusRequiresAction},
		{"a document needing action needs action", models.KYCStatusVerified, withStatuses(verified, requiresAction), models.KYCStatusRequiresAction},
		{"fixed documents but others pending go back to pending", models.KYCStatusRequiresAction, withStatuses(verified, pending), models.KYCStatusPending},
		{"fixed documents and all verified", models.KYCStatusRequiresAction, withStatuses(verified, verified), models.KYCStatusVerified},
		{"a rejected kyc is final", models.KYCStatusRejected, withStatuses(verified, verified), models.KYCStatusRejected},
		{"no cases is never verified", models.KYCStatusPending, nil, models.KYCStatusPending},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := kycStatusFor(tc.current, tc.cases); got != tc.want {
				t.Errorf("kycStatusFor(%s) = %s, want %s", tc.current, got, tc.want)
			}
		})
	}
}
