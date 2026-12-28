package domain_test

import (
	"testing"
	"uuid"

	"github.com/alex8obrien/flow/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewLink(t *testing.T) {
	link, err := domain.NewLink(
		uuid.NewV7(),
		"https://google.com/",
		"Google",
		"Search",
	)

	require.NoError(t, err)
	assert.Equal(t, "https://google.com", link.DestinationURL)
	assert.Equal(t, "Google", link.DisplayName)
	assert.Equal(t, "Search", link.Description)
	assert.Len(t, link.ShortCode, domain.ShortCodeMaximumLength)
	assert.Zero(t, link.Clicks)
	assert.True(t, link.CreatedAt.IsZero())
}

func TestNewLink_HTTPDestination(t *testing.T) {
	link, err := domain.NewLink(uuid.NewV7(), "http://example.com/", "Example", "Search")

	require.NoError(t, err)
	assert.Equal(t, "http://example.com", link.DestinationURL)
}

func TestNewLink_InvalidDestinationURLs(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{name: "empty", url: ""},
		{name: "missing host", url: "https://"},
		{name: "FTP is not allowed", url: "ftp://example.com"},
		{name: "relative URL", url: "/example"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			link, err := domain.NewLink(uuid.NewV7(), test.url, "Example", "")

			require.Error(t, err)
			assert.Nil(t, link)
		})
	}
}
