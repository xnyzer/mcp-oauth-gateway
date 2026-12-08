package keys

import (
	"crypto"
	"errors"
	"fmt"

	gojwt "github.com/golang-jwt/jwt/v5"
)

// -- Verification key selection ---------------------------------------

var (
	// errUnknownSigningKey refuses a token whose kid names neither the active
	// nor a retiring key (SPEC §2.3.3).
	errUnknownSigningKey = errors.New("token references an unknown signing key")
	// errAlgorithmMismatch refuses a token whose alg is not the one of the key
	// its kid selects (no algorithm confusion).
	errAlgorithmMismatch = errors.New("token algorithm does not match the signing key")
)

// verificationKeyFor is the gateway's key rule for the tokens it signs: the
// kid selects an active or retiring key through lookup
// (Manager.VerificationKey), and alg must be that key's. Every check of such
// a token applies it — golang-jwt's through NewKeyfunc, fosite's in
// FositeSigner.Decode.
func verificationKeyFor(lookup func(kid string) (pub crypto.PublicKey, alg string, ok bool), kid, alg string) (crypto.PublicKey, error) {
	pub, keyAlg, ok := lookup(kid)
	if !ok {
		return nil, errUnknownSigningKey
	}
	if alg != keyAlg {
		return nil, fmt.Errorf("%w: %q", errAlgorithmMismatch, alg)
	}
	return pub, nil
}

// NewKeyfunc returns the golang-jwt key function that applies the key rule
// (verificationKeyFor) to a token's kid and alg headers. The proxy verifies
// bearer tokens with it, and FositeSigner every token before fosite parses it.
func NewKeyfunc(lookup func(kid string) (pub crypto.PublicKey, alg string, ok bool)) gojwt.Keyfunc {
	return func(token *gojwt.Token) (any, error) {
		kid, _ := token.Header["kid"].(string)
		return verificationKeyFor(lookup, kid, token.Method.Alg())
	}
}
