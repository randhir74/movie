package utils

import (
	"fmt"
	"net/mail"
	"strings"

	apperrors "backend/internal/common-pkg/errors"
)

// NormalizeEmail trims and lower-cases an email address and rejects anything that
// is not a bare address (no display name, no angle brackets).
func NormalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return "", fmt.Errorf("%w: invalid email", apperrors.ErrInvalidInput)
	}
	return email, nil
}
