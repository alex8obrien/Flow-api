package trace_test

import (
	"context"
	"testing"

	telemetrytrace "github.com/alex8obrien/flow/internal/telemetry/trace"

	"github.com/stretchr/testify/require"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

type testExporter struct {
	exported bool
}

func (e *testExporter) ExportSpans(_ context.Context, spans []sdktrace.ReadOnlySpan) error {
	e.exported = len(spans) > 0
	return nil
}

func (*testExporter) Shutdown(context.Context) error {
	return nil
}

func TestNewProviderCreatesTracerWithoutExporter(t *testing.T) {
	provider := telemetrytrace.NewProvider(nil)
	_, span := provider.Tracer("trace_test").Start(t.Context(), "test.operation")
	require.True(t, span.IsRecording())
	span.End()
	require.NoError(t, provider.Shutdown(t.Context()))
}

func TestNewProviderUsesInjectedExporter(t *testing.T) {
	exporter := &testExporter{}
	provider := telemetrytrace.NewProvider(exporter)

	_, span := provider.Tracer("trace_test").Start(t.Context(), "test.operation")
	span.End()
	require.NoError(t, provider.ForceFlush(t.Context()))
	require.True(t, exporter.exported)
	require.NoError(t, provider.Shutdown(t.Context()))
}
