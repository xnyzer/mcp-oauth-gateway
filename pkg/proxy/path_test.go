package proxy

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// forwardRecorder is the upstream of the path tests: it records each path as
// the reverse proxy would forward it — escaped, with its query.
type forwardRecorder struct {
	forwarded []string
}

func (r *forwardRecorder) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	target := req.URL.EscapedPath()
	if req.URL.RawQuery != "" {
		target += "?" + req.URL.RawQuery
	}
	r.forwarded = append(r.forwarded, target)
	w.WriteHeader(http.StatusOK)
}

// newPathTestSurface builds a proxy surface in front of a forwardRecorder and
// returns it with a valid token.
func newPathTestSurface(t *testing.T) (*gin.Engine, *forwardRecorder, string) {
	t.Helper()
	privateKey, publicKey, err := generateRSAKeyPair()
	require.NoError(t, err)
	recorder := &forwardRecorder{}
	proxyRouter, err := NewProxyRouter(Config{
		ExternalURL:       "https://example.com",
		Proxy:             recorder,
		VerificationKey:   testKeyLookup(publicKey),
		ProxyHeaders:      http.Header{},
		HeaderMappingBase: "/userinfo",
	})
	require.NoError(t, err)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	proxyRouter.SetupRoutes(router)

	token, err := createJWT(privateKey, jwt.MapClaims{
		"sub": "test-user",
		"exp": time.Now().Add(time.Hour).Unix(),
	})
	require.NoError(t, err)
	return router, recorder, token
}

// serveTarget sends a POST with the request target exactly as written, the
// way the server parses it off the wire.
func serveTarget(router http.Handler, target, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, target, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

// TestProxyRouter_RefusesAmbiguousPaths covers the path rule of SPEC §0: a dot
// segment in the decoded path, or an encoded separator in the path as
// forwarded, is a 400 invalid_request before the token is looked at, and
// nothing reaches the upstream.
func TestProxyRouter_RefusesAmbiguousPaths(t *testing.T) {
	router, recorder, token := newPathTestSurface(t)

	refused := []string{
		// Dot segments, raw and percent-encoded.
		"/mcp/../admin",
		"/mcp/%2e%2e/admin",
		"/mcp/%2E%2E/admin",
		"/mcp/.%2e/admin",
		"/mcp/./x",
		"/mcp/..",
		"/..",
		"/x/../.idp/register",
		// A reserved path with a dot segment is refused by the dot rule first.
		"/.idp/../mcp",
		// A segment read up to its first ";" (Java servlet containers).
		"/mcp/..;/admin",
		"/mcp/..;jsessionid=1/admin",
		// A backslash as separator (Windows servers), raw and encoded.
		`/mcp\..\admin`,
		"/mcp%5C..%5Cadmin",
		// Encoded separators, also without dots: the upstream may not decode them.
		"/mcp%2F..%2Fadmin",
		"/mcp%2Fmessages",
		"/mcp%2fmessages",
		"/mcp%5cx",
		// Go forwards this one as "/mcp/%7Cx": the client's own form decides.
		"/mcp%2F|x",
		// A raw backslash is forwarded as %5C.
		`/mcp\x`,
	}
	for _, target := range refused {
		for _, bearer := range []string{token, ""} {
			w := serveTarget(router, target, bearer)
			require.Equal(t, http.StatusBadRequest, w.Code, "%s (token: %t)", target, bearer != "")
			var body map[string]string
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
			assert.Equal(t, "invalid_request", body["error"], target)
		}
	}
	assert.Empty(t, recorder.forwarded, "a refused path must never reach the upstream")
}

// TestProxyRouter_ForwardsOrdinaryPathsUnchanged pins what stays as it was
// (SPEC §1.11.3): without an allowlist every other non-reserved path is
// forwarded exactly as received — names that merely contain dots, empty
// segments, other escapes and dots in the query included.
func TestProxyRouter_ForwardsOrdinaryPathsUnchanged(t *testing.T) {
	router, recorder, token := newPathTestSurface(t)

	forwarded := []string{
		"/",
		"/mcp",
		"/mcp/",
		"/mcp/messages",
		"/mcp//x",
		"/mcp/..hidden",
		"/mcp/file.json",
		"/mcp/.config",
		"/mcp/...",
		"/mcp/a%20b",
		"/v1/admin/delete",
		"/mcp?next=/../admin",
		"/mcp?path=%2F..%2F",
	}
	for _, target := range forwarded {
		w := serveTarget(router, target, token)
		assert.Equal(t, http.StatusOK, w.Code, target)
	}
	assert.Equal(t, forwarded, recorder.forwarded, "each path must reach the upstream as it was sent")
}
