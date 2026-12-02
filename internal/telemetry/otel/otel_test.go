package otel_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/alex8obrien/flow/internal/telemetry/otel"

	"github.com/stretchr/testify/require"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	oteltrace "go.opentelemetry.io/otel/trace"
)

type recordingExporter struct {
	mu                  sync.Mutex
	names               []string
	shutdownHasDeadline bool
}

func (e *recordingExporter) ExportSpans(_ context.Context, spans []sdktrace.ReadOnlySpan) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, span := range spans {
		e.names = append(e.names, span.Name())
	}
	return nil
}

func (e *recordingExporter) Shutdown(ctx context.Context) error {
	_, e.shutdownHasDeadline = ctx.Deadline()
	return nil
}

func TestInitialiseOtelUsesInjectedTraceExporter(t *testing.T) {
	exporter := &recordingExporter{}
	cfg := otel.Initialise("flow-test", exporter)

	ctx, span := cfg.Tracer("test").Start(t.Context(), "test.operation")
	require.True(t, oteltrace.SpanFromContext(ctx).SpanContext().IsValid())
	span.End()
	shutdownCtx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	require.NoError(t, cfg.Shutdown(shutdownCtx))

	exporter.mu.Lock()
	defer exporter.mu.Unlock()
	require.Equal(t, []string{"test.operation"}, exporter.names)
	require.True(t, exporter.shutdownHasDeadline)
}
