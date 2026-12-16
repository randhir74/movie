package utils

import (
	"fmt"
	"strings"

	"github.com/ttacon/libphonenumber"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
)

// PhoneNormalizer turns a mobile number as the user typed it into E.164
// (for example "+919876543210"), accepting only the countries allowed to sign up.
type PhoneNormalizer struct {
	allowedRegions map[string]bool
}

// NewPhoneNormalizer accepts numbers from the given ISO 3166 country codes.
func NewPhoneNormalizer(allowedRegions []string) *PhoneNormalizer {
	allowed := make(map[string]bool, len(allowedRegions))
	for _, region := range allowedRegions {
		allowed[strings.ToUpper(region)] = true
	}
	return &PhoneNormalizer{allowedRegions: allowed}
}

// Normalize validates the number for its country and returns it in E.164. A
// number without a "+" country code is read as config.DefaultPhoneRegion's, so
// "098765 43210" and "+91 98765 43210" are the same number.
func (n *PhoneNormalizer) Normalize(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	// libphonenumber reads letters as keypad digits ("1-800-FLOWERS"), so only
	// digits and formatting characters are let through.
	if strings.TrimLeft(raw, phoneCharacters) != "" {
		return "", fmt.Errorf("%w: phone number contains invalid characters", apperrors.ErrInvalidInput)
	}
	number, err := libphonenumber.Parse(raw, config.DefaultPhoneRegion)
	if err != nil || !libphonenumber.IsValidNumber(number) {
		return "", fmt.Errorf("%w: invalid phone number", apperrors.ErrInvalidInput)
	}
	if !n.allowedRegions[libphonenumber.GetRegionCodeForNumber(number)] {
		return "", fmt.Errorf("%w: %w", apperrors.ErrInvalidInput, apperrors.ErrUnsupportedCountry)
	}
	if !isMobile(libphonenumber.GetNumberType(number)) {
		return "", fmt.Errorf("%w: enter a mobile number", apperrors.ErrInvalidInput)
	}
	return libphonenumber.Format(number, libphonenumber.E164), nil
}

// phoneCharacters are the characters a typed or pasted phone number may contain.
const phoneCharacters = "+0123456789 -()."

func isMobile(numberType libphonenumber.PhoneNumberType) bool {
	return numberType == libphonenumber.MOBILE || numberType == libphonenumber.FIXED_LINE_OR_MOBILE
}
