package handler

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/spf13/viper"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	"backend/internal/user/models"
)

func TestParseRequiredDocuments(t *testing.T) {
	cases := []struct {
		name    string
		config  map[string][]string
		want    map[string][]models.DocumentType
		wantErr bool
	}{
		{
			name:   "keeps the configured order per user type",
			config: map[string][]string{config.Partner: {"organization_pan", "gst_verification"}, config.Investor: {"pan_card"}},
			want: map[string][]models.DocumentType{
				config.Partner:  {models.DocumentTypeOrgPAN, models.DocumentTypeGSTVerification},
				config.Investor: {models.DocumentTypePanCard},
			},
		},
		{name: "no config means no documents", config: nil, want: map[string][]models.DocumentType{}},
		{name: "unknown document type", config: map[string][]string{config.Partner: {"driving_licence"}}, wantErr: true},
		{name: "document listed twice", config: map[string][]string{config.Partner: {"organization_pan", "organization_pan"}}, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseRequiredDocuments(tc.config)
			if tc.wantErr {
				if !errors.Is(err, apperrors.ErrInvalidInput) {
					t.Fatalf("err = %v, want ErrInvalidInput", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			for userType, documentTypes := range tc.want {
				if !slices.Equal(got[userType], documentTypes) {
					t.Errorf("%s: got %v, want %v", userType, got[userType], documentTypes)
				}
			}
		})
	}
}

func TestNewPendingCaseAndDocument(t *testing.T) {
	kycID := uuid.New()
	verificationCase := newPendingCase(kycID, models.DocumentTypeCOI)
	document := newPendingDocument(verificationCase)

	if verificationCase.KYCID != kycID || verificationCase.VerificationType != models.DocumentTypeCOI ||
		verificationCase.Status != models.VerificationStatusPending {
		t.Errorf("case = %+v, want a PENDING certificate_of_incorporation case for the kyc", verificationCase)
	}
	if document.VerificationCaseID != verificationCase.ID || document.DocumentType != models.DocumentTypeCOI ||
		document.Status != models.VerificationStatusPending || document.DocumentLink != nil {
		t.Errorf("document = %+v, want a PENDING document for the case with no link yet", document)
	}
}

// TestEveryConfiguredDocumentIsValid checks the kyc section of every environment's
// config file, so a typo fails here instead of at startup.
func TestEveryConfiguredDocumentIsValid(t *testing.T) {
	for _, environment := range []string{"local", "uat", "prod"} {
		t.Run(environment, func(t *testing.T) {
			configFile := viper.New()
			configFile.SetConfigFile(filepath.Join("..", "..", "..", "config", environment+".yml"))
			if err := configFile.ReadInConfig(); err != nil {
				t.Fatal(err)
			}
			var kycConfig config.KYCConfig
			if err := configFile.UnmarshalKey("kyc", &kycConfig); err != nil {
				t.Fatal(err)
			}
			requiredDocuments, err := parseRequiredDocuments(kycConfig.Documents)
			if err != nil {
				t.Fatal(err)
			}
			if len(requiredDocuments[config.Partner]) == 0 {
				t.Error("no partner documents configured")
			}
		})
	}
}
