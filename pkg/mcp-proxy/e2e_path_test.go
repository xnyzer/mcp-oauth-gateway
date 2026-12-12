package mcpproxy

import (
	"bufio"
	"io"
	"net"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/xnyzer/mcp-oauth-gateway/pkg/proxy"
)

// rawGet sends a GET whose request target goes over the wire byte for byte —
// http.Client would encode a backslash before sending — and returns the
// response.
func (g *e2eGateway) rawGet(t *testing.T, target, bearer string) *http.Response {
	t.Helper()
	conn, err := net.Dial("tcp", g.server.Listener.Addr().String())
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	request := "GET " + target + " HTTP/1.1\r\nHost: localhost\r\nConnection: close\r\n"
	if bearer != "" {
		request += "Authorization: Bearer " + bearer + "\r\n"
	}
	_, err = io.WriteString(conn, request+"\r\n")
	require.NoError(t, err)

	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	require.NoError(t, err)
	return resp
}

// TestE2EAmbiguousPathsNeverReachUpstream drives the path rule of SPEC §0
// through the whole gateway and the real transparent backend: a dot segment or
// an encoded separator is answered 400, with or without a token, and the
// upstream receives none of them — while a name that only contains dots still
// gets through.
func TestE2EAmbiguousPathsNeverReachUpstream(t *testing.T) {
	gw := newE2EGateway(t, e2eOpts{})
	token := gw.issueAccessToken(t, "ambiguous")

	refused := []string{
		"/mcp/../admin",
		"/mcp/%2e%2e/admin",
		"/mcp%2F..%2Fadmin",
		"/mcp/..;/admin",
		`/mcp\..\admin`,
		"/mcp%5C..%5Cadmin",
		"/x/../.idp/register",
	}
	for _, target := range refused {
		for _, bearer := range []string{token, ""} {
			resp := gw.rawGet(t, target, bearer)
			require.NoError(t, resp.Body.Close())
			require.Equal(t, http.StatusBadRequest, resp.StatusCode, "%s (token: %t)", target, bearer != "")
		}
	}
	hits, _, _ := gw.upstream.snapshot()
	require.Zero(t, hits, "a refused path must never reach the upstream")

	// The counter-example proves the pipe to the upstream is open, so the zero
	// above is the guard's doing.
	resp := gw.rawGet(t, "/mcp/..hidden", token)
	require.NoError(t, resp.Body.Close())
	require.Equal(t, http.StatusOK, resp.StatusCode)
	hits, _, path := gw.upstream.snapshot()
	require.Equal(t, 1, hits)
	require.Equal(t, "/mcp/..hidden", path)

	// The gateway's own routes are untouched by the guard.
	health := gw.rawGet(t, "/healthz", "")
	require.NoError(t, health.Body.Close())
	require.Equal(t, http.StatusOK, health.StatusCode)
}

// TestE2EAllowlistLimitsUpstream drives PROXY_ALLOWED_PATHS through the
// gateway's own wiring and the real transparent backend (SPEC §1.11): a path
// outside the allowlist is a 404 even with a valid token, an ambiguous one
// inside it still a 400, the allowed path reaches the upstream, and the
// gateway's own routes stay reachable.
func TestE2EAllowlistLimitsUpstream(t *testing.T) {
	gw := newE2EGateway(t, e2eOpts{allowedPaths: []string{"/mcp"}})
	token := gw.issueAccessToken(t, "allowlist")

	outside := gw.proxyGet(t, "/v1/admin/delete", token)
	require.NoError(t, outside.Body.Close())
	require.Equal(t, http.StatusNotFound, outside.StatusCode)
	ambiguous := gw.rawGet(t, "/mcp/../v1/admin/delete", token)
	require.NoError(t, ambiguous.Body.Close())
	require.Equal(t, http.StatusBadRequest, ambiguous.StatusCode)
	hits, _, _ := gw.upstream.snapshot()
	require.Zero(t, hits, "nothing outside the allowlist may reach the upstream")

	inside := gw.proxyGet(t, "/mcp", token)
	require.NoError(t, inside.Body.Close())
	require.Equal(t, http.StatusOK, inside.StatusCode)
	hits, _, path := gw.upstream.snapshot()
	require.Equal(t, 1, hits)
	require.Equal(t, "/mcp", path)

	for _, route := range []string{"/healthz", proxy.OauthProtectedResourceEndpoint} {
		resp := gw.get(t, route)
		require.NoError(t, resp.Body.Close())
		require.Equal(t, http.StatusOK, resp.StatusCode, route)
	}
}

// TestE2EAllowlistRefusedAtStart confirms through the real wiring that an
// unusable entry stops the start and the error names the setting and the
// entry (SPEC §3.1).
func TestE2EAllowlistRefusedAtStart(t *testing.T) {
	_, err := startE2EGateway(t, e2eOpts{allowedPaths: []string{"/mcp", "/.idp"}})
	require.Error(t, err)
	require.Contains(t, err.Error(), `PROXY_ALLOWED_PATHS entry "/.idp"`)
}
