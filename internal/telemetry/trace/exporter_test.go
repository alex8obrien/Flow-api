package trace_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	telemetrytrace "github.com/alex8obrien/flow/internal/telemetry/trace"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/sdk/resource"
)

func TestStdOutExporterWritesToConfiguredWriter(t *testing.T) {
	var output bytes.Buffer

	exporter, err := telemetrytrace.NewIOWriterExporter(&output)
	require.NoError(t, err)

	provider := telemetrytrace.NewProvider(resource.Default(), exporter)
	t.Cleanup(func() {
		require.NoError(t, provider.Shutdown(context.Background()))
	})

	_, span := provider.Tracer("trace_test").Start(t.Context(), "test.operation")
	span.End()

	require.NoError(t, provider.ForceFlush(t.Context()))
	assert.Contains(t, output.String(), "test.operation")
}

func TestHTTPExporterSendsSpans(t *testing.T) {
	type exportedRequest struct {
		path        string
		contentType string
		body        []byte
		err         error
	}

	requests := make(chan exportedRequest, 1)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		requests <- exportedRequest{
			path:        r.URL.Path,
			contentType: r.Header.Get("Content-Type"),
			body:        body,
			err:         err,
		}
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	exporter, err := telemetrytrace.NewHTTPExporter(t.Context(), server.URL+"/v1/traces")
	require.NoError(t, err)

	provider := telemetrytrace.NewProvider(resource.Default(), exporter)
	t.Cleanup(func() {
		require.NoError(t, provider.Shutdown(context.Background()))
	})

	_, span := provider.Tracer("trace_test").Start(t.Context(), "test.operation")
	span.End()

	require.NoError(t, provider.ForceFlush(t.Context()))
	request := <-requests
	require.NoError(t, request.err)
	assert.Equal(t, "/v1/traces", request.path)
	assert.Equal(t, "application/x-protobuf", request.contentType)
	assert.NotEmpty(t, request.body)
}

func TestHTTPExporterRejectsInvalidEndpointURL(t *testing.T) {
	_, err := telemetrytrace.NewHTTPExporter(t.Context(), "collector:4318")
	require.Error(t, err)
}
