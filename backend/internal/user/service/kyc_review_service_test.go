package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/handler"
	"backend/internal/user/models"
)

// inlineTransactions runs fn without a database.
type inlineTransactions struct{}

func (inlineTransactions) InTransaction(_ context.Context, fn func(tx *gorm.DB) error) error {
	return fn(nil)
}

type fakeDocumentReviewer struct {
	review      *handler.DocumentReview
	err         error
	gotDocument uuid.UUID
}

func (f *fakeDocumentReviewer) ApplyDocumentDecision(_ context.Context, documentID uuid.UUID, _ models.VerificationDecision) (*handler.DocumentReview, error) {
	f.gotDocument = documentID
	return f.review, f.err
}

type fakeOrganizationFinder struct{ organization *models.Organization }

func (f *fakeOrganizationFinder) GetByID(context.Context, string) (*models.Organization, error) {
	return f.organization, nil
}

// recordingSessionUpdater applies updates to one session and records whose
// sessions were updated.
type recordingSessionUpdater struct {
	session                models.UserSession
	gotUserType, gotUserID string
	err                    error
}

func (f *recordingSessionUpdater) UpdateUserSessions(_ context.Context, userType, profileID string, update func(*models.UserSession)) error {
	f.gotUserType, f.gotUserID = userType, profileID
	update(&f.session)
	return f.err
}

func newTestKYCReviewService(reviewer *fakeDocumentReviewer, organization *models.Organization, sessions *recordingSessionUpdater) *KYCReviewService {
	return &KYCReviewService{
		transactions:   inlineTransactions{},
		newReviewStore: func(*gorm.DB) documentReviewer { return reviewer },
		organizations:  &fakeOrganizationFinder{organization: organization},
		sessions:       sessions,
	}
}

func verifiedReview(organizationID uuid.UUID) *handler.DocumentReview {
	return &handler.DocumentReview{
		Document:         &models.VerificationDocuments{Status: models.VerificationStatusVerified},
		VerificationCase: &models.VerificationCases{Status: models.VerificationStatusVerified},
		KYC:              &models.KYC{ID: uuid.New(), OrganizationID: &organizationID, Status: models.KYCStatusVerified},
	}
}

var verifiedDecision = models.VerificationDecision{Status: models.VerificationStatusVerified, VerifiedBy: "ops"}

func TestReviewDocumentUpdatesThePartnersSessions(t *testing.T) {
	organization := &models.Organization{ID: uuid.New(), PartnerUserID: uuid.New()}
	reviewer := &fakeDocumentReviewer{review: verifiedReview(organization.ID)}
	sessions := &recordingSessionUpdater{session: models.UserSession{KYCStatus: string(models.KYCStatusPending)}}
	documentID := uuid.New()

	review, err := newTestKYCReviewService(reviewer, organization, sessions).ReviewDocument(context.Background(), documentID.String(), verifiedDecision)
	if err != nil {
		t.Fatal(err)
	}
	if reviewer.gotDocument != documentID {
		t.Errorf("reviewed document %s, want %s", reviewer.gotDocument, documentID)
	}
	if review.KYC.Status != models.KYCStatusVerified {
		t.Errorf("kyc status = %s, want VERIFIED", review.KYC.Status)
	}
	if sessions.gotUserType != config.Partner || sessions.gotUserID != organization.PartnerUserID.String() {
		t.Errorf("updated sessions of %s %s, want the organization's partner", sessions.gotUserType, sessions.gotUserID)
	}
	if sessions.session.KYCStatus != string(models.KYCStatusVerified) {
		t.Errorf("session kyc status = %s, want VERIFIED", sessions.session.KYCStatus)
	}
}

func TestReviewDocumentSucceedsWhenSessionsCannotBeUpdated(t *testing.T) {
	organization := &models.Organization{ID: uuid.New(), PartnerUserID: uuid.New()}
	reviewer := &fakeDocumentReviewer{review: verifiedReview(organization.ID)}
	sessions := &recordingSessionUpdater{err: errors.New("redis down")}

	if _, err := newTestKYCReviewService(reviewer, organization, sessions).ReviewDocument(context.Background(), uuid.NewString(), verifiedDecision); err != nil {
		t.Fatalf("err = %v, want success: the decision is already saved", err)
	}
}

func TestReviewDocumentErrors(t *testing.T) {
	t.Run("invalid document id", func(t *testing.T) {
		reviewer := &fakeDocumentReviewer{}
		_, err := newTestKYCReviewService(reviewer, nil, &recordingSessionUpdater{}).ReviewDocument(context.Background(), "not-a-uuid", verifiedDecision)
		if !errors.Is(err, apperrors.ErrInvalidInput) {
			t.Fatalf("err = %v, want ErrInvalidInput", err)
		}
	})
	t.Run("reviewer error is returned and sessions are untouched", func(t *testing.T) {
		reviewer := &fakeDocumentReviewer{err: apperrors.ErrVerificationDocumentNotFound}
		sessions := &recordingSessionUpdater{}
		_, err := newTestKYCReviewService(reviewer, nil, sessions).ReviewDocument(context.Background(), uuid.NewString(), verifiedDecision)
		if !errors.Is(err, apperrors.ErrVerificationDocumentNotFound) {
			t.Fatalf("err = %v, want ErrVerificationDocumentNotFound", err)
		}
		if sessions.gotUserID != "" {
			t.Error("sessions must not be updated when the decision fails")
		}
	})
}
