---
id: F-037
title: Keep untrusted JWTs away from the go-jose v3 parser in Fosite
type: fix
status: DONE
size: L
created: 2026-12-08
done: 2026-12-08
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
- *Is:* one path reaches go-jose without authentication, a second one with any live access
  token. (1) `client_assertion` at `/.idp/token` and `/.idp/revoke`: Fosite parses it before it
  looks up a client, although the gateway offers no assertion-based client authentication
  (SPEC §1: `client_secret_basic`, `client_secret_post`, `none`). (2) Introspection, by bearer
  header or `token` parameter: Fosite looks the token up by its signature segment, then decodes
  it through the gateway's Fosite signer — so a token with a forged header and payload but the
  signature segment of a stored access token reaches go-jose (measured: 233 ms with an
  8192-bit prime, against 0 ms with an invented signature segment).
  Revocation and introspection have no rate limit. Measured locally against Fosite v0.49.0 and
  go-jose v3.0.5: a 2.4 KB token takes 225 ms to parse, about six times more per doubling of the
  prime size. Not affected: the proxy's bearer check (golang-jwt), `/.idp/authorize` (Fosite
  rejects `request` objects for the gateway's client type before parsing), and the RFC 7523 grant
  (not composed).
- *Should:* no request hands go-jose a token the gateway did not issue itself; each path rejects
  a crafted token fast, before Fosite parses it; the three alerts stay open until the Fosite
  release with go-jose v4 closes them.
- *Reproduce:* a JWS whose protected header carries a `jwk` with `d` and an oversized prime `p`,
  sent as `client_assertion` (jwt-bearer assertion type) to the token endpoint, or — with the
  signature segment of a live access token appended — as bearer to the introspection endpoint.

**Solution sketch:** (brought to the decided state at planning, 2026-12-08)
- Refuse `client_assertion` and `client_assertion_type` in Fosite's client-authentication hook,
  which the token and revocation endpoints both pass — the gateway never offers that method, so
  this enforces the contract.
- Verify every access token's signature with golang-jwt in the gateway's signer before Fosite and
  go-jose parse it, so only tokens the gateway issued reach go-jose.
- Rate-limit revocation and introspection with the token endpoint's setting.
- Regression tests per path; SPEC, THREAT-MODEL, operator docs and changelog; ships in one patch
  release with F-036.

**Dependencies:** none — ships in the same patch release as F-036.

**Still to analyse:** settled at planning — verifying the signature first covers the nested-JSON
crash, and go-jose v4 comes with the next Fosite release (see Decisions).

## Specification

### Acceptance criteria

- [x] AC-1 — Given any client, when a request to `/.idp/token` or `/.idp/revoke` carries
  `client_assertion` or `client_assertion_type` — alone, together, or next to valid Basic
  credentials — then Fosite's JWT parser never sees the assertion, and the request fails client
  authentication with `401 invalid_client`; at `/.idp/token` the answer carries a hint that
  assertion-based client authentication is not offered (Fosite renders `/.idp/revoke`'s
  `invalid_client` without one). A request rejected for another reason — no or an unsupported
  `grant_type`, a foreign `resource` — gets that reason's error instead. — proof:
  `TestRefuseClientAssertion` (Fosite's default strategy never runs; red with the check
  disabled), `TestTokenEndpointRefusesClientAssertion` (the hint at `/token`; red without the
  wiring), `TestRevocationEndpointRefusesClientAssertion` (`401` where Fosite's default answers
  `400`; red without the wiring)
- [x] AC-2 — Given a confidential DCR client (`client_secret_basic`, `client_secret_post`) or a
  public client (`none` + PKCE), when it uses the token and revocation endpoints as before, then
  tokens are issued and revoked unchanged — the hook rejects nothing else. — proof: `just check`
  (the existing token, refresh and revocation tests pass) and the pass-through case of
  `TestRefuseClientAssertion`
