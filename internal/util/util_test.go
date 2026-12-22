package util_test

import (
	"errors"
	"testing"

	"github.com/alex8obrien/flow/internal/apperrors"
	"github.com/alex8obrien/flow/internal/util"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCanonicaliseURL(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			"Standard URL",
			"https://google.com",
			"https://google.com",
		},
		{
			"Trailing Slash",
			"https://google.com/",
			"https://google.com",
		},
		{
			"Removes Frag",
			"https://en.wikipedia.org/wiki/Main_Page#content",
			"https://en.wikipedia.org/wiki/Main_Page",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := util.CanonicaliseURL(tt.input)

			require.NoError(t, err)
			assert.Equal(t, tt.expected, output)
		})
	}
}

func TestGenerateShortCode(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			"Google",
			"https://google.com",
			"NOJoH5uzNXHfrpIr8gVSELaoHbVXWt7ZRkRfgsJvRQB",
		},
		{
			"Amazon",
			"https://amazon.com",
			"JzIc60Uk5GpcCvxqDVtorhqOrv3Ud5HwilpmqHkWFWN",
		},
		{
			"alex8obrien",
			"https://alex8obrien.com",
			"21PWpJlA9Ul58CtpfDyzLDQiL34eYIGPjyCJvI5pRNfB",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := util.GenerateShortCode(tt.input)

			require.NoError(t, err)
			assert.Equal(t, tt.expected, output)
		})
	}
}

func TestValidateURL(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected error
	}{
		{
			"HTTPS URL",
			"https://google.com",
			nil,
		},
		{
			"HTTP URL",
			"http://google.com",
			nil,
		},
		{
			"Non-standard URL Scheme",
			"ftp://google.com/",
			apperrors.ErrInvalid,
		},
		{
			"SFTP URL",
			"sftp://google.com/",
			apperrors.ErrInvalid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Perform test
			err := util.ValidateURL(tt.input)

			// If no error is expected
			if tt.expected == nil {
				require.NoError(t, err)
			} else {
				// Assert expectations
				e, valid := errors.AsType[*apperrors.Error](err)
				require.True(t, valid)
				require.ErrorIs(t, e.AppErr, tt.expected, "unexpected error: %v", err)
			}
		})
	}
}

func TestValidateHTTPSURL(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected error
	}{
		{name: "HTTPS URL", input: "https://google.com"},
		{name: "HTTP URL", input: "http://google.com", expected: apperrors.ErrInvalid},
		{name: "FTP URL", input: "ftp://google.com", expected: apperrors.ErrInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := util.ValidateHTTPSURL(tt.input)
			if tt.expected == nil {
				require.NoError(t, err)
				return
			}

			e, valid := errors.AsType[*apperrors.Error](err)
			require.True(t, valid)
			require.ErrorIs(t, e.AppErr, tt.expected)
		})
	}
}
