package repository_test

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"
	"uuid"

	"github.com/alex8obrien/flow/internal/apperrors"
	"github.com/alex8obrien/flow/internal/domain"
	"github.com/alex8obrien/flow/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pashagolub/pgxmock/v6"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
	"go.opentelemetry.io/otel/trace/noop"
)

func TestPing(t *testing.T) {
	// Create mock pool
	pool, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer pool.Close()

	// Setup mock pool
	pool.ExpectPing()

	// Perform test
	repo := repository.NewLinkRepository(pool, noop.NewTracerProvider().Tracer("repository-test"))
	err = repo.Ping(t.Context())

	// Assert expectations
	require.NoError(t, err)
	require.NoError(t, pool.ExpectationsWereMet())
}

func TestPing_DBUnavailable(t *testing.T) {
	// Create mock pool
	pool, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer pool.Close()

	// Setup pool
	pool.ExpectPing().WillReturnError(pgconn.ErrConnClosed)

	// Create repository with mock pool
	repo := repository.NewLinkRepository(pool, noop.NewTracerProvider().Tracer("repository-test"))
	err = repo.Ping(t.Context())
	e, valid := errors.AsType[*apperrors.Error](err)

	// Assert expectations
	require.Error(t, err)
	require.True(t, valid)
	require.ErrorIs(t, e.AppErr, apperrors.ErrUnavailable, "unexpected error: %v", err)
	require.ErrorIs(t, e.Unwrap(), pgconn.ErrConnClosed, "unexpected error: %v", err)
	require.NoError(t, pool.ExpectationsWereMet())
}

func TestInsert(t *testing.T) {
	// Create mock pool
	pool, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer pool.Close()

	userID := uuid.NewV7()

	// Setup mock pool
	query := "INSERT INTO links (user_id, short_code, destination_url, display_name, description) VALUES ($1, $2, $3, $4, $5) RETURNING id, clicks, created_at;"
	expected := &domain.Link{
		ID:             uuid.NewV7(),
		UserID:         userID,
		ShortCode:      "abcdef",
		DestinationURL: "https://www.google.com",
		Clicks:         0,
		DisplayName:    "Google",
		Description:    "Google search engine",
		CreatedAt:      time.Now(),
	}

	pool.ExpectQuery(regexp.QuoteMeta(query)).
		WithArgs(expected.UserID, expected.ShortCode, expected.DestinationURL, expected.DisplayName, expected.Description).
		WillReturnRows(pgxmock.NewRows([]string{"id", "clicks", "created_at"}).AddRow(expected.ID, expected.Clicks, expected.CreatedAt))

	// Perform test
	repo := repository.NewLinkRepository(pool, noop.NewTracerProvider().Tracer("repository-test"))
	link, err := repo.Insert(t.Context(), &domain.Link{
		UserID:         userID,
		ShortCode:      "abcdef",
		DestinationURL: "https://www.google.com",
		DisplayName:    "Google",
		Description:    "Google search engine",
	})

	// Assert expectations
	require.NoError(t, err)
	assert.Equal(t, expected, link)
	require.NoError(t, pool.ExpectationsWereMet())
}

func TestInsert_ContextCancelled(t *testing.T) {
	// Create mock pool
	pool, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer pool.Close()

	// Cancel the test context on purpose
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// Setup mock pool
	userID := uuid.NewV7()
	query := "INSERT INTO links (user_id, short_code, destination_url, display_name, description) VALUES ($1, $2, $3, $4, $5) RETURNING id, clicks, created_at;"
	pool.ExpectQuery(regexp.QuoteMeta(query)).
		WithArgs(userID, "abcdef", "https://www.google.com", "Google", "Google search engine").
		WillReturnError(context.Canceled)

	// Perform test
	repo := repository.NewLinkRepository(pool, noop.NewTracerProvider().Tracer("repository-test"))
	link, err := repo.Insert(ctx, &domain.Link{
		UserID:         userID,
		ShortCode:      "abcdef",
		DestinationURL: "https://www.google.com",
		DisplayName:    "Google",
		Description:    "Google search engine",
	})

	// Assert expectations
	require.ErrorIs(t, err, context.Canceled)
	require.Nil(t, link)
	require.NoError(t, pool.ExpectationsWereMet())
}

const findQuery = "UPDATE links SET clicks = clicks + 1 WHERE short_code = $1 RETURNING id, destination_url;"

func TestFindByShortCode(t *testing.T) {
	// Create mock pool
	pool, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer pool.Close()

	// Setup mock pool
	expected := &domain.Link{ID: uuid.NewV7(), DestinationURL: "https://www.google.com"}
	pool.ExpectQuery(regexp.QuoteMeta(findQuery)).
		WithArgs("abc123").
		WillReturnRows(pgxmock.NewRows([]string{"id", "destination_url"}).
			AddRow(expected.ID, expected.DestinationURL))

	// Perform test
	repo := repository.NewLinkRepository(pool, noop.NewTracerProvider().Tracer("repository-test"))
	link, err := repo.FindByShortCode(t.Context(), "abc123")

	// Assert expectations
	require.NoError(t, err)
	assert.Equal(t, expected, link)
	require.NoError(t, pool.ExpectationsWereMet())
}