- [x] AC-3 — Given a token whose header and payload the gateway did not sign — a foreign key,
  an unknown `kid`, an `alg` mismatch, `alg: none`, a `jwk` header, a deeply nested payload, no
  JWS at all, or any of these carrying the signature segment of a stored access token — when it
  reaches Fosite's access-token check (introspection by bearer header or by `token` parameter),
  then the gateway's signer rejects it in golang-jwt's signature check before go-jose parses
  anything; introspection answers `401` for such a bearer and `{"active": false}` for such a
  `token` parameter, as today. — proof: `TestFositeSigner_RefusesForeignTokensBeforeFositeParses`
  (seven forged variants refused by golang-jwt; without the pre-check all seven reached Fosite
  and go-jose), `TestIntrospectionRefusesForgedTokensBeforeParsing` (bearer `401`, `token`
  parameter `active: false`, each within 2 s; 15.6 s and 15.3 s without the pre-check)
- [x] AC-4 — Given a token the gateway signed with the active or a retiring key, when it is
  introspected, then the result is unchanged — `active: true` with its claims, an expired one
  `active: false` — so key rotation (SPEC §2.3.3) keeps working. — proof: the signer's existing
  rotation, ES256 and sweep tests; the own token stays active in
  `TestIntrospectionRefusesForgedTokensBeforeParsing`; `TestIntrospectionReportsExpiredOwnTokenInactive`
  (red without the wait); `TestFositeSigner_LeavesExpiredOwnTokensToFosite` (red when the
  pre-check validates claims)
- [x] AC-5 — Given `RATE_LIMIT_TOKEN` (default `60/m`), when one client IP exceeds it at
  `/.idp/revoke` or `/.idp/introspect`, then further requests get `429 temporarily_unavailable`
  and a `rate_limited` event that names the endpoint; each endpoint has its own bucket, so
  exhausting `/revoke` does not throttle `/token`; `RATE_LIMIT_TOKEN=0` disables all three.
  — proof: `TestE2ERevocationAndIntrospectionRateLimits` through the assembled gateway (the
  second request to `/revoke` and to `/introspect` gets `429 temporarily_unavailable`, `/token`
  keeps its full budget, `rate_limited` events for `revoke`, `introspect` and `token`; with `0`
  no `429`); red with the routes unlimited, with revocation sharing the token bucket, and with
  revocation ignoring the setting

### Edge cases

- EC-1 — `client_assertion_type` with a value other than jwt-bearer (Fosite today:
  `invalid_request`) → `401 invalid_client` like AC-1; any assertion parameter is refused alike.
- EC-2 — `client_assertion=` present but empty → counts as present, refused like AC-1.
- EC-3 — an own token past its `exp` → passes the signature check (claims are not validated
  there), Fosite reports it inactive as before; the pre-check must not change that answer.
- EC-4 — a token whose retiring key was swept after rotation → unknown `kid`, rejected as today.
- EC-5 — `/.idp/auth` with `scope=openid` and a crafted `request` object → still
  `request_not_supported` before any parsing (Fosite refuses request objects for the gateway's
  client type); pinned by a test so a later client-type change cannot reopen the path silently.
- EC-6 — clients behind a trusted reverse proxy → the bucket key is the client IP as resolved
  for `/token` (`TRUSTED_PROXIES`).

### Non-goals

- No move to go-jose v4 and no Fosite fork: v4 arrives with the next Fosite release through
  Dependabot; the three alerts stay open until that bump closes them.
- No request body size limit: once go-jose is out of reach, input size no longer multiplies the
  CPU cost, and Go already caps form bodies.
- Bearer-authenticated introspection stays (RFC 7662 §2.1 allows it); its token simply passes the
  signature check first.
- No new configuration variable.
- No release in this feature: F-037 ships in F-036's patch release.

### Tests

- AC-1 → a unit test of the hook: every assertion variant is refused and Fosite's default
  strategy never runs. Endpoint tests: `POST /.idp/token` with a crafted assertion, next to valid
  Basic credentials, and with a foreign type alone → `401 invalid_client` carrying the gateway's
  hint; `POST /.idp/revoke` with a foreign type → `401` where Fosite's default answers `400` —
  Fosite renders `/revoke`'s `invalid_client` without a hint, so a crafted assertion cannot be
  told apart there. Each seen red without the hook.
