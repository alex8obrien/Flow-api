package apperrors_test

import (
	"errors"
	"testing"

	"github.com/alex8obrien/flow/internal/apperrors"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewMatchesApplicationError(t *testing.T) {
	err := apperrors.New(apperrors.ErrInvalid, "invalid input")

	require.ErrorIs(t, err, apperrors.ErrInvalid)
	require.NotErrorIs(t, err, apperrors.ErrInternal)
	assert.Equal(t, "invalid input", err.Error())
}

func TestWrapMatchesApplicationErrorAndCause(t *testing.T) {
	cause := errors.New("database unavailable")
	err := apperrors.Wrap(apperrors.ErrUnavailable, cause, "request failed")

	require.ErrorIs(t, err, apperrors.ErrUnavailable)
	require.ErrorIs(t, err, cause)
	assert.Equal(t, "request failed", err.Error())
}
