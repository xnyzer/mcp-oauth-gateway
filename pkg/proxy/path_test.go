package proxy

import (
	"encoding/json"
	"fmt"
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
// returns it with a valid token; configure, when set, adjusts the config.
func newPathTestSurface(t *testing.T, configure func(*Config)) (*gin.Engine, *forwardRecorder, string) {
	t.Helper()
	privateKey, publicKey, err := generateRSAKeyPair()
	require.NoError(t, err)
	recorder := &forwardRecorder{}
	cfg := Config{
		ExternalURL:       "https://example.com",
		Proxy:             recorder,
		VerificationKey:   testKeyLookup(publicKey),
		ProxyHeaders:      http.Header{},
		HeaderMappingBase: "/userinfo",
	}
	if configure != nil {
		configure(&cfg)
	}
	proxyRouter, err := NewProxyRouter(cfg)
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

// withAllowedPaths sets PROXY_ALLOWED_PATHS on a test surface.
func withAllowedPaths(entries ...string) func(*Config) {
	return func(cfg *Config) { cfg.AllowedPathPrefixes = entries }
}

// TestProxyRouter_RefusesAmbiguousPaths covers the path rule of SPEC §0: a dot
// segment in the decoded path, or an encoded separator in the path as sent or
// forwarded, is a 400 invalid_request before the token is looked at — with or
// without an allowlist — and nothing reaches the upstream.
func TestProxyRouter_RefusesAmbiguousPaths(t *testing.T) {
	t.Run("without allowlist", func(t *testing.T) {
		assertAmbiguousPathsRefused(t, nil)
	})
	t.Run("with allowlist", func(t *testing.T) {
		assertAmbiguousPathsRefused(t, withAllowedPaths("/mcp"))
	})
}

// assertAmbiguousPathsRefused sends every ambiguous path, with and without a
// token, to a surface built with configure and expects 400 invalid_request
// and an upstream that saw nothing.
func assertAmbiguousPathsRefused(t *testing.T, configure func(*Config)) {
	router, recorder, token := newPathTestSurface(t, configure)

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
	router, recorder, token := newPathTestSurface(t, nil)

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

// TestProxyRouter_AllowlistLimitsForwardedPaths covers PROXY_ALLOWED_PATHS
// (SPEC §1.11): only an entry and the paths below it, on a segment boundary,
// reach the upstream, unchanged. Anything else is a 404 whatever the token —
// valid, invalid or none — while an allowed path without a token gets the 401
// challenge.
func TestProxyRouter_AllowlistLimitsForwardedPaths(t *testing.T) {
	router, recorder, token := newPathTestSurface(t, withAllowedPaths("/mcp", "/tenants/tenant-a/", " /sse"))

	allowed := []string{
		"/mcp",
		"/mcp/",
		"/mcp/messages",
		"/mcp//x",
		// Names that only contain dots, and other escapes, pass the
		// ambiguous-path rule with an allowlist too.
		"/mcp/..hidden",
		"/mcp/file.json",
		"/mcp/.config",
		"/mcp/...",
		"/mcp/a%20b",
		"/tenants/tenant-a",
		"/tenants/tenant-a/mcp",
		"/sse",
	}
	for _, target := range allowed {
		assert.Equal(t, http.StatusOK, serveTarget(router, target, token).Code, target)
	}
	assert.Equal(t, allowed, recorder.forwarded, "allowed paths must reach the upstream as they were sent")

	recorder.forwarded = nil
	outside := []string{
		"/",
		"/mcpx",
		"/MCP",
		"//mcp",
		"/v1/admin/delete",
		"/tenants",
		"/tenants/tenant-b/mcp",
		"/tenants/tenant-ab",
		"/ssex",
	}
	for _, target := range outside {
		for _, bearer := range []string{token, "not-a-jwt", ""} {
			w := serveTarget(router, target, bearer)
			require.Equal(t, http.StatusNotFound, w.Code, "%s (bearer %q)", target, bearer)
			assert.JSONEq(t, `{"error":"not_found"}`, w.Body.String(), target)
		}
	}
	assert.Empty(t, recorder.forwarded, "a path outside the allowlist must never reach the upstream")

	w := serveTarget(router, "/mcp", "")
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Header().Get("WWW-Authenticate"), "resource_metadata=")
}

// TestProxyRouter_AllowlistComesBeforeStreamingCheck pins the order of SPEC
// §1.11 for HTTP_STREAMING_ONLY: a GET-SSE request outside the allowlist is a
// 404 first; inside it the 405 still follows the token check.
func TestProxyRouter_AllowlistComesBeforeStreamingCheck(t *testing.T) {
	router, recorder, token := newPathTestSurface(t, func(cfg *Config) {
		cfg.AllowedPathPrefixes = []string{"/mcp"}
		cfg.HTTPStreamingOnly = true
	})
	serveSSE := func(target, bearer string) int {
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.Header.Set("Accept", "text/event-stream")
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w.Code
	}

	assert.Equal(t, http.StatusNotFound, serveSSE("/events", token))
	assert.Equal(t, http.StatusNotFound, serveSSE("/events", ""))
	assert.Equal(t, http.StatusUnauthorized, serveSSE("/mcp", ""))
	assert.Equal(t, http.StatusMethodNotAllowed, serveSSE("/mcp", token))
	assert.Empty(t, recorder.forwarded)
}

// TestNewProxyRouter_ValidatesAllowedPaths covers the start-up rules of SPEC
// §3.1 for PROXY_ALLOWED_PATHS: an entry that is not a plain absolute path, "/"
// alone, or an entry inside a reserved namespace stops the start with an error
// naming the setting and the entry; valid entries lose surrounding spaces and
// trailing slashes, duplicates included.
func TestNewProxyRouter_ValidatesAllowedPaths(t *testing.T) {
	_, publicKey, err := generateRSAKeyPair()
	require.NoError(t, err)
	newRouter := func(entries ...string) (*ProxyRouter, error) {
		return NewProxyRouter(Config{
			ExternalURL:         "https://example.com",
			VerificationKey:     testKeyLookup(publicKey),
			AllowedPathPrefixes: entries,
		})
	}

	invalid := []string{
		"mcp", "", " ", "/", "//",
		"/mcp/../x", "/mcp/./x", "/mcp/..",
		"/mcp%2F", "/mcp?x", "/mcp#x", `/mcp\x`,
		"/.idp", "/.idp/", "/.idp/x", "/.auth", "/.well-known/x",
	}
	for _, entry := range invalid {
		_, err := newRouter("/sse", entry)
		require.Error(t, err, "%q must be refused", entry)
		assert.Contains(t, err.Error(), "PROXY_ALLOWED_PATHS", entry)
		assert.Contains(t, err.Error(), fmt.Sprintf("%q", entry), entry)
	}

	proxyRouter, err := newRouter("/mcp/", " /sse ", "/mcp", "/.auth-x", "/mcp/..hidden")
	require.NoError(t, err)
	assert.Equal(t, []string{"/mcp", "/sse", "/mcp", "/.auth-x", "/mcp/..hidden"}, proxyRouter.cfg.AllowedPathPrefixes)
}
