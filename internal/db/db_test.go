package db_test

import (
	"context"
	"testing"

	"github.com/alex8obrien/flow/internal/db"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPool_InvalidDsn(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{name: "Empty DSN", url: ""},
		{name: "Malformed URL", url: "://postgresql"},
		{name: "Invalid Protocol Only", url: "psql://"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			pool, err := db.NewPool(t.Context(), test.url)
			require.Error(t, err)
			assert.Nil(t, pool)
		})
	}
}

func TestNewPool_CanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	pool, err := db.NewPool(ctx, "postgresql://postgres:postgres@127.0.0.1:1/postgres")

	require.Error(t, err)
	require.ErrorIs(t, err, context.Canceled)
	assert.Nil(t, pool)
}
