package proxy

import (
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
// reports whether it did. It runs ahead of the token check (SPEC §1.11).
func rejectPath(c *gin.Context) bool {
	if isAmbiguousPath(c.Request.URL) {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"error":             "invalid_request",
			"error_description": "the request path contains a dot segment or an encoded separator",
		})
		return true
	}
	if isReservedPath(c.Request.URL.Path) {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "not_found"})
		return true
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
