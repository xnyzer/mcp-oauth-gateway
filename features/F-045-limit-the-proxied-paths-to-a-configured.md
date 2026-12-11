---
id: F-045
title: Limit the proxied paths to a configured allowlist
type: feature
status: BACKLOG
size:
created: 2026-12-11
done:
depends-on:
superseded-by:
---

# F-045 — Limit the proxied paths to a configured allowlist

## Intake

**Problem:** The gateway forwards every path outside its own namespaces (`/.auth/`, `/.idp/`,
`/.well-known/`) to the upstream and attaches the injected upstream credential. A client that
completed the OAuth flow therefore reaches everything the upstream serves — for an upstream with
a REST API next to its MCP endpoints, destructive endpoints included — although SR-7 asks to
expose only the MCP path besides the OAuth endpoints. Only a reverse proxy in front can filter
paths today, and deployments with built-in ACME have none.

**Goal:** As an operator I want to name the paths the gateway may forward to the upstream, so
that a token for my MCP endpoint is not a key to everything else the upstream serves. What stays
the same: unset, the gateway forwards as it does today.

**Solution sketch:**
- Take over the design of the external pull request #31: an optional setting
  `PROXY_ALLOWED_PATHS` (comma-separated path prefixes); a path outside every prefix is answered
  `404` before the bearer token is looked at and never reaches the upstream; prefixes match whole
  path segments (`/mcp` covers `/mcp` and `/mcp/…`, not `/mcpx`); an entry without a leading `/`,
  or `/` alone, stops the start.
- Built on `main` by us rather than merged: the pull request carries an executable binary (56 MB)
  that must never enter the repository, predates release 0.5.0 and never ran CI.
- Harden the path check: as written it compares the raw path, so
  `/mcp/alice/../../v1/admin/delete` and its percent-encoded form pass and reach the upstream
  unchanged (shown with a standard-library reproduction of the forwarding path) — an upstream that
  resolves dot segments would then serve a path outside the allowlist. Paths with dot segments,
  raw or encoded, are refused or normalized, and the path forwarded is the one that was checked.
- Credit the contributor in the commit and the changelog; close #31 with thanks and a pointer to
  the commit (operator's go).

**Dependencies:** none.

**Still to analyse:** whether the dot-segment hardening covers the whole proxy surface or only
the allowlist; `404` (like the reserved namespaces, as proposed) or `403`; how the contributor is
credited (`Co-authored-by` with the address of their commits, or the changelog alone); the
setting's name (`PROXY_ALLOWED_PATHS`, as proposed).
