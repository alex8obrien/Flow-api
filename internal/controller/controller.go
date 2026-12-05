package controller

import (
	"github.com/labstack/echo/v5"
	"go.opentelemetry.io/otel/trace"
)

type LinkController struct {
	srv      LinkService
	tracer   trace.Tracer
	authware echo.MiddlewareFunc
}

func NewController(srv LinkService, tracer trace.Tracer, authware echo.MiddlewareFunc) *LinkController {
	return &LinkController{srv: srv, tracer: tracer, authware: authware}
}

func (h *LinkController) Routes(e *echo.Echo) {
	e.GET("/livez", h.Livez)
	e.GET("/readyz", h.Readyz)
	e.POST("/links", h.Create, h.authware)
	e.GET("/:id", h.Redirect)
}
