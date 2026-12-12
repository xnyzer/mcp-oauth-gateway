package proxy

import (
	"context"
	"crypto"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/mattn/go-jsonpointer"

	"github.com/xnyzer/mcp-oauth-gateway/pkg/keys"
)

// ErrTokenInactive is returned by Config.TokenActive when the token's
// server-side record is gone (revoked or unknown).
var ErrTokenInactive = errors.New("access token is not active")

// Config carries all options for the authenticated proxy surface (SPEC §1.11).
type Config struct {
	// ExternalURL is the normalized issuer (no trailing slash, SPEC §0);
	// it is compared against the token's iss and aud claims.
	ExternalURL string
	Proxy       http.Handler
	// VerificationKey resolves a token's kid header to a public key and
	// its JWS alg (RS256/ES256); ok=false for unknown kids. Backed by the
	// key manager, it covers the active and all retiring keys (SPEC §2.3.3).
	VerificationKey func(kid string) (pub crypto.PublicKey, alg string, ok bool)
	// ProxyHeaders are static headers added to every upstream request (FR-6).
	ProxyHeaders http.Header
	// HTTPStreamingOnly rejects GET-SSE requests with 405 (SPEC §1.11.3).
	HTTPStreamingOnly bool
	// AllowedPathPrefixes is PROXY_ALLOWED_PATHS: when set, only these paths
	// and the paths below them are forwarded, matched on segment boundaries
	// (SPEC §1.11). Empty forwards every non-reserved path. NewProxyRouter
	// validates and normalises the entries (SPEC §3.1).
	AllowedPathPrefixes []string
	// ForwardAuthorizationHeader forwards the validated client bearer upstream.
	ForwardAuthorizationHeader bool
	HeaderMapping              map[string]string
	HeaderMappingBase          string
	// ClockSkew is the leeway applied to exp/nbf/iat validation (SPEC §1.11.1).
	ClockSkew time.Duration
	// TokenActive checks the token's server-side record after stateless
	// validation (revocation, SPEC §2.4). It returns nil when active,
	// ErrTokenInactive when revoked/unknown, and any other error on store
	// failure (fail-closed → 503). nil disables the check.
	TokenActive func(ctx context.Context, rawToken string) error
}

type ProxyRouter struct {
	cfg Config
}

func NewProxyRouter(cfg Config) (*ProxyRouter, error) {
	if cfg.VerificationKey == nil {
		return nil, errors.New("proxy config requires a verification key lookup")
	}
	// Defensive re-normalization (SPEC §0): iss/aud comparison and the PRM
	// document must always use the no-trailing-slash issuer form.
	cfg.ExternalURL = strings.TrimSuffix(cfg.ExternalURL, "/")
	allowed, err := normalizeAllowedPaths(cfg.AllowedPathPrefixes)
	if err != nil {
		return nil, err
	}
	cfg.AllowedPathPrefixes = allowed
	return &ProxyRouter{cfg: cfg}, nil
}

const (
	OauthProtectedResourceEndpoint = "/.well-known/oauth-protected-resource"
	// jwksPath is fixed by SPEC §1.8; kept in sync with pkg/idp.JWKSEndpoint.
	jwksPath = "/.well-known/jwks.json"
)

func (p *ProxyRouter) SetupRoutes(router gin.IRouter) {
	router.GET(OauthProtectedResourceEndpoint, p.handleProtectedResource)
	router.Use(p.handleProxy)
}

type protectedResourceResponse struct {
	Resource               string   `json:"resource"`
	AuthorizationServers   []string `json:"authorization_servers"`
	JWKSURI                string   `json:"jwks_uri"`
	BearerMethodsSupported []string `json:"bearer_methods_supported"`
	ScopesSupported        []string `json:"scopes_supported"`
	ResourceName           string   `json:"resource_name"`
}

func (p *ProxyRouter) handleProtectedResource(c *gin.Context) {
	c.JSON(http.StatusOK, protectedResourceResponse{
		Resource:               p.cfg.ExternalURL,
		AuthorizationServers:   []string{p.cfg.ExternalURL},
		JWKSURI:                p.cfg.ExternalURL + jwksPath,
		BearerMethodsSupported: []string{"header"},
		ScopesSupported:        []string{},
		ResourceName:           "mcp-oauth-gateway",
	})
}

// abortUnauthorized writes the RFC 6750 challenge pointing clients at the PRM
// document (RFC 9728 §5, SPEC §1.11.2). errorCode is empty when no token was
// presented (RFC 6750 §3: no error attribute in that case).
func (p *ProxyRouter) abortUnauthorized(c *gin.Context, errorCode string, description string) {
	challenge := fmt.Sprintf("Bearer resource_metadata=%q", p.cfg.ExternalURL+OauthProtectedResourceEndpoint)
	if errorCode != "" {
		challenge += fmt.Sprintf(", error=%q, error_description=%q", errorCode, description)
	}
	c.Header("WWW-Authenticate", challenge)
	body := gin.H{"error": "unauthorized"}
	if errorCode != "" {
		body = gin.H{"error": errorCode, "error_description": description}
	}
	c.AbortWithStatusJSON(http.StatusUnauthorized, body)
}

