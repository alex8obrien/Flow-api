package controller_test

import (
	"context"
	"net/url"
	"time"
	"uuid"

	"github.com/alex8obrien/flow/internal/apperrors"
	"github.com/alex8obrien/flow/internal/domain"
	"github.com/alex8obrien/flow/internal/util"
)

type MockService struct {
}

func NewMockService() *MockService {
	return &MockService{}
}

func (srv *MockService) Health(_ context.Context) *domain.Readyz {
	r := domain.NewReadyz()
	r.DBChecked()
	return r
}

func (srv *MockService) Create(
	_ context.Context,
	_ uuid.UUID,
	_, _, _ string,
) (*domain.Link, error) {
	return &domain.Link{
		ID:             uuid.NewV7(),
		UserID:         uuid.NewV7(),
		ShortCode:      util.RandomShortCode(),
		DestinationURL: "https://example.com",
		DisplayName:    "Example",
		Description:    "Example Page",
		Clicks:         0,
		CreatedAt:      time.Now(),
	}, nil
}

func (srv *MockService) Redirect(_ context.Context, _ string) (*url.URL, error) {
	return url.Parse("https://example.com")
}

type BadMockService struct {
}

func NewBadMockService() *BadMockService {
	return &BadMockService{}
}

func (srv *BadMockService) Health(_ context.Context) *domain.Readyz {
	r := domain.NewReadyz()
	return r
}

func (srv *BadMockService) Create(
	_ context.Context,
	_ uuid.UUID,
	_, _, _ string,
) (*domain.Link, error) {
	return nil, apperrors.New(apperrors.ErrInvalid, "invalid data")
}

func (srv *BadMockService) Redirect(_ context.Context, _ string) (*url.URL, error) {
	return nil, apperrors.New(apperrors.ErrInvalid, "invalid data")
}
