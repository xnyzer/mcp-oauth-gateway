package keys

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"path/filepath"
	"strings"
	"testing"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
	"github.com/ory/fosite/token/jwt"
	"github.com/stretchr/testify/require"
)

func testClaims() jwt.MapClaims {
	return jwt.MapClaims{
		"iss": "https://example.com",
		"sub": "user",
		"exp": time.Now().Add(time.Hour).Unix(),
	}
}

func TestFositeSigner_GenerateSetsActiveKid(t *testing.T) {
	m := newTestManager(t, Config{})
	signer := &FositeSigner{Keys: m}

	token, sig, err := signer.Generate(context.Background(), testClaims(), &jwt.Headers{Extra: map[string]any{}})
	require.NoError(t, err)
	require.NotEmpty(t, sig)

	decoded, err := signer.Decode(context.Background(), token)
	require.NoError(t, err)
	require.Equal(t, m.Active().Kid, decoded.Header["kid"])
	require.Equal(t, "RS256", string(decoded.Method))
}

func TestFositeSigner_ValidatesAcrossRotation(t *testing.T) {
	m := newTestManager(t, Config{RetireWindow: time.Hour})
	signer := &FositeSigner{Keys: m}
	ctx := context.Background()

	oldToken, _, err := signer.Generate(ctx, testClaims(), &jwt.Headers{Extra: map[string]any{}})
	require.NoError(t, err)
	oldKid := m.Active().Kid

	require.NoError(t, m.Rotate(time.Now().UTC()))

	// The pre-rotation token still validates (retiring key, SPEC §2.3.3)...
	_, err = signer.Validate(ctx, oldToken)
	require.NoError(t, err)

	// ...and new tokens are signed with the new active key.
	newToken, _, err := signer.Generate(ctx, testClaims(), &jwt.Headers{Extra: map[string]any{}})
	require.NoError(t, err)
	decoded, err := signer.Decode(ctx, newToken)
	require.NoError(t, err)
	require.Equal(t, m.Active().Kid, decoded.Header["kid"])
	require.NotEqual(t, oldKid, decoded.Header["kid"])
}

func TestFositeSigner_RejectsUnknownKidAfterSweep(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "keys")
	m := newTestManager(t, Config{Dir: dir, RetireWindow: time.Minute})
	signer := &FositeSigner{Keys: m}
	ctx := context.Background()

	token, _, err := signer.Generate(ctx, testClaims(), &jwt.Headers{Extra: map[string]any{}})
	require.NoError(t, err)

	now := time.Now().UTC()
	require.NoError(t, m.Rotate(now))
	require.NoError(t, m.Maintain(now.Add(2*time.Minute)))

	// The signing key is gone from the set: fail closed.
	_, err = signer.Validate(ctx, token)
	require.Error(t, err)
}

func TestFositeSigner_ES256RoundTrip(t *testing.T) {
	m := newTestManager(t, Config{Alg: AlgES256})
	signer := &FositeSigner{Keys: m}
	ctx := context.Background()

	token, _, err := signer.Generate(ctx, testClaims(), &jwt.Headers{Extra: map[string]any{}})
	require.NoError(t, err)

	decoded, err := signer.Decode(ctx, token)
	require.NoError(t, err)
	require.Equal(t, "ES256", string(decoded.Method))
	require.Equal(t, m.Active().Kid, decoded.Header["kid"])
}

func TestFositeSigner_RejectsAlgMismatchForKid(t *testing.T) {
	m := newTestManager(t, Config{Alg: AlgRS256})
	signer := &FositeSigner{Keys: m}
	ctx := context.Background()

	// Forge an ES256 token claiming the RSA active key's kid.
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	forgedSigner := &jwt.DefaultSigner{GetPrivateKey: func(context.Context) (any, error) {
		return ecKey, nil
	}}
	header := &jwt.Headers{Extra: map[string]any{"kid": m.Active().Kid}}
	forged, _, err := forgedSigner.Generate(ctx, testClaims(), header)
	require.NoError(t, err)

	_, err = signer.Validate(ctx, forged)
	require.Error(t, err)
	require.Contains(t, err.Error(), "does not match")
}

// -- The signature check before fosite parses (F-037) -----------------

