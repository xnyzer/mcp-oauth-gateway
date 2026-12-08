package keys

import (
	"context"
	"crypto"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"

	gojwt "github.com/golang-jwt/jwt/v5"
	"github.com/ory/fosite/token/jwt"
)

// FositeSigner implements fosite's jwt.Signer against the managed key set:
// it signs with the active key and verifies against active + retiring keys
// selected by kid (SPEC §2.3.3). This keeps fosite's own JWT validation
// (introspection) working across rotations, not just the proxy's.
type FositeSigner struct {
	Keys *Manager
}

var _ jwt.Signer = (*FositeSigner)(nil)

// Generate signs with the active key. The kid header is set here, at
// signing time — sessions are created at authorize time and cloned for
// refresh grants, so a session-borne kid could be stale after a rotation.
func (s *FositeSigner) Generate(ctx context.Context, claims jwt.MapClaims, header jwt.Mapper) (string, string, error) {
	active := s.Keys.Active()
	header.Add("kid", active.Kid)
	signer := &jwt.DefaultSigner{GetPrivateKey: func(context.Context) (any, error) {
		return active.Key, nil
	}}
	return signer.Generate(ctx, claims, header)
}

// Validate verifies the token against the key selected by its kid and
// returns its signature segment (mirrors jwt.DefaultSigner.Validate).
func (s *FositeSigner) Validate(ctx context.Context, token string) (string, error) {
	if _, err := s.Decode(ctx, token); err != nil {
		return "", err
	}
	return s.GetSignature(ctx, token)
}

// Decode parses and verifies a token, selecting the verification key by
// the kid header; unknown kids and algorithm mismatches fail closed.
//
// golang-jwt checks the signature before fosite parses anything, so fosite's
// go-jose v3 parser only ever sees a token this gateway signed: go-jose spends
// unbounded CPU on a crafted key in a JWS header and recurses without limit
// on nested JSON (F-037). The claims stay fosite's to check, so an expired
// token is still refused the way fosite refuses it.
func (s *FositeSigner) Decode(ctx context.Context, token string) (*jwt.Token, error) {
	if _, err := gojwt.Parse(token, NewKeyfunc(s.Keys.VerificationKey), gojwt.WithoutClaimsValidation()); err != nil {
		return nil, wrapSignatureCheckError(err)
	}
	return jwt.ParseWithClaims(token, jwt.MapClaims{}, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		return verificationKeyFor(s.Keys.VerificationKey, kid, string(t.Method))
	})
}

// wrapSignatureCheckError reports a token the signature check refused in
// fosite's own error classes, so fosite answers it as if its own parser had
// refused it.
func wrapSignatureCheckError(err error) *jwt.ValidationError {
	class := jwt.ValidationErrorUnverifiable
	switch {
	case errors.Is(err, gojwt.ErrTokenMalformed):
		class = jwt.ValidationErrorMalformed
	case errors.Is(err, gojwt.ErrTokenSignatureInvalid):
		class = jwt.ValidationErrorSignatureInvalid
	}
	return &jwt.ValidationError{Inner: err, Errors: class}
}

func (s *FositeSigner) GetSignature(ctx context.Context, token string) (string, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("header, body and signature must all be set")
	}
	return parts[2], nil
}

func (s *FositeSigner) Hash(ctx context.Context, in []byte) ([]byte, error) {
	sum := sha256.Sum256(in)
	return sum[:], nil
}

func (s *FositeSigner) GetSigningMethodLength(ctx context.Context) int {
	return crypto.SHA256.Size()
}
