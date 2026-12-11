# Threat Model — mcp-oauth-gateway

> STRIDE-oriented, kept concise. Refine alongside the implementation. The gateway sits on a
> **public trust boundary** (it is internet-reachable so vendor clouds can reach it), so the
> auth code is security-critical.

## Trust boundaries
1. Public internet → gateway (OAuth + discovery + `/mcp`). **Hostile.**
2. Gateway → upstream MCP server (internal). Trusted-ish; still authenticated (defense-in-depth).
3. Operator/admin (single user) login.

## Assets
- Upstream MCP server and the data behind it.
- Access/refresh tokens and the signing key (JWKS private key).
- The upstream credential (e.g. static bearer) injected by the gateway.
- The single user's login credential (passkey/password).

## Threats & mitigations (STRIDE)
| Threat | Vector | Mitigation (req.) |
|---|---|---|
| **Spoofing** | Forged/replayed tokens | OAuth 2.1, JWT signature + `aud`/`iss`/`exp` checks (SR-4); fail-closed (SR-3) |
| **Tampering** | Modified requests/tokens | TLS (SR-2); signed tokens; integrity checks |
| **Repudiation** | No audit trail | Structured auth-event logging (SR-8) |
| **Info disclosure** | Token/secret leak | TLS; no secrets in logs (SR-8); upstream credential never exposed to client (FR-6); no third-party TLS termination |
| **DoS** | `/register`,`/token`,`/revoke`,`/introspect`,login flooding; crafted JWTs that make Fosite's go-jose v3 parser spend unbounded CPU or crash | Rate-limiting, auto-expiry + cap on DCR clients (SR-5), login lockout (SR-6); lean surface (SR-10); client assertions refused before parsing, and only tokens the gateway signed reach go-jose (signature checked first) |
| **Elevation** | Auth bypass via gateway bug | Vetted OAuth lib (SR-1); fail-closed (SR-3); defense-in-depth — upstream auth still required, internal services not exposed (SR-7); proxied paths limited to `PROXY_ALLOWED_PATHS` when set, ambiguous paths (dot segments, encoded separators) refused before the token check (SPEC §0, §1.11) |

## Accepted risks (by design)
- **Open `/register` endpoint** (DCR is open per spec) — gated by the user-login step; abuse
  bounded by SR-5.
- **Public reachability of `/mcp`** — required for cloud-originated clients; protected by OAuth +
  defense-in-depth.

## Notable caveats
- End-to-end behavior against real clients is **verified** (F-006c): Claude web **and** iOS both
  connect via live CIMD, and passkey enrol+login works in Safari (desktop) + iOS (iCloud
  Keychain). Residual integration risk remains for untested clients and future client/spec
  changes — re-verify on each.
- Spec is fast-moving (DCR vs CIMD; client behaviors). Verified against the **final MCP
  authorization spec 2026-07-28** (F-017), with per-requirement conformance recorded in
  `docs/MCP-CONFORMANCE.md`. Two results belong here rather than in a release note: the re-check found a
  **spoofing path on the credential injection** — a client could shadow a configured
  `PROXY_HEADERS` value, fixed in F-017b — and one transport requirement the gateway **does not
  satisfy**: `Origin` is never validated (MUST since protocol 2025-03-26, missed by the F-006b
  audit). The latter is mitigated rather than closed: `/mcp` is bearer-protected and `/.auth/*`
  carries CSRF tokens plus `SameSite=Lax` (F-012c), so a **loopback deployment** is the exposed
  case. Tracked as F-021.
- A self-written gateway owns auth-server security; the mandatory pre-release **security review**
  was completed (F-006b: 0 crit / 1 high / 9 med / 19 low — all fixed across F-006b/F-007/F-012)
  and vetted-library use (SR-1, Ory Fosite) is non-negotiable. The review was an **internal**
  adversarial audit, not an external third-party pentest; security is maintained continuously
  (Dependabot, weekly `govulncheck`, a weekly Grype scan of the release image's OS packages,
  CodeQL; actions pinned by commit, F-032; `main` and the release tags protected by rulesets
  without bypass, releases immutable from the first one after 0.5.2, F-039), not "finished".
  The image tags on GHCR stay movable — operators pin the image by digest.
- **Fosite still carries go-jose v3**, which has no fixed release for GHSA-mgcc-cww5-fp2q,
  GHSA-vvm8-gf78-28g4, GHSA-4w3g-jfj2-cw2q and GHSA-6mp9-8xrw-74r4; v4 is expected with Fosite's
  next release. Until then the gateway keeps untrusted input away from it: assertion-based client
  authentication is refused before Fosite parses it, and the signer verifies a token's signature
  with golang-jwt before Fosite decodes it, so go-jose only ever parses what the gateway signed; the
  claims it signs are the gateway's own values and the userinfo of the operator's own OIDC provider,
  filtered to the configured fields. (Introspection reaches the signer only for a token whose
  signature segment matches a stored access token — a path for token holders, not for strangers.)
  Tracked as F-037. Since 2026-12-09 the Go vulnerability database lists these advisories for v3 as
  well — GO-2026-6810, -6811, -6812, and GO-2026-6813, which combines -6811 and -6812 and appears as
  GHSA-6mp9-8xrw-74r4, for which Dependabot has no alert. `govulncheck` reports GO-2026-6810, -6812
  and -6813 as reachable; GO-2026-6811, a panic in CBC-HMAC decryption, only as imported, as the
  gateway never decrypts JWE. The `vulncheck` job accepts the three through a reviewed list,
  `.github/vulncheck-accepted.json`, each with its reason and a re-check date, and fails again as
  soon as a fix exists, a finding is gone or a date has passed (F-043). Dependabot's alerts stay
  open until the Fosite bump closes them.
