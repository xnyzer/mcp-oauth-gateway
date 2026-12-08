package idp

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// forgedTokenPrimeBits sizes the key in a forged token's header so that
// go-jose v3 would need seconds to validate it (about 15 s per request,
// measured without the guard), while the signature check in front of it
// refuses the token in milliseconds.
const forgedTokenPrimeBits = 32768

// forgedTokenAnswerBound lies far below go-jose's parse time for that key and
// far above the guarded path, which includes a bcrypt check of the client
// secret: an answer within it proves go-jose never parsed the header.
const forgedTokenAnswerBound = 2 * time.Second

// issueAccessToken runs the authorization flow for reg and returns the access
// token the token endpoint issues.
func issueAccessToken(t *testing.T, serverURL string, reg registrationResponse) string {
	t.Helper()
	authURL := fmt.Sprintf("%s%s?response_type=code&client_id=%s&redirect_uri=%s&state=test-state",
		serverURL, AuthorizationEndpoint, reg.ClientID, url.QueryEscape(testRedirectURI))
	callback := testAuthFlowWithURL(t, serverURL, authURL)
	tokens := exchange(t, serverURL, reg, callback.Query().Get("code"))
	accessToken, ok := tokens["access_token"].(string)
	require.True(t, ok, "token response must carry an access token: %v", tokens)
	return accessToken
}

// postIntrospection posts form to the introspection endpoint with the given
// Authorization header and returns status, decoded body and duration.
func postIntrospection(t *testing.T, serverURL string, form url.Values, authorization string) (int, map[string]any, time.Duration) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, serverURL+IntrospectionEndpoint, strings.NewReader(form.Encode()))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", authorization)
	start := time.Now()
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	var body map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	return resp.StatusCode, body, time.Since(start)
}

// basicAuthorization is the client_secret_basic header value for reg.
func basicAuthorization(reg registrationResponse) string {
	req := &http.Request{Header: http.Header{}}
	req.SetBasicAuth(reg.ClientID, reg.ClientSecret)
	return req.Header.Get("Authorization")
}

// fosite finds a token by its signature segment before it decodes it, so a
// forged header and payload that borrow the segment of a live access token get
// as far as the gateway's signer — which must refuse them before go-jose
// parses anything (F-037, AC-3/AC-4).
func TestIntrospectionRefusesForgedTokensBeforeParsing(t *testing.T) {
	server, _, _ := setupTestServer(t)
	reg := registerTestClient(t, server.URL)
	accessToken := issueAccessToken(t, server.URL, reg)
	liveSignature := accessToken[strings.LastIndex(accessToken, ".")+1:]
	forged := craftedHeaderKeyParts(t, forgedTokenPrimeBits) + "." + liveSignature

	t.Run("the own token stays active", func(t *testing.T) {
		status, body, _ := postIntrospection(t, server.URL, url.Values{"token": {accessToken}}, basicAuthorization(reg))
		require.Equal(t, http.StatusOK, status)
		require.Equal(t, true, body["active"])
	})

	t.Run("forged token as bearer", func(t *testing.T) {
		status, body, took := postIntrospection(t, server.URL, url.Values{"token": {accessToken}}, "Bearer "+forged)
		require.Equal(t, http.StatusUnauthorized, status)
		require.Equal(t, "request_unauthorized", body["error"])
		require.Less(t, took, forgedTokenAnswerBound, "go-jose must not parse the forged header")
	})

	t.Run("forged token as token parameter", func(t *testing.T) {
		status, body, took := postIntrospection(t, server.URL, url.Values{"token": {forged}}, basicAuthorization(reg))
		require.Equal(t, http.StatusOK, status)
		require.Equal(t, false, body["active"])
		require.Less(t, took, forgedTokenAnswerBound, "go-jose must not parse the forged header")
	})
}

// An own token past its exp still introspects inactive: the signature check
// leaves the claims to fosite (AC-4, EC-3).
func TestIntrospectionReportsExpiredOwnTokenInactive(t *testing.T) {
	const accessTokenTTL = time.Second
	server, _, _ := setupTestServerWith(t, func(cfg *Config) { cfg.AccessTokenTTL = accessTokenTTL })
	reg := registerTestClient(t, server.URL)
	accessToken := issueAccessToken(t, server.URL, reg)

	// fosite rounds the expiry to the second and still accepts the second of
	// exp itself, so a token stays valid up to 1.5 s past its TTL; wait beyond.
	time.Sleep(accessTokenTTL + 2*time.Second)

	status, body, _ := postIntrospection(t, server.URL, url.Values{"token": {accessToken}}, basicAuthorization(reg))
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, false, body["active"])
}
