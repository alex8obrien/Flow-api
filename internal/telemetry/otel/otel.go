package otel

import (
	"context"

	"github.com/alex8obrien/flow/internal/telemetry/trace"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	oteltrace "go.opentelemetry.io/otel/trace"
)

type Config struct {
	ApplicationName string
	TracerProvider  *sdktrace.TracerProvider
	Propagator      propagation.TextMapPropagator
}

func Initialise(
	appName string,
	traceExporter sdktrace.SpanExporter,
) Config {
	// Create tracer provider
	tp := trace.NewProvider(traceExporter)
	propagator := propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	)

	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagator)

	return Config{
		ApplicationName: appName,
		TracerProvider:  tp,
		Propagator:      propagator,
	}
}

func (cfg Config) Tracer(name string) oteltrace.Tracer {
	return cfg.TracerProvider.Tracer(name)
}

func (cfg Config) Shutdown(ctx context.Context) error {
	return cfg.TracerProvider.Shutdown(ctx)
}
