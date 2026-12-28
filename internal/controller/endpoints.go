package controller

import (
	"net/http"
	"uuid"

	"github.com/alex8obrien/flow/internal/domain"
	"github.com/alex8obrien/flow/internal/server"

	"github.com/labstack/echo/v5"
	"go.opentelemetry.io/otel/attribute"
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

	var dto CreateLinkDTO // TODO: Should it raise a new HTTP Error here or just return `err`
	if err := c.Bind(&dto); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	// Validate data from body
	if err := c.Validate(&dto); err != nil {
		return err
	}

	// Get userID from claims
	userID, err := echo.ContextGet[uuid.UUID](c, server.UserIDContextKey)
	if err != nil {
		return err
	}

	link, err := ctrl.srv.Create(ctx, userID, dto.DestinationURL, dto.DisplayName, dto.Description)
	if err != nil {
		return err
	}

	span.SetAttributes(attribute.String("link.id", link.ID.String()))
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
		return err
	}

	return c.Redirect(http.StatusTemporaryRedirect, link.String())
}