- AC-2 → the existing token, refresh and revocation tests stay green (`just check`).
- AC-3 → signer test, table-driven over the crafted tokens → each error comes from golang-jwt,
  none carries go-jose's "failed to unmarshal JWK". Seen red first: without the pre-check the
  `jwk` case returns go-jose's message. Plus idp tests: a crafted token carrying the signature
  segment of an issued access token, as bearer → `401` and as `token` parameter →
  `active: false`, each answered well within a bound far below go-jose's parse time for its
  crafted key (seen red without the pre-check).
- AC-4 → the existing rotation tests of the signer, plus an introspection test with an own token
  (active) and an own expired token (inactive).
- AC-5 → rate-limit test in the style of the existing endpoint test: `/revoke` and
  `/introspect` answer `429` past the limit; exhausting `/revoke` leaves `/token` open; `0`
  disables.
- EC-5 → authorize test with a crafted `request` object → `request_not_supported`.

### Embedding

- **SPEC:** §1.6 names `client_assertion` → `401 invalid_client`; §1.9 and §1.10 name the rate
  limit; §3 says `RATE_LIMIT_TOKEN` covers token, revocation and introspection.
- **THREAT-MODEL:** the DoS row gains `/revoke`, `/introspect` and the untrusted-JWT path; a
  caveat records that Fosite still carries go-jose v3 until its next release, and why the guard
  makes that tolerable.
- **Operator-facing text:** README config table, `.env.example` comment and the
  `--rate-limit-token` flag help say the limit now covers three endpoints; CHANGELOG
  "Unreleased → Security". Operators change nothing — a client that sends more than 60
  revocations or introspections a minute from one IP would now be throttled; no known client
  does.
- **docs/VERIFICATION.md §4:** one live check (`client_assertion` → `401`) so F-036's
  deployment proves the fix on the running gateway.
- No conflict with the goals, non-goals or ADRs; no ADR needed. No follow-up F-number: the
  Fosite bump arrives as a Dependabot PR.

### Open questions

- none

### Decisions

