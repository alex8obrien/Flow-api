package trace_test

import (
	"context"
	"testing"

	telemetrytrace "github.com/alex8obrien/flow/internal/telemetry/trace"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestTracer(t *testing.T) {
	// Setup telemetry
	exporter := tracetest.NewInMemoryExporter()
	provider := telemetrytrace.NewProvider(resource.Default(), exporter)
	t.Cleanup(func() {
		require.NoError(t, provider.Shutdown(context.Background()))
	})

	// Define expected data
	spanName := "test.operation"
	eventName := "test_event"
	statusDescription := "success"
	attributeKey := "test.value"
	attributeValue := 1024

	// Create tracer and run test
	_, span := provider.Tracer("trace_test").Start(t.Context(), spanName)
	require.True(t, span.IsRecording())

	span.AddEvent(eventName)
	span.SetStatus(codes.Ok, statusDescription)
	span.SetAttributes(attribute.Int(attributeKey, attributeValue))
	span.End()

	require.NoError(t, provider.ForceFlush(t.Context()))
	spans := exporter.GetSpans().Snapshots()

	// Assert expectations
	require.False(t, span.IsRecording())
	require.Len(t, spans, 1)
	assert.Equal(t, spanName, spans[0].Name())
	assert.Equal(t, eventName, spans[0].Events()[0].Name)
	assert.Equal(t, codes.Ok, spans[0].Status().Code)
	assert.Contains(t, spans[0].Attributes(), attribute.Int(attributeKey, attributeValue))
}

func TestNewProviderWithoutExporter(t *testing.T) {
	provider := telemetrytrace.NewProvider(resource.Default(), nil)
	t.Cleanup(func() {
		require.NoError(t, provider.Shutdown(context.Background()))
	})

	_, span := provider.Tracer("trace_test").Start(t.Context(), "test.operation")
	require.True(t, span.IsRecording())
	span.End()
}
