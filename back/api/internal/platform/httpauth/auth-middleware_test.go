package httpauth_test

import (
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/cloudflare/circl/sign/mldsa/mldsa65"
	"github.com/golang-jwt/jwt/v5"
	"github.com/ismelen/inkomi/back/api/internal/platform/httpauth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newKeyPair(t *testing.T) (*mldsa65.PrivateKey, string) {
	t.Helper()

	var seed [mldsa65.SeedSize]byte
	_, err := rand.Read(seed[:])
	require.NoError(t, err)
	privateSeed, publicKey := httpauth.EncodeMLDSAKeys(seed)
	key, err := httpauth.ParseMLDSAPrivateKey(privateSeed)
	require.NoError(t, err)
	return key, publicKey
}

func claims(expiresAt time.Time) httpauth.UserClaims {
	return httpauth.UserClaims{
		Id:               7,
		Role:             "user",
		RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(expiresAt)},
	}
}

func signToken(t *testing.T, key *mldsa65.PrivateKey, expiresAt time.Time) string {
	t.Helper()

	signed, err := jwt.NewWithClaims(httpauth.SigningMethodMLDSA65, claims(expiresAt)).SignedString(key)
	require.NoError(t, err)
	return signed
}

// rsaToken is a token any holder of an RSA key could make: the middleware must not accept it.
func rsaToken(t *testing.T) string {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	signed, err := jwt.NewWithClaims(jwt.SigningMethodRS256, claims(time.Now().Add(time.Hour))).SignedString(key)
	require.NoError(t, err)
	return signed
}

func noneToken(t *testing.T) string {
	t.Helper()

	signed, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims(time.Now().Add(time.Hour))).SignedString(jwt.UnsafeAllowNoneSignatureType)
	require.NoError(t, err)
	return signed
}

func hmacToken(t *testing.T, secret string) string {
	t.Helper()

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims(time.Now().Add(time.Hour))).SignedString([]byte(secret))
	require.NoError(t, err)
	return signed
}

// tampered flips one character of the signature.
func tampered(token string) string {
	last := token[len(token)-2]
	replacement := byte('A')
	if last == 'A' {
		replacement = 'B'
	}
	return token[:len(token)-2] + string(replacement) + token[len(token)-1:]
}

func TestNewAuthMiddleware_InvalidKey_ReturnsError(t *testing.T) {
	t.Parallel()

	// Act
	middleware, err := httpauth.NewAuthMiddleware("not a key")

	// Assert
	assert.Error(t, err)
	assert.Nil(t, middleware)
}

func TestAuthMiddleware_Request_Authorization_Status(t *testing.T) {
	t.Parallel()

	key, publicKey := newKeyPair(t)
	otherKey, _ := newKeyPair(t)

	cases := []struct {
		name     string
		header   string
		protocol string
		status   int
	}{
		{"No header", "", "", http.StatusUnauthorized},
		{"Not bearer", "Basic abc", "", http.StatusUnauthorized},
		{"Wrong signature", "Bearer " + signToken(t, otherKey, time.Now().Add(time.Hour)), "", http.StatusUnauthorized},
		{"Expired", "Bearer " + signToken(t, key, time.Now().Add(-time.Hour)), "", http.StatusUnauthorized},
		{"Valid", "Bearer " + signToken(t, key, time.Now().Add(time.Hour)), "", http.StatusOK},
		{"Tampered signature", "Bearer " + tampered(signToken(t, key, time.Now().Add(time.Hour))), "", http.StatusUnauthorized},
		{"RS256", "Bearer " + rsaToken(t), "", http.StatusUnauthorized},
		{"HS256 with the public key", "Bearer " + hmacToken(t, publicKey), "", http.StatusUnauthorized},
		{"Alg none", "Bearer " + noneToken(t), "", http.StatusUnauthorized},
		{"Protocol without token", "", "bearer", http.StatusUnauthorized},
		{"Protocol not bearer", "", "chat, " + signToken(t, key, time.Now().Add(time.Hour)), http.StatusUnauthorized},
		{"Protocol expired", "", "bearer, " + signToken(t, key, time.Now().Add(-time.Hour)), http.StatusUnauthorized},
		{"Protocol valid", "", "bearer, " + signToken(t, key, time.Now().Add(time.Hour)), http.StatusOK},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			middleware, err := httpauth.NewAuthMiddleware(publicKey)
			require.NoError(t, err)

			var userId int
			handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				claims, ok := httpauth.GetUserClaims(r.Context())
				require.True(t, ok)
				userId = claims.Id
			}))

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			if tc.protocol != "" {
				req.Header.Set("Sec-WebSocket-Protocol", tc.protocol)
			}
			rec := httptest.NewRecorder()

			// Act
			handler.ServeHTTP(rec, req)

			// Assert
			assert.Equal(t, tc.status, rec.Code)
			if tc.status == http.StatusOK {
				assert.Equal(t, 7, userId)
			}
		})
	}
}