func TestFindByShortCode_NotFound(t *testing.T) {
	// Create mock pool
	pool, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer pool.Close()

	// Setup mock pool
	pool.ExpectQuery(regexp.QuoteMeta(findQuery)).
		WithArgs("wrong-short-code").
		WillReturnError(pgx.ErrNoRows)

	// Perform test
	repo := repository.NewLinkRepository(pool, noop.NewTracerProvider().Tracer("repository-test"))
	link, err := repo.FindByShortCode(t.Context(), "wrong-short-code")
	e, valid := errors.AsType[*apperrors.Error](err)

	// Assert expectations
	require.Error(t, err)
	require.True(t, valid)
	require.ErrorIs(t, e.AppErr, apperrors.ErrNotFound, "unexpected error: %v", err)
	require.ErrorIs(t, e.Unwrap(), pgx.ErrNoRows, "unexpected error: %v", err)
	assert.Nil(t, link)
	require.NoError(t, pool.ExpectationsWereMet())
}

func TestFindByShortCode_QueryFailure(t *testing.T) {
	// Create mock pool
	pool, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer pool.Close()

	// Setup mock pool
	pool.ExpectQuery(regexp.QuoteMeta(findQuery)).
		WithArgs("abc123").
		WillReturnError(pgconn.ErrConnClosed)

	// Perform test
	repo := repository.NewLinkRepository(pool, noop.NewTracerProvider().Tracer("repository-test"))
	link, err := repo.FindByShortCode(t.Context(), "abc123")
	e, valid := errors.AsType[*apperrors.Error](err)

	// Assert expectations
	require.Error(t, err)
	require.True(t, valid)
	require.ErrorIs(t, e.AppErr, apperrors.ErrInternal, "unexpected error: %v", err)
	require.ErrorIs(t, e.Unwrap(), pgconn.ErrConnClosed, "unexpected error: %v", err)
	assert.Nil(t, link)
	require.NoError(t, pool.ExpectationsWereMet())
}

func TestFindByShortCode_Telemetry(t *testing.T) {
	// Setup telemetry
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	t.Cleanup(func() {
		require.NoError(t, provider.Shutdown(context.Background()))
	})

	// Create mock pool
	pool, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer pool.Close()

	// Setup mock pool
	expected := &domain.Link{ID: uuid.NewV7(), DestinationURL: "https://www.google.com"}
	pool.ExpectQuery(regexp.QuoteMeta(findQuery)).
		WithArgs("abc123").
		WillReturnRows(pgxmock.NewRows([]string{"id", "destination_url"}).
			AddRow(expected.ID, expected.DestinationURL))

	// Perform test
	repo := repository.NewLinkRepository(pool, provider.Tracer("repository-test"))
	link, err := repo.FindByShortCode(t.Context(), "abc123")
	spans := recorder.Ended()

	// Assert expectations
	require.NoError(t, err)
	require.NoError(t, pool.ExpectationsWereMet())
	assert.Equal(t, expected, link)

	// Assert telemetry expectations
	require.Len(t, spans, 1)
	assert.Equal(t, "db.links.find_link", spans[0].Name())
	assert.Contains(t, spans[0].Attributes(), semconv.DBSystemNamePostgreSQL)
	assert.Contains(t, spans[0].Attributes(), semconv.DBOperationName("UPDATE"))
	assert.Contains(t, spans[0].Attributes(), semconv.DBCollectionName("links"))
	assert.Contains(t, spans[0].Attributes(), semconv.DBQuerySummary("UPDATE links"))
}

func TestFindByShortCode_TelemetryWithError(t *testing.T) {
	// Setup telemetry
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	t.Cleanup(func() {
		require.NoError(t, provider.Shutdown(context.Background()))
	})

	// Create mock pool
	pool, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer pool.Close()

	// Setup mock pool
	pool.ExpectQuery(regexp.QuoteMeta(findQuery)).
		WithArgs("abc123").
		WillReturnError(pgconn.ErrConnClosed)

	// Perform test
	repo := repository.NewLinkRepository(pool, provider.Tracer("repository-test"))
	link, err := repo.FindByShortCode(t.Context(), "abc123")
	e, valid := errors.AsType[*apperrors.Error](err)
	spans := recorder.Ended()

	// Assert expectations
	require.Error(t, err)
	require.True(t, valid)
	require.ErrorIs(t, e.AppErr, apperrors.ErrInternal, "unexpected error: %v", err)
	require.ErrorIs(t, e.Unwrap(), pgconn.ErrConnClosed, "unexpected error: %v", err)
	require.NoError(t, pool.ExpectationsWereMet())
	assert.Nil(t, link)

	// Assert telemetry expectations
	require.Len(t, spans, 1)
	assert.Equal(t, "db.links.find_link", spans[0].Name())
	assert.Contains(t, spans[0].Attributes(), semconv.DBSystemNamePostgreSQL)
	assert.Contains(t, spans[0].Attributes(), semconv.DBOperationName("UPDATE"))
	assert.Contains(t, spans[0].Attributes(), semconv.DBCollectionName("links"))
	assert.Contains(t, spans[0].Attributes(), semconv.DBQuerySummary("UPDATE links"))
	assert.Equal(t, codes.Error, spans[0].Status().Code)
	assert.NotEmpty(t, spans[0].Status().Description)
}

func TestUserExists(t *testing.T) {
	// Create mock pool
	pool, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer pool.Close()

	// Setup mock pool
	authID := uuid.NewV7()
	expectedID := uuid.NewV7()
	pool.ExpectQuery(regexp.QuoteMeta("SELECT id FROM users WHERE auth_id = $1 AND deleted_at IS NULL;")).
		WithArgs(authID.String()).
		WillReturnRows(pgxmock.NewRows([]string{"id"}).
			AddRow(expectedID))

	// Perform test
	repo := repository.NewLinkRepository(pool, noop.NewTracerProvider().Tracer("repository-test"))
	userID, err := repo.UserExists(t.Context(), authID.String())

	// Assert expectations
	require.NoError(t, err)
	assert.Equal(t, expectedID, userID)
	require.NoError(t, pool.ExpectationsWereMet())
}