// requireRefusedBySignatureCheck asserts that golang-jwt refused the token, so
// Decode stopped before fosite could hand it to go-jose.
func requireRefusedBySignatureCheck(t *testing.T, err error) {
	t.Helper()
	var validationErr *jwt.ValidationError
	require.ErrorAs(t, err, &validationErr)
	inner := validationErr.Inner
	require.True(t,
		errors.Is(inner, gojwt.ErrTokenMalformed) ||
			errors.Is(inner, gojwt.ErrTokenUnverifiable) ||
			errors.Is(inner, gojwt.ErrTokenSignatureInvalid),
		"golang-jwt's signature check must refuse the token, got: %v", err)
	require.NotContains(t, err.Error(), "failed to unmarshal JWK", "go-jose must never parse the header")
}

// headerKeyJSON is a JWS header that embeds an RSA private key (GHSA-mgcc-
// cww5-fp2q): go-jose v3 validates its prime as soon as it parses the header.
func headerKeyJSON(t *testing.T, kid string) []byte {
	t.Helper()
	b64 := func(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }
	prime := new(big.Int).Lsh(big.NewInt(1), 2047)
	prime.SetBit(prime, 0, 1)
	header, err := json.Marshal(map[string]any{
		"alg": "RS256",
		"kid": kid,
		"jwk": map[string]string{
			"kty": "RSA",
			"n":   b64(new(big.Int).Lsh(big.NewInt(1), 2048).Bytes()),
			"e":   b64(big.NewInt(65537).Bytes()),
			"d":   b64(big.NewInt(3).Bytes()),
			"p":   b64(prime.Bytes()),
			"q":   b64(big.NewInt(3).Bytes()),
		},
	})
	require.NoError(t, err)
	return header
}

func TestFositeSigner_RefusesForeignTokensBeforeFositeParses(t *testing.T) {
	m := newTestManager(t, Config{})
	signer := &FositeSigner{Keys: m}
	ctx := context.Background()
	kid := m.Active().Kid
	b64 := func(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

	// A forged token may borrow the signature segment of a real one: that is
	// what lets it past fosite's storage lookup at introspection.
	own, _, err := signer.Generate(ctx, testClaims(), &jwt.Headers{Extra: map[string]any{}})
	require.NoError(t, err)
	ownSignature := own[strings.LastIndex(own, ".")+1:]

	foreignKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	signWith := func(method gojwt.SigningMethod, key any, kid string) string {
		token := gojwt.NewWithClaims(method, gojwt.MapClaims(testClaims()))
		token.Header["kid"] = kid
		signed, err := token.SignedString(key)
		require.NoError(t, err)
		return signed
	}
	nestedPayload := `{"sub":` + strings.Repeat("[", 20000) + strings.Repeat("]", 20000) + `}`
	plainHeader := `{"alg":"RS256","kid":"` + kid + `"}`

	cases := map[string]string{
		"key in the header, with an own signature segment":     b64(headerKeyJSON(t, kid)) + "." + b64([]byte(`{"sub":"any"}`)) + "." + ownSignature,
		"deeply nested payload, with an own signature segment": b64([]byte(plainHeader)) + "." + b64([]byte(nestedPayload)) + "." + ownSignature,
		"foreign key under the active kid":                     signWith(gojwt.SigningMethodRS256, foreignKey, kid),
		"unknown kid":                                          signWith(gojwt.SigningMethodRS256, foreignKey, "unknown"),
		"HMAC under the active kid":                            signWith(gojwt.SigningMethodHS256, []byte("shared-secret"), kid),
		"alg none":                                             signWith(gojwt.SigningMethodNone, gojwt.UnsafeAllowNoneSignatureType, kid),
		"no JWS at all":                                        "not-a-jwt",
	}
	for name, token := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := signer.Decode(ctx, token)
			requireRefusedBySignatureCheck(t, err)
		})
	}
}

// The signature check skips the claims: an own token past its exp must still
// be refused by fosite's claims check, as before (EC-3).
func TestFositeSigner_LeavesExpiredOwnTokensToFosite(t *testing.T) {
	m := newTestManager(t, Config{})
	signer := &FositeSigner{Keys: m}
	ctx := context.Background()
	claims := testClaims()
	claims["exp"] = time.Now().Add(-time.Hour).Unix()
	token, _, err := signer.Generate(ctx, claims, &jwt.Headers{Extra: map[string]any{}})
	require.NoError(t, err)

	_, err = signer.Decode(ctx, token)
	var validationErr *jwt.ValidationError
	require.ErrorAs(t, err, &validationErr)
	require.True(t, validationErr.Has(jwt.ValidationErrorExpired), "fosite's claims check must refuse it, got: %v", err)
}
