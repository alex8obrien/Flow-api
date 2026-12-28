package server_test

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"time"
	"uuid"

	"github.com/alex8obrien/flow/internal/auth"
	"github.com/alex8obrien/flow/internal/repository"
	"github.com/alex8obrien/flow/internal/server"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v5"
	"github.com/pashagolub/pgxmock/v6"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace/noop"
)

const (
	authTestIssuer   = "https://auth.example.com"
	authTestAudience = "https://api.example.com"
	authTestKeyID    = "auth-test-key"
	userExistsQuery  = "SELECT id FROM users WHERE auth_id = $1 AND deleted_at IS NULL;"
)

func TestAuthMiddleware(t *testing.T) {
	verifier, token := newAuthTestVerifierAndToken(t)
	userAuthID := "auth-provider-user"
	expectedUserID := uuid.NewV7()

	tests := []struct {
		name       string
		header     string
		setupDB    func(pgxmock.PgxPoolIface)
		wantStatus int
		wantUserID uuid.UUID
	}{
		{
			name:       "missing authorization header",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "non bearer authorization header",
			header:     "Basic credentials",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "invalid access token",
			header:     "Bearer invalid",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:   "user lookup failure",
			header: "Bearer " + token,
			setupDB: func(pool pgxmock.PgxPoolIface) {
				pool.ExpectQuery(regexp.QuoteMeta(userExistsQuery)).
					WithArgs(userAuthID).
					WillReturnError(errors.New("database unavailable"))
			},
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:   "user not found",
			header: "Bearer " + token,
			setupDB: func(pool pgxmock.PgxPoolIface) {
				pool.ExpectQuery(regexp.QuoteMeta(userExistsQuery)).
					WithArgs(userAuthID).
					WillReturnRows(pgxmock.NewRows([]string{"id"}).AddRow(uuid.Nil()))
			},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:   "authenticated user",
			header: "Bearer " + token,
			setupDB: func(pool pgxmock.PgxPoolIface) {
				pool.ExpectQuery(regexp.QuoteMeta(userExistsQuery)).
					WithArgs(userAuthID).
					WillReturnRows(pgxmock.NewRows([]string{"id"}).AddRow(expectedUserID))
			},
			wantStatus: http.StatusNoContent,
			wantUserID: expectedUserID,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			pool, err := pgxmock.NewPool()
			require.NoError(t, err)
			defer pool.Close()
			if test.setupDB != nil {
				test.setupDB(pool)
			}

			linkRepo := repository.NewLinkRepository(pool, noop.NewTracerProvider().Tracer("auth-test"))
			middleware := server.NewAuthMiddleware(*linkRepo, *verifier)
			e := echo.New()
			e.GET("/protected", func(c *echo.Context) error {
				assert.Equal(t, test.wantUserID, c.Get(server.UserIDContextKey))
				return c.NoContent(http.StatusNoContent)
			}, middleware.Middleware)

			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if test.header != "" {
				req.Header.Set(echo.HeaderAuthorization, test.header)
			}
			recorder := httptest.NewRecorder()
			e.ServeHTTP(recorder, req)

			assert.Equal(t, test.wantStatus, recorder.Code)
			require.NoError(t, pool.ExpectationsWereMet())
		})
	}
}

func newAuthTestVerifierAndToken(t *testing.T) (*auth.Verifier, string) {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	jwks, err := json.Marshal(map[string]any{
		"keys": []map[string]string{{
			"kty": "RSA",
			"use": "sig",
			"alg": jwt.SigningMethodRS256.Alg(),
			"kid": authTestKeyID,
			"n":   base64.RawURLEncoding.EncodeToString(key.PublicKey.N.Bytes()),
			"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.PublicKey.E)).Bytes()),
		}},
	})
	require.NoError(t, err)

	verifier, err := auth.NewLocalResolver(auth.LocalConfig{
		IssuerURL:     authTestIssuer,
		RawJWK:        jwks,
		SigningMethod: jwt.SigningMethodRS256.Alg(),
		AudienceURL:   authTestAudience,
	})
	require.NoError(t, err)

	claims := jwt.MapClaims{
		"sub": "auth-provider-user",
		"iss": authTestIssuer,
		"iat": time.Now().Add(-time.Minute).Unix(),
		"exp": time.Now().Add(time.Hour).Unix(),
		"aud": authTestAudience,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = authTestKeyID
	signedToken, err := token.SignedString(key)
	require.NoError(t, err)

	return verifier, signedToken
}
