package controller

import (
	"net/http"

	"github.com/alex8obrien/flow/internal/domain"

	"github.com/labstack/echo/v5"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

func (ctrl *LinkController) Livez(c *echo.Context) error {
	return c.NoContent(http.StatusOK)
}

func (ctrl *LinkController) Readyz(c *echo.Context) error {
	ctx, span := ctrl.tracer.Start(
		c.Request().Context(),
		"controller.links.readyz",
		trace.WithSpanKind(trace.SpanKindInternal),
	)
	defer span.End()

	r := ctrl.srv.Health(ctx)
	code := http.StatusOK

	// Convert app status to http status code
	if r.Overall() != domain.OK {
		code = http.StatusServiceUnavailable
	}

	// Return response
	return c.JSON(code, r)
}

func (ctrl *LinkController) Create(c *echo.Context) error {
	ctx, span := ctrl.tracer.Start(
		c.Request().Context(),
		"controller.links.create",
		trace.WithSpanKind(trace.SpanKindInternal),
	)
	defer span.End()

	var dto CreateLinkDTO
	if err := c.Bind(&dto); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "bind failed")
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := c.Validate(&dto); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "validate failed")
		return err
	}

	link, err := ctrl.srv.Create(ctx, dto.DestinationURL, dto.DisplayName, dto.Description)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "create failed")
		return err
	}

	span.SetAttributes(attribute.String("link.id", link.ID.String()))
	span.SetStatus(codes.Ok, "link created")
	span.AddEvent("controller.links.create.completed")
	return c.JSON(http.StatusCreated, link)
}

func (ctrl *LinkController) Redirect(c *echo.Context) error {
	ctx, span := ctrl.tracer.Start(
		c.Request().Context(),
		"controller.links.redirect",
		trace.WithSpanKind(trace.SpanKindInternal),
	)
	defer span.End()

	id := c.Param("id")
	link, err := ctrl.srv.Redirect(ctx, id)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "redirect failed")
		return err
	}

	span.SetStatus(codes.Ok, "redirect started")
	span.AddEvent("controller.links.redirect.completed")
	return c.Redirect(http.StatusTemporaryRedirect, link.String())
}
