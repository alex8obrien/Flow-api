package auth_test

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"testing"
	"time"
	"uuid"

	"github.com/alex8obrien/flow/internal/auth"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	kid      = "test-key-1"
	audience = "https://api.example.com"
	issuer   = "https://auth.example.com"
)

// newRSAKey generates a new RSA key set.
func newRSAKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	return key
}

// newJwksJSON builds a JWKS document containing the public key.
func newJwksJSON(t *testing.T, pub *rsa.PublicKey, kid string) json.RawMessage {
	t.Helper()
	jwks := map[string]any{
		"keys": []map[string]string{{
			"kty": "RSA",
			"use": "sig",
			"alg": "RS256",
			"kid": kid,
			"n":   base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
			"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
		}},
	}
	b, err := json.Marshal(jwks)
	if err != nil {
		t.Fatalf("marshal jwks: %v", err)
	}
	return b
}

// signToken signs a JWT token and returns the complete string.
func signToken(t *testing.T, key *rsa.PrivateKey, kid string, claims jwt.MapClaims) string {
	return signTokenWithMethod(t, key, kid, jwt.SigningMethodRS256, claims)
}

// signTokenWithMethod signs a JWT token using the requested method.
func signTokenWithMethod(
	t *testing.T,
	key *rsa.PrivateKey,
	kid string,
	method jwt.SigningMethod,
	claims jwt.MapClaims,
) string {
	t.Helper()
	tok := jwt.NewWithClaims(method, claims)
	tok.Header["kid"] = kid
	s, err := tok.SignedString(key)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return s
}

// generateClaims creates the JWT claims payload.
func generateClaims(t *testing.T) jwt.MapClaims {
	t.Helper()
	return jwt.MapClaims{
		"sub": uuid.NewV7().String(),
		"iss": issuer,
		"iat": time.Now().Add(-time.Minute).Unix(),
		"exp": time.Now().Add(time.Hour).Unix(),
		"aud": audience,
		"jti": uuid.NewV4().String(),
	}
}

