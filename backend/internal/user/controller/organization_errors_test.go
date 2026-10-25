package controller

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	apperrors "backend/internal/common-pkg/errors"
)

func TestWriteOrganizationError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantField  string
	}{
		{"duplicate names the field", &apperrors.DuplicateValueError{Field: "cin"}, http.StatusConflict, "cin"},
		{"unknown duplicate", apperrors.ErrDuplicateValue, http.StatusConflict, ""},
		{"invalid input", apperrors.ErrInvalidInput, http.StatusUnprocessableEntity, ""},
		{"not found", apperrors.ErrOrganizationNotFound, http.StatusNotFound, ""},
		{"anything else", errors.New("db down"), http.StatusInternalServerError, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)
			writeOrganizationError(c, tc.err)

			if recorder.Code != tc.wantStatus {
				t.Errorf("status = %d, want %d", recorder.Code, tc.wantStatus)
			}
			var body map[string]any
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if field, _ := body["field"].(string); field != tc.wantField {
				t.Errorf("field = %q, want %q", field, tc.wantField)
			}
		})
	}
}
