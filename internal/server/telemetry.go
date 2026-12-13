package server

import (
	echootel "github.com/labstack/echo-otel/v5"
	"github.com/labstack/echo/v5"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func NewEchoOtelConfig(
	tp *sdktrace.TracerProvider,
) echootel.Config {
	return echootel.Config{
		TracerProvider: tp,
	}
}

func TelemetryMiddleware(e echootel.Config) echo.MiddlewareFunc {
	return echootel.NewMiddlewareWithConfig(e)
}
