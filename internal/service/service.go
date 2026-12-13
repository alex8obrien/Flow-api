package service

import (
	"context"
	"net/url"

	"github.com/alex8obrien/flow/internal/apperrors"
	"github.com/alex8obrien/flow/internal/domain"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type LinkService struct {
	repo   LinkRepository
	tracer trace.Tracer
}

func NewLinkService(repo LinkRepository, tracer trace.Tracer) *LinkService {
	return &LinkService{repo: repo, tracer: tracer}
}

func (srv *LinkService) Health(ctx context.Context) *domain.Readyz {
	ctx, span := srv.tracer.Start(ctx, "links.health", trace.WithSpanKind(trace.SpanKindInternal))
	defer span.End()

	// Define responses, assumes a negative state
	r := domain.NewReadyz()

	// Ping Database
	if err := srv.repo.Ping(ctx); err == nil {
		r.DBChecked()
	}

	span.SetAttributes(attribute.String("health.status", string(r.Overall())))
	return r
}

func (srv *LinkService) Create(
	ctx context.Context,
	destinationURL, displayName, description string,
) (*domain.Link, error) {
	ctx, span := srv.tracer.Start(ctx, "links.create", trace.WithSpanKind(trace.SpanKindInternal))
	defer span.End()

	// Build Link
	link, err := domain.NewLink(destinationURL, displayName, description)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	link, err = srv.repo.Insert(ctx, link)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "repository insert failed")
		return nil, err
	}

	span.SetAttributes(attribute.String("link.id", link.ID.String()))
	span.SetStatus(codes.Ok, "link created")
	return link, nil
}

func (srv *LinkService) Redirect(ctx context.Context, shortCode string) (*url.URL, error) {
	ctx, span := srv.tracer.Start(ctx, "links.redirect", trace.WithSpanKind(trace.SpanKindInternal))
	defer span.End()

	if len(shortCode) != domain.ShortCodeMaximumLength {
		err := apperrors.New(apperrors.ErrInvalid, "invalid id length")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	link, err := srv.repo.FindByShortCode(ctx, shortCode)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "repository find failed")
		return nil, err
	}

	// Build URL
	destinationURL, err := url.Parse(link.DestinationURL)
	if err != nil {
		err = apperrors.Wrap(apperrors.ErrInvalid, err, "destination url parsing failed")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	span.SetAttributes(attribute.String("link.id", link.ID.String()))
	span.SetStatus(codes.Ok, "link redirected")
	return destinationURL, nil
}
