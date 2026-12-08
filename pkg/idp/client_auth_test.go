package idp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/ory/fosite"
	"github.com/stretchr/testify/require"
)

const jwtBearerAssertionType = "urn:ietf:params:oauth:client-assertion-type:jwt-bearer"

// craftedHeaderKeyJWS builds the JWS of GHSA-mgcc-cww5-fp2q with a prime small
// enough to keep a test fast even when the guard is missing; the shape is what
// matters.
func craftedHeaderKeyJWS(t *testing.T) string {
	t.Helper()
	return craftedHeaderKeyParts(t, 2048) + "." + base64.RawURLEncoding.EncodeToString([]byte("signature"))
}

// craftedHeaderKeyParts returns the header and payload segments of that JWS:
// the protected header embeds an RSA private key whose prime of primeBits bits
// go-jose v3 validates in cubic time. The caller adds a signature segment.
func craftedHeaderKeyParts(t *testing.T, primeBits uint) string {
	t.Helper()
	b64 := func(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }
	prime := new(big.Int).Lsh(big.NewInt(1), primeBits-1)
	prime.SetBit(prime, 0, 1)
	modulus := new(big.Int).Lsh(big.NewInt(1), 2048)
	header, err := json.Marshal(map[string]any{
		"alg": "RS256",
		"jwk": map[string]string{
			"kty": "RSA",
			"n":   b64(modulus.Bytes()),
			"e":   b64(big.NewInt(65537).Bytes()),
			"d":   b64(big.NewInt(3).Bytes()),
			"p":   b64(prime.Bytes()),
			"q":   b64(big.NewInt(3).Bytes()),
		},
	})
	require.NoError(t, err)
	return b64(header) + "." + b64([]byte(`{"sub":"any"}`))
}

// -- The hook itself --------------------------------------------------

func TestRefuseClientAssertion(t *testing.T) {
	crafted := craftedHeaderKeyJWS(t)
	refused := []struct {
		name string
		form url.Values
	}{
		{"assertion with jwt-bearer type", url.Values{clientAssertionParam: {crafted}, clientAssertionTypeParam: {jwtBearerAssertionType}}},
		{"assertion alone", url.Values{clientAssertionParam: {crafted}}},
		{"type alone", url.Values{clientAssertionTypeParam: {jwtBearerAssertionType}}},
		{"empty assertion", url.Values{clientAssertionParam: {""}}},
		{"foreign assertion type", url.Values{clientAssertionTypeParam: {"urn:example:other"}}},
	}
	for _, tc := range refused {
		t.Run(tc.name, func(t *testing.T) {
			nextCalled := false
			strategy := refuseClientAssertion(func(context.Context, *http.Request, url.Values) (fosite.Client, error) {
				nextCalled = true
				return nil, nil
			})
			client, err := strategy(t.Context(), &http.Request{}, tc.form)
			require.Nil(t, client)
			require.ErrorIs(t, err, fosite.ErrInvalidClient)
			require.Contains(t, fosite.ErrorToRFC6749Error(err).HintField, "not offered")
			require.False(t, nextCalled, "fosite's default strategy, which parses the assertion, must never run")
		})
	}

	t.Run("any other request reaches fosite's default strategy", func(t *testing.T) {
		want := &fosite.DefaultClient{ID: "client"}
		form := url.Values{"client_id": {"client"}, "client_secret": {"secret"}}
		var seen url.Values
		strategy := refuseClientAssertion(func(_ context.Context, _ *http.Request, got url.Values) (fosite.Client, error) {
			seen = got
			return want, nil
		})
		client, err := strategy(t.Context(), &http.Request{}, form)
		require.NoError(t, err)
		require.Same(t, want, client)
		require.Equal(t, form, seen)
	})
}

// -- The endpoints that authenticate clients --------------------------

// postFormWithBasic posts form to endpoint — with reg's Basic credentials
// when reg is not nil, without any otherwise — and decodes the JSON error body.
func postFormWithBasic(t *testing.T, serverURL, endpoint string, form url.Values, reg *registrationResponse) (int, map[string]any) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, serverURL+endpoint, strings.NewReader(form.Encode()))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if reg != nil {
		req.SetBasicAuth(reg.ClientID, reg.ClientSecret)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	var body map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	return resp.StatusCode, body
}

func TestTokenEndpointRefusesClientAssertion(t *testing.T) {
	server, _, _ := setupTestServer(t)
	reg := registerTestClient(t, server.URL)
	crafted := craftedHeaderKeyJWS(t)

	cases := []struct {
		name  string
		form  url.Values
		basic *registrationResponse
	}{
		{"crafted jwt-bearer assertion", url.Values{clientAssertionParam: {crafted}, clientAssertionTypeParam: {jwtBearerAssertionType}}, nil},
		{"assertion next to valid Basic credentials", url.Values{clientAssertionParam: {crafted}, clientAssertionTypeParam: {jwtBearerAssertionType}}, &reg},
		{"foreign assertion type alone", url.Values{clientAssertionTypeParam: {"urn:example:other"}}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// fosite authenticates the client before any grant handler runs,
			// so the grant needs nothing but its type — the same request as the
			// live probe in docs/VERIFICATION.md §4.
			form := url.Values{"grant_type": {"authorization_code"}}
			for key, values := range tc.form {
				form[key] = values
			}
			status, body := postFormWithBasic(t, server.URL, TokenEndpoint, form, tc.basic)
			require.Equal(t, http.StatusUnauthorized, status)
			require.Equal(t, "invalid_client", body["error"])
			// The gateway's hint, not fosite's: proof that the hook refused
			// the request before fosite's assertion parser ran.
			require.Contains(t, body["error_description"], "not offered")
		})
	}
}

// fosite renders every client-authentication failure at /revoke as the same
// generic invalid_client, so a crafted assertion cannot tell the hook from
// fosite's own refusal there — TestRefuseClientAssertion proves the hook keeps
// the parser out. A foreign assertion type can tell them apart: fosite's
// default answers it with 400 invalid_request, the hook with 401
// invalid_client, which proves the hook is wired into revocation too.
func TestRevocationEndpointRefusesClientAssertion(t *testing.T) {
	server, _, _ := setupTestServer(t)

	form := url.Values{"token": {"any"}, clientAssertionTypeParam: {"urn:example:other"}}
	status, body := postFormWithBasic(t, server.URL, RevocationEndpoint, form, nil)
	require.Equal(t, http.StatusUnauthorized, status)
	require.Equal(t, "invalid_client", body["error"])
}

// -- The authorize endpoint's request objects -------------------------

// fosite parses OpenID Connect request objects with go-jose too, but refuses
// them before parsing for a client that is no OpenIDConnectClient — and the
// gateway's clients never are. This pins that: should the client type ever
// change, the test fails instead of the parser silently opening up.
func TestAuthorizeRefusesRequestObjectBeforeParsing(t *testing.T) {
	server, _, _ := setupTestServer(t)
	reg := registerTestClient(t, server.URL)

	authURL := fmt.Sprintf("%s%s?response_type=code&client_id=%s&redirect_uri=%s&state=test-state&scope=openid&request=%s",
		server.URL, AuthorizationEndpoint, reg.ClientID,
		url.QueryEscape("http://localhost:8080/callback"), craftedHeaderKeyJWS(t))
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Get(authURL)
	require.NoError(t, err)
	defer resp.Body.Close()

	var body map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Equal(t, "request_not_supported", body["error"])
}
