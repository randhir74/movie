package utils

import (
	"errors"
	"testing"

	apperrors "backend/internal/common-pkg/errors"
)

func TestPhoneNormalizer(t *testing.T) {
	normalizer := NewPhoneNormalizer([]string{"IN", "gb"})
	cases := []struct {
		name, input, want string
		wantErr           error
	}{
		{name: "indian number without code", input: "98765 43210", want: "+919876543210"},
		{name: "indian number with trunk zero", input: "098765 43210", want: "+919876543210"},
		{name: "indian number with code", input: "+91 98765-43210", want: "+919876543210"},
		{name: "allowed foreign mobile", input: "+44 7400 123456", want: "+447400123456"},
		{name: "country not allowed", input: "+1 415 555 2671", wantErr: apperrors.ErrUnsupportedCountry},
		{name: "landline", input: "+91 11 2345 6789", wantErr: apperrors.ErrInvalidInput},
		{name: "too short", input: "12345", wantErr: apperrors.ErrInvalidInput},
		{name: "letters", input: "98765abcde", wantErr: apperrors.ErrInvalidInput},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizer.Normalize(tc.input)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("got %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}