func TestVerify(t *testing.T) {
	// Generate Keys & Local JWK
	goodKey := newRSAKey(t)
	otherKey := newRSAKey(t)
	jwks := newJwksJSON(t, &goodKey.PublicKey, kid)

	// Generate different sets of claims
	validClaims := generateClaims(t)

	expiredClaims := generateClaims(t)
	expiredClaims["exp"] = time.Now().Add(-time.Minute).Unix()

	wrongIssuerClaims := generateClaims(t)
	wrongIssuerClaims["iss"] = "https://wrong.example.com"

	wrongAudienceClaims := generateClaims(t)
	wrongAudienceClaims["aud"] = "https://wrong.example.com"

	missingSubClaims := generateClaims(t)
	delete(missingSubClaims, "sub")

	missingExpClaims := generateClaims(t)
	delete(missingExpClaims, "exp")

	missingIatClaims := generateClaims(t)
	delete(missingIatClaims, "iat")

	futureIatClaims := generateClaims(t)
	futureIatClaims["iat"] = time.Now().Add(time.Hour).Unix()

	malformedExpClaims := generateClaims(t)
	malformedExpClaims["exp"] = "not-a-timestamp"

	// Define different tests
	tests := []struct {
		name    string
		token   string
		wantErr bool
	}{
		{"empty token", "", true},
		{"malformed token", "not.a.jwt", true},
		{"valid", signToken(t, goodKey, kid, validClaims), false},
		{"expired", signToken(t, goodKey, kid, expiredClaims), true},
		{"wrong issuer", signToken(t, goodKey, kid, wrongIssuerClaims), true},
		{"wrong audience", signToken(t, goodKey, kid, wrongAudienceClaims), true},
		{"missing subject", signToken(t, goodKey, kid, missingSubClaims), true},
		{"missing expiration", signToken(t, goodKey, kid, missingExpClaims), true},
		{"missing issued at", signToken(t, goodKey, kid, missingIatClaims), true},
		{"future issued at", signToken(t, goodKey, kid, futureIatClaims), true},
		{"malformed expiration", signToken(t, goodKey, kid, malformedExpClaims), true},
		{"signed by wrong key", signToken(t, otherKey, kid, generateClaims(t)), true},
		{"unknown kid", signToken(t, goodKey, "nope", generateClaims(t)), true},
		{"missing kid", signToken(t, goodKey, "", generateClaims(t)), true},
		{
			"unsupported signing method",
			signTokenWithMethod(t, goodKey, kid, jwt.SigningMethodRS512, generateClaims(t)),
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := auth.NewLocalResolver(auth.LocalConfig{
				IssuerURL:     issuer,
				RawJWK:        jwks,
				SigningMethod: jwt.SigningMethodRS256.Alg(),
				AudienceURL:   audience,
			})
			require.NoError(t, err)
			_, err = r.Verify(t.Context(), tt.token)
			if tt.wantErr {
				assert.ErrorIs(t, err, auth.ErrInvalidToken)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestVerifyReturnsClaims(t *testing.T) {
	key := newRSAKey(t)
	jwks := newJwksJSON(t, &key.PublicKey, kid)
	r, err := auth.NewLocalResolver(auth.LocalConfig{
		IssuerURL:     issuer,
		RawJWK:        jwks,
		SigningMethod: jwt.SigningMethodRS256.Alg(),
		AudienceURL:   audience,
	})
	require.NoError(t, err)

	expected := map[string]any{
		"sub": uuid.NewV7().String(),
		"iss": issuer,
		"iat": jwt.NewNumericDate(time.Now().Add(-time.Minute)),
		"exp": jwt.NewNumericDate(time.Now().Add(time.Hour)),
		"aud": jwt.ClaimStrings{audience},
		"jti": uuid.NewV4().String(),
	}
	token := signToken(t, key, kid, expected)
	claims, err := r.Verify(t.Context(), token)

	require.NoError(t, err)
	require.NotNil(t, claims)
	assert.Equal(t, expected["sub"], claims.Subject)
	assert.Equal(t, expected["iss"], claims.Issuer)
	assert.Equal(t, expected["iat"], claims.IssuedAt)
	assert.Equal(t, expected["exp"], claims.ExpiresAt)
	assert.Equal(t, expected["aud"], claims.Audience)
	assert.Equal(t, expected["jti"], claims.ID)
}

func TestNewLocalResolverRequiresHTTPSURLs(t *testing.T) {
	tests := []struct {
		name   string
		issuer string
		aud    string
	}{
		{name: "HTTP issuer", issuer: "http://auth.example.com", aud: audience},
		{name: "HTTP audience", issuer: issuer, aud: "http://api.example.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			verifier, err := auth.NewLocalResolver(auth.LocalConfig{
				IssuerURL:     tt.issuer,
				RawJWK:        json.RawMessage(`{"keys":[]}`),
				SigningMethod: jwt.SigningMethodRS256.Alg(),
				AudienceURL:   tt.aud,
			})

			require.Error(t, err)
			assert.Nil(t, verifier)
		})
	}
}

func TestNewRemoteVerifierRequiresHTTPSURLs(t *testing.T) {
	tests := []struct {
		name     string
		issuer   string
		jwksURL  string
		audience string
	}{
		{
			name:     "HTTP issuer",
			issuer:   "http://auth.example.com",
			jwksURL:  "https://auth.example.com/jwks",
			audience: audience,
		},
		{
			name:     "HTTP JWKS",
			issuer:   issuer,
			jwksURL:  "http://auth.example.com/jwks",
			audience: audience,
		},
		{
			name:     "HTTP audience",
			issuer:   issuer,
			jwksURL:  "https://auth.example.com/jwks",
			audience: "http://api.example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			verifier, err := auth.NewRemoteVerifier(t.Context(), auth.RemoteConfig{
				IssuerURL:     tt.issuer,
				JwksURL:       tt.jwksURL,
				SigningMethod: jwt.SigningMethodRS256.Alg(),
				AudienceURL:   tt.audience,
			})

			require.Error(t, err)
			assert.Nil(t, verifier)
		})
	}
}
