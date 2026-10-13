package utils

import (
	"fmt"
	"strings"
	"unicode"

	apperrors "backend/internal/common-pkg/errors"
)

// NormalizePhone converts user input into E.164 (e.g. "+919876543210").
// Numbers without a country code are treated as Indian mobile numbers.
func NormalizePhone(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	hasPlus := strings.HasPrefix(raw, "+")

	var b strings.Builder
	for _, r := range raw {
		switch {
		case unicode.IsDigit(r):
			b.WriteRune(r)
		case r == '+' || r == ' ' || r == '-' || r == '(' || r == ')':
			// formatting characters are ignored
		default:
			return "", fmt.Errorf("%w: phone number contains invalid characters", apperrors.ErrInvalidInput)
		}
	}
	d := b.String()

	switch {
	case hasPlus:
		// already has a country code
	case len(d) == 10:
		d = "91" + d
	case len(d) == 11 && strings.HasPrefix(d, "0"):
		d = "91" + d[1:]
	case len(d) == 12 && strings.HasPrefix(d, "91"):
	default:
		return "", fmt.Errorf("%w: invalid phone number", apperrors.ErrInvalidInput)
	}

	if len(d) < 8 || len(d) > 15 {
		return "", fmt.Errorf("%w: invalid phone number", apperrors.ErrInvalidInput)
	}
	if len(d) == 12 && strings.HasPrefix(d, "91") && !strings.ContainsAny(d[2:3], "6789") {
		return "", fmt.Errorf("%w: invalid indian mobile number", apperrors.ErrInvalidInput)
	}
	return "+" + d, nil
}
