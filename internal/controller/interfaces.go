package controller

import (
	"context"
	"net/url"
	"uuid"

	"github.com/alex8obrien/flow/internal/domain"
)

type LinkService interface {
	Health(ctx context.Context) *domain.Readyz
	Create(
		ctx context.Context,
		userID uuid.UUID,
		destinationURL, displayName, description string,
	) (*domain.Link, error)
	Redirect(ctx context.Context, shortCode string) (*url.URL, error)
}
