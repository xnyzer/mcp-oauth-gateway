package backend

// The stdio backend serves its clients statelessly: setupProxy runs mcp-go's
// Streamable HTTP server with WithStateLess, so the server hands out no session
// ID and asks for none. Since mcp-go 1.8.0 a server that is not stateless
// answers a request without a session ID with 400 (F-044). The protocol tests
// cannot notice that mode going — their client is mcp-go as well and carries
// whatever session ID it is given — so this test speaks plain HTTP.

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

const handshakeProtocol = "2025-06-18" // a revision with sessions, before 2026-07-28

type rpcReply struct {
	ID     json.RawMessage `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  json.RawMessage `json:"error"`
}

type httpReply struct {
	status    int
	sessionID string
	rpc       rpcReply
}

// postWithoutSession sends one JSON-RPC request the way a client of a handshake
// protocol does, but without an Mcp-Session-Id header.
func postWithoutSession(t *testing.T, url, body string) httpReply {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, url, strings.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set(mcp.HeaderProtocolVersion, handshakeProtocol)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	// Without notifications during the request the server answers in plain JSON;
	// a change to that would fail here, loudly.
	reply := httpReply{status: resp.StatusCode, sessionID: resp.Header.Get(server.HeaderKeySessionID)}
	if resp.StatusCode == http.StatusOK {
		require.NoError(t, json.Unmarshal(raw, &reply.rpc), "the reply is JSON-RPC: %s", raw)
	}
	return reply
}

func TestStdioBackendServesRequestsWithoutASessionID(t *testing.T) {
	ctx := testContext(t)
	upstreamClient, handler, err := setupProxy(ctx, zap.NewNop(), connect(t, currentUpstream(ctx)))
	require.NoError(t, err)
	t.Cleanup(func() { _ = upstreamClient.Close() })
	gateway := httptest.NewServer(handler)
	t.Cleanup(gateway.Close)
	endpoint := gateway.URL + "/mcp"

	initialize := postWithoutSession(t, endpoint, `{"jsonrpc":"2.0","id":1,"method":"initialize",`+
		`"params":{"protocolVersion":"`+handshakeProtocol+`","capabilities":{},`+
		`"clientInfo":{"name":"plain-http-client","version":"1.0"}}}`)
	require.Equal(t, http.StatusOK, initialize.status)
	require.Empty(t, initialize.sessionID, "a stateless server hands out no session ID")
	require.JSONEq(t, `1`, string(initialize.rpc.ID))
	require.Empty(t, initialize.rpc.Error)
	require.NotEmpty(t, initialize.rpc.Result)

	ping := postWithoutSession(t, endpoint, `{"jsonrpc":"2.0","id":2,"method":"ping"}`)
	require.Equal(t, http.StatusOK, ping.status, "a request without a session ID is served, not refused")
	require.JSONEq(t, `2`, string(ping.rpc.ID))
	require.Empty(t, ping.rpc.Error)
	require.JSONEq(t, `{}`, string(ping.rpc.Result), "ping answers with an empty result")
}
