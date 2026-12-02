package server

import (
	echootel "github.com/labstack/echo-otel/v5"
	"github.com/labstack/echo/v5"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func NewEchoOtelConfig(
	appName string,
	tp *sdktrace.TracerProvider,
	p propagation.TextMapPropagator,
) echootel.Config {
	return echootel.Config{
		ServerName:     appName,
		TracerProvider: tp,
		Propagators:    p,
	}
}

func TelemetryMiddleware(e echootel.Config) echo.MiddlewareFunc {
	return echootel.NewMiddlewareWithConfig(e)
}
