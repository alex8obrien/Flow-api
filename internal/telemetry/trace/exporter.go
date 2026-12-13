package trace

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"

	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// NewHTTPExporter creates an OTLP HTTP exporter using endpointURL as-is, including its scheme and path.
func NewHTTPExporter(ctx context.Context, endpointURL string) (sdktrace.SpanExporter, error) {
	parsedEndpoint, err := url.ParseRequestURI(endpointURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse otlp trace endpoint url: %w", err)
	}
	if (parsedEndpoint.Scheme != "https" && parsedEndpoint.Scheme != "http") || parsedEndpoint.Host == "" {
		return nil, errors.New("otlp trace endpoint url must use http or https and include a host")
	}

	exporter, err := otlptracehttp.New(ctx, otlptracehttp.WithEndpointURL(endpointURL))
	if err != nil {
		return nil, fmt.Errorf("create otlp trace exporter: %w", err)
	}

	return exporter, nil
}

func NewIOWriterExporter(w io.Writer) (sdktrace.SpanExporter, error) {
	exporter, err := stdouttrace.New(
		stdouttrace.WithPrettyPrint(),
		stdouttrace.WithWriter(w),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create io writer trace exporter: %w", err)
	}

	return exporter, nil
}
