---
id: F-037
title: Keep untrusted JWTs away from the go-jose v3 parser in Fosite
type: fix
status: BACKLOG
size:
created: 2026-12-08
done:
depends-on:
superseded-by:
---

# F-037 — Keep untrusted JWTs away from the go-jose v3 parser in Fosite

## Intake

**Problem:** Three Dependabot alerts (GHSA-mgcc-cww5-fp2q high; GHSA-vvm8-gf78-28g4 and
GHSA-4w3g-jfj2-cw2q medium) hit `go-jose/v3`, which arrives only through Fosite and has no fixed
release; Fosite's latest release and its master still require v3. Fosite parses attacker-supplied
JWTs with go-jose before any check, so anyone can make the public auth boundary burn CPU without
credentials: a crafted RSA key in the JWS header costs cubic time to validate. govulncheck does
not see these advisories (the Go vulnerability database lists them only for v4), so a green
`vulncheck` after F-036 will not cover them.

**Goal:**
- *Is:* two paths reach go-jose without authentication. (1) `client_assertion` at `/.idp/token`
  and `/.idp/revoke`: Fosite parses it before it looks up a client, although the gateway offers
  no assertion-based client authentication (SPEC §1: `client_secret_basic`, `client_secret_post`,
  `none`). (2) An `Authorization: Bearer` token at `/.idp/introspect`: decoded through the
  gateway's Fosite signer with no client authentication, although SPEC §1.10 requires it.
  Revocation and introspection have no rate limit. Measured locally against Fosite v0.49.0 and
  go-jose v3.0.5: a 2.4 KB token takes 225 ms to parse, about six times more per doubling of the
  prime size. Not affected: the proxy's bearer check (golang-jwt), `/.idp/authorize` (Fosite
  rejects `request` objects for the gateway's client type before parsing), and the RFC 7523 grant
  (not composed).
- *Should:* no request hands go-jose a token the gateway did not issue itself; each path rejects
  a crafted token fast, before Fosite parses it; the three alerts are dismissed with a reason that
  points here.
- *Reproduce:* a JWS whose protected header carries a `jwk` with `d` and an oversized prime `p`,
  sent as `client_assertion` (jwt-bearer assertion type) to the token endpoint, or as bearer to
  the introspection endpoint.

**Solution sketch:**
- Reject `client_assertion` and `client_assertion_type` at the token and revocation endpoints
  before Fosite — the gateway never offers that method, so this enforces the contract.
- Pre-check every token Fosite decodes in the gateway's signer before go-jose sees it: a size cap
  that fits the gateway's own tokens, and only the header fields the gateway itself sets.
- Bring introspection in line with SPEC §1.10: reject bearer-authenticated introspection or
  justify keeping it; rate limits for introspection and revocation like `/token`.
- A body size limit for the Fosite-backed POST endpoints.
- Regression tests per path with a crafted header key and deep nesting; the THREAT-MODEL DoS row
  and the changelog; ship in one patch release with F-036.

**Dependencies:** none — ships in the same patch release as F-036.

**Still to analyse:**
- The nested-JSON crash (GHSA-vvm8-gf78-28g4) is likely reachable through the same paths but
  untested; the pre-check must cover it.
- Fosite is dormant (no push to master since 2025-11-20), so go-jose v3 will not be replaced
  upstream. Whether that warrants its own feature (patched fork, own move to v4, another base)
  is outside this fix.
