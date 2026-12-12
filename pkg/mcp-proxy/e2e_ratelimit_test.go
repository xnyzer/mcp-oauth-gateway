package mcpproxy

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/xnyzer/mcp-oauth-gateway/pkg/idp"
)

// postAnyForm sends a form no endpoint accepts; the status tells limited
// (429) from not limited (anything else).
func postAnyForm(t *testing.T, gw *e2eGateway, endpoint string) *http.Response {
	t.Helper()
	resp, err := http.PostForm(gw.server.URL+endpoint, url.Values{
		"grant_type": {"authorization_code"},
		"token":      {"any"},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

// TestE2ERevocationAndIntrospectionRateLimits verifies that RATE_LIMIT_TOKEN
// also limits /.idp/revoke and /.idp/introspect — each endpoint in a bucket of
// its own, so neither spends the token endpoint's budget — and that 0
// switches all three off (F-037, AC-5).
func TestE2ERevocationAndIntrospectionRateLimits(t *testing.T) {
	t.Run("one bucket per endpoint at the token limit", func(t *testing.T) {
		core, logs := observer.New(zap.InfoLevel)
		gw := newE2EGateway(t, e2eOpts{tokenLimit: "1/m", logger: zap.New(core)})

		for _, endpoint := range []string{idp.RevocationEndpoint, idp.IntrospectionEndpoint} {
			require.NotEqual(t, http.StatusTooManyRequests, postAnyForm(t, gw, endpoint).StatusCode,
				"%s: the first request passes", endpoint)
			limited := postAnyForm(t, gw, endpoint)
			require.Equal(t, http.StatusTooManyRequests, limited.StatusCode, endpoint)
			require.Equal(t, "temporarily_unavailable", decodeJSON(t, limited)["error"])
		}

		// Revocation and introspection spent their own budgets, not the token
		// endpoint's: its first request still passes, its second is limited.
		require.NotEqual(t, http.StatusTooManyRequests, postAnyForm(t, gw, idp.TokenEndpoint).StatusCode)
		require.Equal(t, http.StatusTooManyRequests, postAnyForm(t, gw, idp.TokenEndpoint).StatusCode)

		var endpoints []string
		for _, event := range logs.FilterField(zap.String("event", "rate_limited")).All() {
			endpoints = append(endpoints, event.ContextMap()["endpoint"].(string))
		}
		require.ElementsMatch(t, []string{"revoke", "introspect", "token"}, endpoints)
	})

	t.Run("0 switches all three off", func(t *testing.T) {
		gw := newE2EGateway(t, e2eOpts{tokenLimit: "0"})
		for _, endpoint := range []string{idp.RevocationEndpoint, idp.IntrospectionEndpoint, idp.TokenEndpoint} {
			for range 3 {
				require.NotEqual(t, http.StatusTooManyRequests, postAnyForm(t, gw, endpoint).StatusCode, endpoint)
			}
		}
	})
}
