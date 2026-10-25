package controller

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	apperrors "backend/internal/common-pkg/errors"
)

func TestWriteKYCError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{"invalid decision", apperrors.ErrInvalidInput, http.StatusUnprocessableEntity},
		{"unknown document", apperrors.ErrVerificationDocumentNotFound, http.StatusNotFound},
		{"missing case", apperrors.ErrVerificationCaseNotFound, http.StatusNotFound},
		{"missing kyc", apperrors.ErrKYCNotFound, http.StatusNotFound},
		{"anything else", errors.New("db down"), http.StatusInternalServerError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)
			writeKYCError(c, tc.err)
			if recorder.Code != tc.wantStatus {
				t.Errorf("status = %d, want %d", recorder.Code, tc.wantStatus)
			}
		})
	}
}
