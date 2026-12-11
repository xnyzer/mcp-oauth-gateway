package proxy

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

// -- Path guard (SPEC §0, §1.11) ----------------------------------------------
//
// The gateway forwards a path as it received it — the reverse proxy sends
// URL.EscapedPath() — while its own checks read the decoded URL.Path. Nothing
// in between resolves dot segments: gin does not clean the catch-all's path,
// and neither does the reverse proxy. A path that passes the checks could
// therefore name another resource once the upstream resolves it, so the guard
// refuses every path the upstream could read differently, before any other
// check looks at it.

// reservedPrefixes are gateway-owned namespaces (SPEC §0). Paths inside them
// that reach the catch-all (e.g. config-disabled endpoints such as
// /.idp/register with DCR_ENABLED=false) must 404 — never be proxied
// upstream.
var reservedPrefixes = []string{"/.idp/", "/.auth/", "/.well-known/"}

// rejectPath answers a request whose path must not reach the upstream and
// reports whether it did. It runs ahead of the token check, in the order of
// SPEC §1.11: ambiguous path, reserved namespace, allowlist.
func (p *ProxyRouter) rejectPath(c *gin.Context) bool {
	if isAmbiguousPath(c.Request.URL) {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"error":             "invalid_request",
			"error_description": "the request path contains a dot segment or an encoded separator",
		})
		return true
	}
	if isReservedPath(c.Request.URL.Path) || !p.isPathAllowed(c.Request.URL.Path) {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "not_found"})
		return true
	}
	return false
}

// isPathAllowed reports whether the decoded path equals an allowlist entry or
// lies below one, on a segment boundary: "/mcp" covers "/mcp" and "/mcp/x",
// not "/mcpx". Without an allowlist every path is allowed. The decoded path
// has the segments the upstream receives, as isAmbiguousPath ran first.
func (p *ProxyRouter) isPathAllowed(decodedPath string) bool {
	if len(p.cfg.AllowedPathPrefixes) == 0 {
		return true
	}
	for _, prefix := range p.cfg.AllowedPathPrefixes {
		if decodedPath == prefix || strings.HasPrefix(decodedPath, prefix+"/") {
			return true
		}
	}
	return false
}

// isAmbiguousPath reports whether the upstream could read the path as other
// segments than the gateway checks: a dot segment in the decoded path, or an
// encoded separator in the path as sent or as forwarded. Both forms are read:
// RawPath keeps the client's own escaping whenever it differs from Go's, but
// EscapedPath — what is forwarded — rebuilds the path from the decoded form
// when RawPath holds a character Go would escape ("/mcp%2F|x" goes out as
// "/mcp/%7Cx").
func isAmbiguousPath(requestURL *url.URL) bool {
	return hasDotSegment(requestURL.Path) ||
		hasEncodedSeparator(requestURL.RawPath) ||
		hasEncodedSeparator(requestURL.EscapedPath())
}

// hasDotSegment reports whether the decoded path has a "." or ".." segment.
// A backslash counts as a separator and a segment ends at its first ";", as
// Windows servers and Java servlet containers read paths ("\..\", "/..;/").
func hasDotSegment(decodedPath string) bool {
	isSeparator := func(r rune) bool { return r == '/' || r == '\\' }
	for _, segment := range strings.FieldsFunc(decodedPath, isSeparator) {
		name, _, _ := strings.Cut(segment, ";")
		if name == "." || name == ".." {
			return true
		}
	}
	return false
}

// hasEncodedSeparator reports whether an escaped path carries an encoded "/"
// or "\": an upstream that leaves it encoded sees other segments than the
// decoded path the gateway checked. A raw backslash counts too, as it is
// forwarded encoded.
func hasEncodedSeparator(escapedPath string) bool {
	lowered := strings.ToLower(escapedPath)
	return strings.Contains(lowered, "%2f") || strings.Contains(lowered, "%5c")
}

// isReservedPath reports whether the path lies in a gateway-owned namespace.
func isReservedPath(decodedPath string) bool {
	for _, prefix := range reservedPrefixes {
		if strings.HasPrefix(decodedPath, prefix) {
			return true
		}
	}
	return false
}

// -- Allowlist entries (SPEC §3.1) --------------------------------------------

// normalizeAllowedPaths validates the PROXY_ALLOWED_PATHS entries and returns
// them without surrounding spaces and trailing slashes. One entry that cannot
// be used stops the start (fail-fast): dropping it would leave the operator
// with a different allowlist than the one written down.
func normalizeAllowedPaths(entries []string) ([]string, error) {
	normalized := make([]string, 0, len(entries))
	for _, entry := range entries {
		prefix, err := normalizeAllowedPath(entry)
		if err != nil {
			return nil, err
		}
		normalized = append(normalized, prefix)
	}
	return normalized, nil
}

// normalizeAllowedPath checks one entry. It must be a plain absolute path: a
// request with "\" or a dot segment is always refused, so such an entry would
// never match; "%", "?" and "#" would not mean what they usually do in an
// entry compared with the decoded path, and could only match a request that
// percent-encodes them. An entry inside a reserved namespace is never
// forwarded, and "/" alone would allow everything, which is what leaving the
// setting unset means.
func normalizeAllowedPath(entry string) (string, error) {
	trimmed := strings.TrimSpace(entry)
	switch {
	case !strings.HasPrefix(trimmed, "/"):
		return "", fmt.Errorf("PROXY_ALLOWED_PATHS entry %q must start with /", entry)
	case strings.ContainsAny(trimmed, `%?#\`) || hasDotSegment(trimmed):
		return "", fmt.Errorf(`PROXY_ALLOWED_PATHS entry %q must be a plain path: no "%%", "?", "#", "\", "." or ".." segment`, entry)
	}
	prefix := strings.TrimRight(trimmed, "/")
	switch {
	case prefix == "":
		return "", fmt.Errorf("PROXY_ALLOWED_PATHS entry %q would allow every path; leave the setting unset for that", entry)
	case isReservedPath(prefix + "/"):
		return "", fmt.Errorf("PROXY_ALLOWED_PATHS entry %q lies in a namespace the gateway reserves (/.idp, /.auth, /.well-known)", entry)
	}
	return prefix, nil
}