// handleProxy serves the protected proxy surface (SPEC §1.11): path guard,
// token, streaming mode, then the request goes upstream with the configured
// headers.
func (p *ProxyRouter) handleProxy(c *gin.Context) {
	if p.rejectPath(c) {
		return
	}
	claims, ok := p.authenticate(c)
	if !ok {
		return
	}
	if p.cfg.HTTPStreamingOnly && isSSEGetRequest(c.Request) {
		c.AbortWithStatusJSON(http.StatusMethodNotAllowed, gin.H{"error": "SSE (GET) streaming is not supported by this backend; use POST-based HTTP streaming instead"})
		return
	}
	p.injectUpstreamHeaders(c.Request.Header, claims)
	p.cfg.Proxy.ServeHTTP(c.Writer, c.Request)
}

// -- Token validation (SPEC §1.11.1) ------------------------------------------

// authenticate validates the bearer token and its server-side record. On
// failure it answers the request and returns ok=false.
func (p *ProxyRouter) authenticate(c *gin.Context) (claims jwt.MapClaims, ok bool) {
	authHeader := c.Request.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		p.abortUnauthorized(c, "", "")
		return nil, false
	}
	bearerToken := strings.TrimPrefix(authHeader, "Bearer ")

	claims = jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(bearerToken, claims, keys.NewKeyfunc(p.cfg.VerificationKey),
		jwt.WithIssuer(p.cfg.ExternalURL),
		jwt.WithAudience(p.cfg.ExternalURL),
		// Every issued token carries exp (SPEC §1.7); requiring it closes
		// the door on non-expiring tokens should another signer ever share
		// the key set.
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(p.cfg.ClockSkew),
	)
	if err != nil || !token.Valid {
		p.abortUnauthorized(c, "invalid_token", "the access token is invalid or expired")
		return nil, false
	}
	if !p.isTokenActive(c, bearerToken) {
		return nil, false
	}
	return claims, true
}

// isTokenActive is the revocation check (SPEC §2.4): the token must still
// have a server-side record. A store failure denies access (fail-closed,
// SR-3). On failure it answers the request.
func (p *ProxyRouter) isTokenActive(c *gin.Context, bearerToken string) bool {
	if p.cfg.TokenActive == nil {
		return true
	}
	switch err := p.cfg.TokenActive(c.Request.Context(), bearerToken); {
	case errors.Is(err, ErrTokenInactive):
		p.abortUnauthorized(c, "invalid_token", "the access token has been revoked")
		return false
	case err != nil:
		c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "temporarily_unavailable"})
		return false
	}
	return true
}

// -- Upstream headers (SPEC §1.11.4, §1.11.5) ---------------------------------

// injectUpstreamHeaders prepares the request headers for the upstream: the
// client's bearer is dropped unless forwarding is on, the configured
// credential headers are injected, and mapped claims become identity headers.
func (p *ProxyRouter) injectUpstreamHeaders(header http.Header, claims jwt.MapClaims) {
	if !p.cfg.ForwardAuthorizationHeader {
		header.Del("Authorization")
	}
	for _, headerName := range p.cfg.HeaderMapping {
		header.Del(headerName)
	}
	for key, values := range p.cfg.ProxyHeaders {
		// Drop any inbound copy before injecting, exactly as the header
		// mapping above does. The client controls its own request headers —
		// the MCP 2026-07-28 transport even mirrors tool parameters into
		// Mcp-Param-* headers and obliges intermediaries to forward what they
		// do not recognise — so Add alone would leave the client's value
		// ahead of the configured one, and an upstream reading Header.Get
		// would see the client's instead of the injected credential (FR-6,
		// SR-7). Del also covers the Authorization case.
		header.Del(key)
		for _, value := range values {
			header.Add(key, value)
		}
	}
	p.applyHeaderMapping(header, claims)
}

// applyHeaderMapping sets the HEADER_MAPPING identity headers from the
// token's claims; a pointer that resolves to nothing sets no header.
func (p *ProxyRouter) applyHeaderMapping(header http.Header, claims jwt.MapClaims) {
	if len(p.cfg.HeaderMapping) == 0 {
		return
	}
	source := p.headerMappingSource(claims)
	if source == nil {
		return
	}
	for pointer, headerName := range p.cfg.HeaderMapping {
		val, err := jsonpointer.Get(source, pointer)
		if err != nil {
			continue
		}
		header.Set(headerName, claimHeaderValue(val))
	}
}

// headerMappingSource returns the part of the claims HEADER_MAPPING_BASE
// points at, or nil when it resolves to nothing.
func (p *ProxyRouter) headerMappingSource(claims jwt.MapClaims) any {
	var source any = map[string]any(claims)
	if p.cfg.HeaderMappingBase == "/" {
		return source
	}
	val, err := jsonpointer.Get(source, p.cfg.HeaderMappingBase)
	if err != nil {
		return nil
	}
	return val
}

// claimHeaderValue renders a claim as a header value: a string as it is, an
// array as its string items joined by commas, anything else in %v form.
func claimHeaderValue(val any) string {
	switch v := val.(type) {
	case string:
		return v
	case []any:
		var parts []string
		for _, item := range v {
			if s, ok := item.(string); ok {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, ",")
	default:
		return fmt.Sprintf("%v", v)
	}
}

func isSSEGetRequest(r *http.Request) bool {
	if r.Method != http.MethodGet {
		return false
	}
	accept := r.Header.Get("Accept")
	if accept == "" {
		return false
	}
	for _, value := range strings.Split(accept, ",") {
		mediaType := strings.TrimSpace(strings.ToLower(value))
		if idx := strings.Index(mediaType, ";"); idx != -1 {
			mediaType = strings.TrimSpace(mediaType[:idx])
		}
		if mediaType == "text/event-stream" {
			return true
		}
	}
	return false
}
