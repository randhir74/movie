package controller

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	apperrors "backend/internal/common-pkg/errors"
)

func TestWriteOTPError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		name        string
		err         error
		wantHandled bool
		wantStatus  int
		wantHeader  string
		wantField   string
		wantValue   float64
	}{
		{"cooldown", &apperrors.OTPCooldownError{RetryAfter: 1500 * time.Millisecond}, true, http.StatusTooManyRequests, "2", "resend_in", 2},
		{"wrong code", &apperrors.InvalidOTPError{AttemptsRemaining: 3}, true, http.StatusUnauthorized, "", "attempts_remaining", 3},
		{"expired", apperrors.ErrOTPExpired, true, http.StatusUnauthorized, "", "", 0},
		{"invalid input", fmt.Errorf("%w: bad phone", apperrors.ErrInvalidInput), true, http.StatusUnprocessableEntity, "", "", 0},
		{"other", errors.New("boom"), false, 0, "", "", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)

			if handled := writeOTPError(c, tc.err); handled != tc.wantHandled {
				t.Fatalf("handled = %v, want %v", handled, tc.wantHandled)
			}
			if !tc.wantHandled {
				return
			}
			if recorder.Code != tc.wantStatus {
				t.Errorf("status = %d, want %d", recorder.Code, tc.wantStatus)
			}
			if got := recorder.Header().Get("Retry-After"); got != tc.wantHeader {
				t.Errorf("Retry-After = %q, want %q", got, tc.wantHeader)
			}
			if tc.wantField != "" {
				var body map[string]any
				if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
					t.Fatal(err)
				}
				if body[tc.wantField] != tc.wantValue {
					t.Errorf("%s = %v, want %v", tc.wantField, body[tc.wantField], tc.wantValue)
				}
			}
		})
	}
}