- 2026-12-08 — Rate limits for `/revoke` and `/introspect` use `RATE_LIMIT_TOKEN` with one bucket
  per endpoint (user's choice; the bucket split was proposed and not objected to). SPEC §1.9
  already ties revocation to the token endpoint's client authentication, operators get no new
  setting, and separate buckets keep revocations from eating the token budget. Found while
  planning: both endpoints check client secrets with bcrypt and had no limit, while DCR is open.
- 2026-12-08 — Guard now, go-jose v4 with the next Fosite release; the alerts stay open until
  then (user's choice, as recommended). An Ory maintainer announced the fix for the next release
  when closing Fosite PR #824 on 2026-10-29, without a date. A Fosite fork carrying the v4 patch
  was rejected: maintaining the core OAuth library ourselves conflicts with SR-1 more than the
  guard does.
- 2026-12-08 — Signature first (golang-jwt, the library and key rule the proxy already uses)
  instead of the intake's header allow-list and size cap: Fosite reads the payload before it
  checks the key, so a header filter would miss the nested-JSON crash.
- 2026-12-08 — `client_assertion` is refused in Fosite's client-authentication hook, not in each
  handler: one place covers token and revocation and any endpoint Fosite adds later.
- 2026-12-08 — The intake's body size limit and a change to bearer introspection are dropped
  (see non-goals).
- 2026-12-08 — AC-3 and the intake corrected while building F-037b: introspection looks a token
  up by its signature segment before it decodes it, so this path needs the signature of a live
  access token, not none as the intake said. F-037b stays (user's choice, as recommended): every
  connected client holds such a token and a leaked one suffices, and the signer's check keeps
  every token the gateway did not sign away from go-jose.

## Plan

**Size:** L — the effort alone is M (about ten files, mostly tests and docs, under 500 lines),
but every change sits on an auth or token path, and reach decides.

**Approach:** close the two doors through which foreign JWTs reach go-jose, each at the one place
every path passes, and rate-limit the two endpoints that had no limit.
- **Client authentication:** the gateway sets Fosite's client-authentication strategy — a hook in
  the Fosite configuration — to a small function that refuses any request carrying an assertion
  parameter and hands everything else to Fosite's default strategy. Token and revocation both
  authenticate clients through this hook.
- **Access-token checks:** the gateway's own Fosite signer verifies the signature with golang-jwt
  — the proxy's key rule: `kid` selects the key, `alg` must match it — without validating claims,
  and only then lets Fosite parse the token for its own checks. Every Fosite access-token check
  goes through this signer.
- **Rate limits:** two more limiters built from `RATE_LIMIT_TOKEN`, swept with the others and
  mounted on `/revoke` and `/introspect` the way `/token` already is.
- **Rejected:** a check in each handler (several places, and an endpoint Fosite adds later would
  be missed); a header allow-list and size cap in front of the signer (misses the payload Fosite
  reads before the key check); a Fosite fork on go-jose v4 (own maintenance of the core OAuth
  library, SR-1) — see Decisions.
- No new dependency (golang-jwt is already used by the proxy), no new endpoint, no new
  configuration variable; nothing new enters the stack, so the standards detection has no
  finding.

### F-037a — Refuse assertion-based client authentication

- The hook in the Fosite configuration of `pkg/idp`, wired where the provider is composed; if it
  cannot be wired, the gateway refuses to start rather than fall back to Fosite's default.
- Tests in `pkg/idp` for both endpoints and the assertion variants, plus the pin on the
  authorize request-object path; each new assertion seen red without the hook.
- SPEC §1.6 and §1.9 name the refusal; a CHANGELOG entry under "Unreleased → Security"; the live
  check in `docs/VERIFICATION.md` §4.
- Fulfils AC-1, AC-2, EC-1, EC-2, EC-5.

### F-037b — Verify the signature before Fosite parses an access token

- The pre-check in the signer of `pkg/keys`; claims stay Fosite's job. If its key rule ends up
  identical to the proxy's, both use one helper in `pkg/keys` instead of two copies.
- A table-driven signer test over the crafted tokens, seen red without the pre-check (go-jose's
  message); introspection tests in `pkg/idp` for a crafted bearer, a crafted `token` parameter,
  an own token and an own expired token.
- THREAT-MODEL: the untrusted-JWT path in the DoS row and the go-jose v3 caveat; the CHANGELOG
  entry extended.
- Fulfils AC-3, AC-4, EC-3, EC-4.

### F-037c — Rate-limit revocation and introspection

- Two limiters in `pkg/mcp-proxy` from the token setting, swept with the others, handed to
  `pkg/idp` and mounted on both routes; the `rate_limited` event names the endpoint.
- Tests next to the existing endpoint rate-limit test in `pkg/idp`: `429` past the limit, one
  bucket per endpoint, `0` disables.
- SPEC §1.9, §1.10 and §3; the THREAT-MODEL DoS row; README config table, `.env.example` and the
  flag help; the CHANGELOG entry extended.
- Fulfils AC-5, EC-6.

## History

### F-037a — done 2026-12-08

**Implemented:** `pkg/idp/client_auth.go` sets Fosite's client-authentication strategy — the
`ClientAuthenticationStrategy` hook of the Fosite config — to a function that refuses any request
carrying `client_assertion` or `client_assertion_type` with `invalid_client` and hands every other
request to Fosite's default strategy. `NewIDPRouter` installs it right after composing the
provider and refuses to start if it cannot. Tests in `pkg/idp/client_auth_test.go`, including the
pin on the authorize request-object path (EC-5). SPEC §1.6 and §1.9, a new "Unreleased" section
in the changelog, and a live probe in `docs/VERIFICATION.md` §4 (`401` after the fix, `400`
before; it carries no assertion).

**Decisions:**
- A fresh `invalid_client` per refusal rather than one shared error value: Fosite mutates the
  error it renders, so a shared value would race between concurrent requests.
- AC-1 narrowed after the independent review (user's choice, as recommended): the hint only at
  `/token`, because Fosite renders `/revoke`'s `invalid_client` generically; `401` only where a
  request reaches client authentication. Rendering the hint at `/revoke` ourselves would have
  meant bypassing Fosite's error writer on an auth path for a cosmetic gain.

**Deviation from plan:** the revocation test proves the wiring with a foreign assertion type
(`400` → `401`) instead of the hint; a crafted-assertion case at `/revoke` was dropped because it
stayed green without the hook. The token tests send nothing but `grant_type`, the same request as
the live probe.

**Findings:** the independent review raised three points, all fixed — AC-1 promised the hint at
`/revoke` (AC-1 narrowed); SPEC and changelog promised `401` for every such request, while other
errors win first (reworded and checked with a temporary probe: no or an unsupported `grant_type`
→ `400 invalid_request`, a foreign `resource` → `400 invalid_target`); a test helper's comment
named a parameter that does not exist (fixed). No new feature.

### F-037b — done 2026-12-08

**Implemented:** `pkg/keys/keyfunc.go` holds the gateway's key rule once — `verificationKeyFor`:
the kid selects an active or retiring key, alg must be that key's, with a named error for each
refusal — and `NewKeyfunc`, its golang-jwt adapter. `FositeSigner.Decode` now verifies a token's
signature with golang-jwt through it, claims left out, before Fosite parses anything, and reports
a refusal in Fosite's own error classes; Fosite's second key check inside its parser applies the
same rule. The proxy's bearer check uses `NewKeyfunc` instead of its own copy. Tests in
`pkg/keys/signer_test.go`, `pkg/keys/keyfunc_test.go` and `pkg/idp/introspection_guard_test.go`;
the THREAT-MODEL's DoS row and a caveat on go-jose v3 under Fosite; a second changelog entry.

**Decisions:**
- A refusal of the pre-check comes back as Fosite's `ValidationError` in the matching class
  (malformed, signature invalid, unverifiable): introspection answers the same either way, but
  Fosite's internal error mapping stays right.
- Fosite's own key check inside its parser stays as a second line; it now sees only tokens the
  pre-check verified, and applies the shared rule.

**Deviation from plan:** the premise of AC-3 was corrected before building (see Decisions under
Specification). The introspection tests bound the answer time — 2 s against about 15 s per
request measured without the pre-check — because the response alone cannot tell the paths apart.
F-037a's test helper was split so a forged header can carry any signature segment and prime size.

**Findings:**
- The independent review raised two points, both fixed: the key rule still had a copy in Fosite's
  key check (now one `verificationKeyFor` for both checks and the proxy), and an alg mismatch had
  no named error (`errAlgorithmMismatch`, tested with `errors.Is`).
- Fosite rounds an access token's expiry to the second and still accepts the second of `exp`, so
  a token stays valid up to 1.5 s past its TTL; the expired-token test waits TTL + 2 s. Not a
  gateway fault.

### F-037c — done 2026-12-08

**Implemented:** two more limiters in `pkg/mcp-proxy/sweeper.go`, `revoke` and `introspect`, built
from `RATE_LIMIT_TOKEN` and swept with the others; `pkg/mcp-proxy/router.go` hands them to the
authorization server as middleware named `revoke` and `introspect`, and `pkg/idp/idp.go` mounts
them on `/.idp/revoke` and `/.idp/introspect` the way `/token` has its own. The test drives the
assembled gateway, in a file of its own (`pkg/mcp-proxy/e2e_ratelimit_test.go`) because
`e2e_test.go` is already past the 300-line target; the e2e harness takes an optional logger to
observe auth events. SPEC §1.9, §1.10, §3 and SR-5, the THREAT-MODEL's DoS row, the README
table, `.env.example`, the flag help, and a third changelog entry marked as a config change.

**Decisions:** none beyond those under Specification.

**Deviation from plan:** the test runs through the assembled gateway in `pkg/mcp-proxy` instead
of next to the endpoint test in `pkg/idp` — only there do the real setting, the endpoint names
and `0` meet; an `idp` test would have repeated it with hand-built limiters. SR-5 named only
`/register` and `/token` and now lists all four limited OAuth endpoints. EC-6 holds by
construction, as it does for `/token`: the trusted proxies are set once on the engine, and the
new routes use the same middleware, keyed on the resolved client IP.

**Findings:** the independent review found nothing.
