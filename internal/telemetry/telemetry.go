package telemetry

import (
	"context"

	"github.com/alex8obrien/flow/internal/apperrors"
	"github.com/alex8obrien/flow/internal/telemetry/trace"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	oteltrace "go.opentelemetry.io/otel/trace"
)

type Config struct {
	TracerProvider *sdktrace.TracerProvider
}

func Initialise(
	ctx context.Context,
	otlpEndpoint string,
) (Config, error) {
	// Create shared otel resource
	r, err := resource.New(
		ctx,
		resource.WithOS(),
		resource.WithService(),
		resource.WithTelemetrySDK(),
		resource.WithHost(),
	)
	if err != nil {
		err = apperrors.Wrap(apperrors.ErrInternal, err, "error creating telemetry resource")
		return Config{}, err
	}

	// Create tracer
	tExp, err := trace.NewHTTPExporter(ctx, otlpEndpoint)
	if err != nil {
		err = apperrors.Wrap(apperrors.ErrInternal, err, "error creating telemetry exporter")
		return Config{}, err
	}
	tp := trace.NewProvider(r, tExp)

	otel.SetTracerProvider(tp)

	return Config{
		TracerProvider: tp,
	}, nil
}

func (cfg Config) Tracer(name string) oteltrace.Tracer {
	return cfg.TracerProvider.Tracer(name)
}

func (cfg Config) Shutdown(ctx context.Context) error {
	return cfg.TracerProvider.Shutdown(ctx)
}
