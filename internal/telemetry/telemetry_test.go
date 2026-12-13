package telemetry_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alex8obrien/flow/internal/telemetry"

	"github.com/stretchr/testify/require"
)

func TestInitialiseConfiguresTracer(t *testing.T) {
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

	cfg, err := telemetry.Initialise(t.Context(), server.URL)
	require.NoError(t, err)
	require.NotNil(t, cfg.TracerProvider)
	t.Cleanup(func() {
		require.NoError(t, cfg.Shutdown(context.Background()))
	})

	_, span := cfg.Tracer("otel_test").Start(t.Context(), "test.operation")
	require.True(t, span.IsRecording())
	span.End()
	require.NoError(t, cfg.TracerProvider.ForceFlush(t.Context()))
}
