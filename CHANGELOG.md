# Changelog

All notable changes are documented here, following
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versions follow
[SemVer](https://semver.org/spec/v2.0.0.html). **Schema migrations and config changes are
called out explicitly** (SPEC §2.5) — read them before upgrading. Downgrades are unsupported.

## [0.6.1] — 2026-12-12

A fix release for the operator's login. A login opened directly no longer ends on an error page:
it lands where there is something to do, and the pages after the login share a navigation bar.
**Nothing to do besides upgrading** — no configuration, data or token changes, so the signing key
and the stored tokens carry over and connected clients stay connected. Pin the image by version
and digest when you upgrade (README, Operations → Upgrades).

### Fixed

- **A direct login lands on the settings page.** A login that no page had sent the browser to —
  opening `/.auth/login` directly — ended on `/`, which belongs to the protected proxy surface
  and answered `{"error":"unauthorized"}`. The operator account (a password or passkey login)
  now lands on `/.auth/settings`; an OIDC login, which may not open that page, lands on a short
  signed-in view of `/.auth/login`. A login that a page sent to the login — the consent step of
  a connecting client — still returns to that page. SPEC §1.12.
- **The login page knows an existing session.** Opening `/.auth/login` while logged in no longer
  shows the form again: the operator account goes to the settings page, any other session sees
  the signed-in view. With OIDC as the only login and automatic selection on, this also ends the
  loop through the provider that a second visit would have started.

### Changed

- **Navigation after the login.** The settings page and the signed-in view share a bar at the
  top with the pages the session may open and "Log out"; the log-out link at the foot of the
  settings page moved into it.

### Security

- **The login redirect is hardened.** A stored post-login target with a control character is
  refused like any other unsafe target: browsers drop tabs and newlines from a URL, so such a
  target could have pointed to another site. A session value of an unexpected type — the login
  flag, the OIDC state — gets `401` or an error page instead of a panic on the request path, and
  an empty OIDC state is refused. The gateway never writes such values into its signed session
  cookie; the checks keep a later change from opening a gap.

## [0.6.0] — 2026-12-11

A feature and security release. The gateway now refuses request paths with dot segments or
encoded separators, which an upstream could read as a path the gateway never checked, and a new
opt-in setting, `PROXY_ALLOWED_PATHS`, limits the paths it forwards to the upstream. **Nothing
to do besides upgrading** — no data or token changes, so the signing key and the stored tokens
carry over and connected clients stay connected. If your upstream serves more than MCP, set
`PROXY_ALLOWED_PATHS` to your MCP path (for example `/mcp`). Pin the image by version and
digest when you upgrade (README, Operations → Upgrades).

### Added

- **`PROXY_ALLOWED_PATHS` — limit what an access token unlocks.** By default every non-reserved
  path is forwarded, so a connected client reaches everything the upstream serves, with the
  injected credential attached: an upstream that exposes a REST or admin API next to `/mcp`
  hands that API to every client that completed the OAuth flow. The new setting (flag
  `--proxy-allowed-paths`) lists the path prefixes clients may use — `/mcp`, or `/mcp/tenant-a`
  on a multi-tenant upstream; anything else is `404` before the token is looked at, like a
  reserved namespace. Prefixes match whole segments. An entry that is not a plain absolute
  path, `/` alone, an entry in a reserved namespace or a value that names no entry (`,`) stops
  the start.
  **Config change, opt-in; no migration** — unset, nothing changes. Proposed, with its first
  implementation, in pull request #31. SPEC §1.11, §3.1.

### Security

- **Paths with dot segments or encoded separators are refused.** The gateway forwards a path as
  it receives it while its checks read the decoded form, so a path such as
  `/x/../.idp/register` passed the check of the gateway's own namespaces and reached the
  upstream unchanged — and an upstream that resolves `..` served a path the gateway meant to
  keep from it. A request to the proxy surface whose path has a `.` or `..` segment — raw or
  percent-encoded, with `\` read as a separator and `;` ending a segment — or carries an encoded
  `/` or `\` (`%2F`, `%5C`) is now answered `400` (`invalid_request`) before the token is
  looked at, and never reaches the upstream. HTTP clients resolve dot segments before sending,
  so MCP clients are not affected. **Behaviour change, no configuration change:** anything that
  sent such paths through the gateway on purpose now gets `400`. SPEC §0, §1.11.

## [0.5.3] — 2026-12-11

A maintenance release: three Go modules move to their current versions, and from this release
on a published release keeps its tag and files. **Nothing to do besides upgrading** — no
configuration, data or token changes, so the signing key and the stored tokens carry over and
connected clients stay connected. Consider pinning the image by version and digest when you
upgrade (README, Operations → Upgrades).

### Security

- **A published release keeps its tag and files.** From this release on, a release's tag and
  files are locked once it is out — only its title and notes stay editable — and GitHub signs
  an attestation that `gh release verify v<version> -R xnyzer/mcp-oauth-gateway` checks.
  Rulesets keep `main` and the release tags from being rewritten, moved or deleted, and they
  hold for the maintainer too. The image tags on GHCR can still be moved, so pin the image by
  version and digest — `ghcr.io/xnyzer/mcp-oauth-gateway:<version>@sha256:<digest>`; the
  README (Operations → Upgrades) shows how to read the digest. Nothing changes for running
  deployments.

### Changed

- **Go modules updated:** `github.com/mark3labs/mcp-go` 1.8.0, `go.etcd.io/bbolt` 1.5.1 and
  `golang.org/x/arch` 0.34.0. Only deployments with a stdio upstream run mcp-go, and their
  clients may notice two answers: a protocol version per request that the gateway does not know
  gets the error the 2026-07-28 specification defines, naming the versions it speaks, and
  malformed parameters get "Invalid Params". The stdio backend stays stateless, so mcp-go's new
  session rules do not apply to it. bbolt and x/arch change nothing the gateway uses. Nothing to
  do besides upgrading.

## [0.5.2] — 2026-12-11

A security release for deployments that obtain their certificate through built-in ACME: anyone
who could reach the TLS port could make the gateway spend excessive CPU with a crafted host
name. **Nothing to do besides upgrading** — no configuration, data or token changes, so the
signing key and the stored tokens carry over and connected clients stay connected. Deployments
behind a reverse proxy are not affected, but only the latest release is supported, so upgrade
them too.

### Security

- **A crafted host name no longer burns CPU where the gateway obtains its certificate through
  built-in ACME.** `golang.org/x/net` moves from 0.63.0 to 0.65.0 and closes GO-2026-7051
  (CVE-2026-97044): converting a host name to ASCII did not limit the length of its labels, so
  a long, invalid name cost excessive CPU. With built-in ACME the certificate manager converts
  the server name of every TLS handshake this way, before any authentication, so anyone who
  could reach the TLS port could keep the CPU busy. **Affected** are deployments with built-in
  ACME: `TLS_HOST` set, or an https `EXTERNAL_URL` without `NO_AUTO_TLS`. **Not affected** are
  deployments behind a TLS-terminating reverse proxy, with their own certificate
  (`TLS_CERT_FILE`) or on plain HTTP — they never reach this code. Upgrading is all it takes.
  The same update closes GO-2026-7052 (CVE-2026-97047), a CPU cost in HTTP/2 trailer handling
  that is in the build but not called: the gateway's server uses the standard library's HTTP/2,
  which Go 1.27.5 fixed already. `golang.org/x/crypto` and `golang.org/x/text` move along,
  without a change to the code the gateway uses.

- **The supply chain is checked more closely.** CI scans the OS packages of every image it
  builds for known vulnerabilities that have a fix, and a weekly run scans the image of the
  latest release for both architectures (Grype). Every GitHub Action is pinned to a commit, and
  the repository refuses any other reference; CodeQL analyses the code. A release stops when
  its runtime base image is not the registry's current one. Nothing changes for deployments.

## [0.5.1] — 2026-12-09

A security release. It closes two vulnerabilities in the Go standard library that the gateway
reaches — one let anyone crash it remotely — and keeps untrusted JWTs away from go-jose v3, which
has no fixed release and through which anyone could make the gateway spend unbounded CPU or crash
it. **Most deployments have nothing to do when upgrading:** the signing key and the stored tokens
carry over, so connected clients stay connected. One config change: `RATE_LIMIT_TOKEN` now also
limits revocation and introspection — see below.

### Security

- **Built with Go 1.27.5.** The toolchain moves from 1.27.2 to 1.27.5 and closes two
  standard-library vulnerabilities the gateway reaches: an HTTP/1 server crash from a header race
  in `MaxBytesReader` (GO-2026-6859) — the gateway's own server is affected, so anyone could
  crash it remotely — and compromised intermediate certificates that `crypto/x509` did not
  distrust (GO-2026-6809), reached through every outbound TLS call: CIMD fetches, OIDC and the
  upstream. Go 1.27.4 and 1.27.5 carry further security fixes, among them `net/http`,
  `encoding/json` and `mime/multipart`. The runtime base image (distroless `static-debian13`)
  moves to a current digest. The image build now fails when the builder image carries another
  Go release than the one CI tests, so the shipped binary is always built with that release.

- **Assertion-based client authentication is refused before it is parsed.** At the token and
  revocation endpoints, a request carrying `client_assertion` or `client_assertion_type` now
  fails client authentication with `401 invalid_client`, and the assertion is never parsed. The
  gateway never offered this method, but Ory Fosite parsed the assertion before it looked up the
  client, with go-jose v3 — and anyone, without credentials, could make that parse spend
  unbounded CPU through a crafted key in the JWS header (GHSA-mgcc-cww5-fp2q) or crash the
  process through deeply nested JSON (GHSA-vvm8-gf78-28g4). go-jose v3 has no fixed release. No
  client uses this method, so working clients see no change.

- **Only tokens the gateway signed reach Fosite's token parser.** Introspection decodes a token
  once its signature segment matches a stored access token, so a forged header and payload that
  borrow the segment of a live token got as far as the same go-jose v3 parser — any holder of a
  live access token, which every connected client is, could make the gateway spend unbounded CPU
  or crash it. The gateway now checks a token's signature with golang-jwt before Fosite parses
  it and refuses anything it did not sign.

- **Revocation and introspection are rate-limited.** Both check a client's secret with bcrypt,
  and neither had a limit — while client registration is open by default — so anyone could keep
  the CPU busy with them. `RATE_LIMIT_TOKEN` (default `60/m` per IP) now also limits
  `/.idp/revoke` and `/.idp/introspect`, each endpoint in a bucket of its own, so revoking does
  not spend the budget for new tokens; `0` still switches all three off. **Config change:** a
  client that sends more than 60 revocations or introspections a minute from one address now
  gets `429`; no known client does.

- **Modules with known vulnerabilities updated, though the gateway does not call the affected
  code.** `github.com/mark3labs/mcp-go` 1.7.0 (was 1.2.1): server-side request forgery and a
  credential leak through unvalidated redirects and SSE endpoint origins (GO-2026-6911);
  `golang.org/x/net` 0.63.0 (was 0.61.0): two flaws in its HTML package (GO-2026-6866,
  GO-2026-6860); `golang.org/x/crypto` 0.60.0 (was 0.58.0): its unmaintained `openpgp` package
  (GO-2026-5932). govulncheck finds none of them reachable; they are updated so that no module
  with a known vulnerability ships. In all, the step moves 48 modules to newer versions, among
  them `golang-jwt` 5.4.0, which now rejects some malformed tokens it used to accept — the
  gateway issues none, so working clients see no change. Two indirect modules are new:
  `cenkalti/backoff/v7`, which replaces v5, and `go.opentelemetry.io/otel/sdk/trace/x`.

## [0.5.0] — 2026-10-13

A maintenance release with three hardening fixes for OIDC logins. **Most deployments have nothing
to do when upgrading** — a gateway reached under a domain name, logged into with a password or a
passkey, upgrades as it is. Read on before upgrading if one of these applies:

- **`EXTERNAL_URL` holds an IP address** — the gateway no longer starts until the host has a name.
- **You log in through OIDC** — an allow-list is now required, and its entries are read strictly.
- **You have switched the password login off** — keep a way back in while you check your passkey.

### Security

- **OIDC allow-list patterns no longer match more than they say.** `OIDC_ALLOWED_USERS_GLOB` and
  `OIDC_ALLOWED_ATTRIBUTES_GLOB` are matched by `gobwas/glob` 1.0, whose engine is a rewrite. The
  old one (0.2.3) was over-permissive in two ways, both of which could admit an identity the
  pattern does not describe:
  - **Literals on both sides of a `*` could share characters.** `admin*n@corp.example` matched
    `admin@corp.example`, and `admin*admin` matched a single `admin`.
  - **`?` and negated classes matched the empty value**, although each stands for exactly one
    character.

  Only deployments that log in through OIDC **and** use a glob allow-list are affected; OIDC is
  off by default. If you use such patterns, read the upgrade note below.

- **OIDC login now requires an allow-list.** With OIDC enabled and none of the four
  `OIDC_ALLOWED_*` settings set, **every account the provider authenticates could log in as the
  operator** — with a provider anyone can sign up to, everyone. Leaving the settings out was
  enough, and so was an empty variable (`OIDC_ALLOWED_USERS=${UNSET}`). The gateway now refuses
  to start in that state. Admitting every account remains possible, but has to be written down:
  `OIDC_ALLOWED_USERS_GLOB=*`. A provider that somehow holds no rule denies instead of admitting.

- **A misread OIDC allow-list no longer turns into "no restriction".** The four
  `OIDC_ALLOWED_*` settings used to drop whatever they could not read: an attribute rule without
  `=`, one without a value, a list that held only commas. With no rule left, the allow-list was
  empty — and an empty allow-list lets **every** account of the provider log in. A typo in the
  only rule was therefore enough to open the gateway to the whole provider. Such an entry now
  stops start-up, with a message naming the setting and the entry.

### Changed

- **Breaking, if `EXTERNAL_URL` holds an IP address: give the gateway a name before you
  upgrade.** A gateway configured as `EXTERNAL_URL=http://192.0.2.10:8080` — an IPv4 or IPv6
  address as the host — **no longer starts**. The message says so in these terms:

  ```
  EXTERNAL_URL has a host that cannot be used for passkeys: "192.0.2.10" is an IP address,
  and a passkey is bound to a domain name — set EXTERNAL_URL to a hostname, or to
  http://localhost for local use
  ```

  The cause is `go-webauthn` 0.18, which validates the passkey relying-party ID as a domain
  name; the gateway takes that ID from the `EXTERNAL_URL` host. Passkeys never worked on such a
  setup — a browser refuses an IP address for them — but the gateway used to start and the
  password login used to work. **What to do:** give the host a name (a DNS entry or a line in
  `/etc/hosts` is enough: `http://gateway.lan:8080`) and set `EXTERNAL_URL` to it. Note that
  `EXTERNAL_URL` is also the OAuth issuer: changing it means connected clients have to
  authorize again. A domain name, and `localhost`, are unaffected; a single-label host such as
  `http://gateway:8080` was already refused before.

- **Breaking, if you log in through OIDC: set an allow-list before you upgrade.** A gateway
  with `OIDC_CONFIGURATION_URL`, `OIDC_CLIENT_ID` and `OIDC_CLIENT_SECRET` set and no
  `OIDC_ALLOWED_*` rule **no longer starts**; the message names the four settings. Decide who
  should get in and set a rule — or, to keep exactly what you had, `OIDC_ALLOWED_USERS_GLOB=*`.
  Deployments without OIDC (the default) are not affected.

- **Upgrade note for OIDC glob patterns — check them before you upgrade.** Beyond the two matching
  fixes under *Security*, 1.0 differs from 0.2.3 in four more ways:
  - **A malformed pattern now stops the gateway at start-up.** An unclosed `{` (as in
    `{alice,bob`) or a trailing backslash used to be accepted and read as if it had been
    well-formed; it is now an error, and the message names the pattern. That is deliberate — a
    rule in an authorization decision should not be guessed at — but it means a typo that went
    unnoticed until now keeps the new version from starting.
  - **A non-ASCII character counts as one character.** `user?@example.com` now matches
    `userü@example.com`; before, `?` and character classes failed on anything outside ASCII. A
    pattern can therefore match values it used to miss.
  - **Empty braces no longer crash a login.** A pattern such as `a{}` made the match panic at
    login time; it now matches as if the braces were absent.
  - **An empty alternative is honoured everywhere.** `{dev,}{ops,}-lead` now matches `-lead`
    and `*{a,}` the empty value; before, the empty choice was lost when it stood next to a `*`
    or to another brace group. Again a pattern can match values it used to miss.

  Everything else in glob matching behaves as before: a pattern is matched against the whole
  value, matching is case-sensitive, and `*` has no separator — it spans every character, `@`,
  `.` and `/` included. Measured, not assumed: the two engines were run side by side over 9,512
  generated patterns and 1,555 values each, and every difference traces back to one of the six
  points named here.

- **Upgrade note for all four `OIDC_ALLOWED_*` settings.** The gateway refuses to start when
  - an entry of `OIDC_ALLOWED_ATTRIBUTES` or `OIDC_ALLOWED_ATTRIBUTES_GLOB` is not
    `/pointer=value` — no `=`, no value, or a key that does not start with `/`;
  - a setting is set but holds no entry (only commas or spaces);
  - a pattern does not parse. If that pattern contains `{` or `}`, the cause is usually the list
    syntax rather than a typo: **commas separate entries, so a comma inside a pattern is written
    `\,`** — `{alice\,bob}@example.com`. Unescaped, the pattern arrives in two halves; 0.2.3
    silently accepted each half as a pattern of its own.

  A trailing comma and stray spaces are still fine. The syntax is now documented in the README
  under *OIDC allow-lists*.

- **Built with Go 1.27, on a new runtime base image.** The toolchain moves from 1.26.9 to 1.27.2
  and the runtime image from `distroless/static-debian12` to **`distroless/static-debian13`** —
  the Debian 12 flavour is no longer updated by the distroless project, so staying on it would
  have meant a base image that stops receiving fixes. Nothing to do when upgrading: the image
  still runs as non-root uid 65532, so existing named volumes and bind mounts keep their
  ownership, and it still has no shell, package manager or interpreter.

- **Passkey replies are checked more strictly (`go-webauthn` 0.18).** Passkeys enrolled before
  the upgrade keep working — a record stored by the previous version is read unchanged. Two
  things a client can no longer get away with:
  - **An extension output nobody asked for fails the ceremony.** The gateway requests no WebAuthn
    extension; a login or enrollment reply that carries one anyway is refused. Browsers send an
    empty object, which is fine. If a password manager or security key of yours stops working
    after the upgrade, this is the first thing to suspect — the gateway logs `Passkey login
    failed` with the reason.
  - **A reply whose `id` and `rawId` disagree is refused** at enrollment; the previous version
    accepted it.

  **If you have switched the password login off:** keep a way back in for the upgrade. Switch
  the password login on before you upgrade, check that your passkey still logs you in, then
  switch it off again.

- **The stdio backend speaks MCP 2026-07-28 (`mcp-go` 1.x).** Only deployments whose upstream is a
  *command* rather than a URL are affected; the transparent backend forwards bytes and is
  unchanged. Towards the upstream the gateway now tries the stateless protocol first
  (`server/discover`) and falls back to the `initialize` handshake for an upstream that predates
  it, down to 2024-11-05. Towards clients it serves 2026-07-28 and, for clients that still perform
  the handshake, the earlier revisions back to 2025-03-26. The two sides are independent, so a
  current client reaches the tools of an older upstream.

  **One thing to expect:** an older stdio upstream that *ignores* unknown methods, instead of
  rejecting them, makes the gateway wait five seconds at start-up before it falls back. A
  well-behaved one costs nothing. What the backend speaks in each case is recorded in
  [`docs/MCP-CONFORMANCE.md`](docs/MCP-CONFORMANCE.md).

- **Dependencies refreshed.** Beyond the libraries named above, 37 modules moved to their current
  minor or patch release (OpenTelemetry 1.47, gRPC 1.84, quic-go 0.63, `x/oauth2`, `x/time` and
  others). None of them closes a known vulnerability; the scan reports zero reachable before and
  after.

## [0.4.2] — 2026-10-12

### Added

- **The settings page shows which version is running (F-030).** The footer of `/.auth/settings`
  names the build, so after an update you can confirm in the browser that the new image is
  live instead of running `--version` inside the container. It is visible only behind your
  login: `/healthz` and every other public endpoint still disclose no version, because that
  would tell an anonymous caller which advisories apply. No schema or config change.

## [0.4.1] — 2026-10-12

### Security

- **Built with Go 1.26.9 (was 1.26.7).** The 0.4.0 image carries 11 standard-library advisories
  reachable from the gateway, fixed in 1.26.9: `net/http` over HTTP/1 and HTTP/2, on the server
  and on the transport to the upstream (GO-2026-6617, -6613, -6612, -6611, -6610, -6605, -6603),
  `net/textproto` (GO-2026-6608), `crypto/tls` (GO-2026-6607) and `html/template`, which renders
  the login and consent pages (GO-2026-6600, -6599). **Upgrade recommended.** No schema or config
  change.
- **`golang.org/x/net` 0.61.0** (was 0.58.0): five reachable HTTP/2 advisories (GO-2026-6603,
  -6610, -6611, -6612, -6617).
- **`google.golang.org/grpc` 1.83.2** (was 1.83.1): GO-2026-6443. Not reachable — the gateway runs
  no gRPC server — but bumped so the alert closes.
- **The weekly vulnerability scan now covers the toolchain that is shipped.** It had been checking
  the standard library of the latest Go release instead of the pinned one, which is how the
  advisories above went unreported.

## [0.4.0] — 2026-08-24

### Added

- **Name a connection when you authorize it (F-025).** The consent page now offers an optional
  name for the connection, prefilled with the `client_name` the client declares about itself. What
  you type identifies that connection in the client list and appears in the `token_issued` and
  `revoked` auth events, so the log reads in your words instead of in client ids.

  The name is stored with the authorization itself, not in a list of its own — so it is deleted
  when you revoke, and re-authorizing asks again. **No schema change**, and no client can set it:
  the value rides the session the gateway builds server-side.

  This also closes a requirement the gateway's own `SPEC.md` §1.5 had carried unmet since it was
  written: consent had to show the client's declared name, and both registration mechanisms parsed
  that name and threw it away. It is shown as prefill, while the verified client id, redirect URI
  and scopes remain the identity the page is judged on.

- **Operator view of connected clients, with a kill switch (F-024).** `/.auth/settings` now lists
  every client that holds access — its authorizations, token-record counts, redirect hosts and
  activity times — and revokes it: one client, one authorization, or everything at once behind a
  confirmation. This closes a gap `/.idp/revoke` cannot: RFC 7009 is client-authenticated, so it
  lets a client drop its *own* token and never lets you drop someone else's. Before this, taking
  access away meant stopping the gateway and editing its data store by hand.

  **A revoke takes effect on the client's next request**, not after the access token's remaining
  lifetime, because access is decided by the token record still existing (SPEC §2.4). Verified
  live: a client whose access was revoked was refused **44 seconds later**, with
  `ACCESS_TOKEN_TTL` at one hour.

  Two properties worth knowing before you use it. **Entries are per client and per authorization,
  never per device** — every device signed into the same client shares one client id, and token
  records carry no IP or user agent, so "log out my old phone" is not expressible. And **a revoke
  bans nobody**: a client identified by a metadata document (CIMD) keeps no server-side
  registration, so revoking destroys its tokens and it may authorize again — which requires your
  login. The operator's own account, passkeys and session are never touched, including by "revoke
  everything".

  New: `POST /.auth/settings/clients/revoke`, `.../clients/grants/revoke`,
  `.../clients/revoke-all` (session-gated, CSRF-checked). Every revoke emits the `revoked` auth
  event with actor, scope and record count, so an operator kill is distinguishable in the log from
  the client-initiated ones. **No schema change** — the listing aggregates existing token records,
  so a store from an earlier version needs no migration.

### Changed

- **Documentation restructured (F-026, F-027) — no behaviour change.** `REQUIREMENTS.md` is gone:
  its FR/GR/SR requirement register now lives in [`SPEC.md`](SPEC.md) §5, with every identifier
  unchanged. `SPEC.md` lost the implementation history it had accumulated (15 "Delta" paragraphs,
  108 lines naming internal task numbers) and reads as a contract throughout; its option tables in
  §3 were a duplicate of the README configuration reference and now state only what is normative.

  The MCP conformance record moved out of `SPEC.md` §4 into
  [`docs/MCP-CONFORMANCE.md`](docs/MCP-CONFORMANCE.md) — it is a verification result, not a
  contract. A short §4 stays behind and points there, so existing references keep working.

  `README.md` now separates the **rules** (`SPEC.md`, `CODING-STANDARDS.md`, `THREAT-MODEL.md`)
  from the **records**, and names `CODING-STANDARDS.md` and `CONTRIBUTING.md`, which its index had
  omitted.

- **Internal restructuring, no behaviour change (F-022, F-028).** Six files were past the
  project's 500-line limit, the largest at 1035; none is now. `pkg/mcp-proxy/main.go` went from
  949 lines to 312 and its `Run` from 645 to 27, split into configuration, dependencies, wiring
  and server lifecycle. The end-to-end suite no longer assembles a second gateway of its own — it
  drives the binary's startup path, so it now covers the session cookie's encryption, `HttpOnly`
  and `SameSite` (SPEC §1.12), which the parallel construction had silently stopped matching. A
  diff between this tag and the last shows a large amount of moved code for that reason;
  the moves were verified by comparing declaration sets and test sets rather than by review alone.

- **A reference guard runs in CI.** `docs_refs_test.go` resolves every `SPEC §…` /
  `CODING-STANDARDS §…` pointer, every FR/GR/SR identifier and every relative documentation link
  in the repository, so a renamed section or a deleted document fails the build instead of leaving
  dead references behind. No new dependency.

### Removed

- `REQUIREMENTS.md` (dissolved into `SPEC.md` §5, see above) and `docs/README.md` (an unwritten
  stub whose three planned pages have long existed as README sections). If you linked to either,
  link to [`SPEC.md`](SPEC.md) or [`README.md`](README.md) instead.

## [0.3.0] — 2026-08-22

### Added

- **`Origin` validation (SR-9).** A request whose `Origin` header names anything other than the
  `EXTERNAL_URL` origin is now answered `403`, which is what stops a page loaded elsewhere from
  driving the gateway through a victim's browser (DNS rebinding). The Streamable HTTP transport has
  required this since protocol version **2025-03-26**; the gateway never implemented it, and the
  F-006b audit missed it. Recorded as an unmet MUST in `SPEC.md` §4.2 since v0.2.0 — now satisfied.

  A request **without** an `Origin` header passes, deliberately and as the specification intends:
  server-side MCP clients send none, so treating absence as a violation would reject every real
  client. `Origin: null` — sandboxed iframes, `file://`, some redirect chains — counts as present
  and invalid. Comparison is on scheme, host and port, with the host lower-cased and default ports
  elided. `GET /healthz` is registered ahead of the check and stays reachable regardless.

  New `ORIGIN_CHECK_ENABLED` (default `true`) turns it off for deployments it breaks; the disabled
  state is logged at startup.

### Documentation

- **`DCR_ENABLED` re-confirmed as `true` by default**, and the README now says when *you* might
  want to change that. Dynamic Client Registration was reconsidered once clients actually started
  choosing CIMD: turning it off shrinks the public surface by one open endpoint and suits a
  deployment that serves only CIMD-capable clients. It stays on by default because it is the
  documented rescue when a client's metadata document cannot be fetched — and because disabling
  both mechanisms makes the gateway refuse to start, a `false` default would turn that rescue into
  an outage. New README section "Should you turn DCR off?"; the decision was recorded beside the
  original one in the decision list of the then-separate `REQUIREMENTS.md` (dissolved in F-026;
  the rationale lives in `features/F-019-evaluate-whether-dcr-can-be-switched-off.md`).
- `SPEC.md` §4 now records **no unmet requirement**: the `Origin` row that carried a ✘ since v0.2.0
  reads satisfied.

### Changed

- Dependencies: `jaeger-idl` 0.11.1. CI actions: `actions/setup-go` v7 and
  `softprops/action-gh-release` v3 — the latter is the step that publishes this release, so it runs
  here for the first time.

### Upgrade notes

- **Check that `EXTERNAL_URL` matches what your browser address bar shows before upgrading.**
  Browsers send `Origin` on same-origin POSTs too, so the operator login and consent POSTs on
  `/.auth/*` now carry it. If you reach the gateway under a second hostname, by IP, or on a
  different port, those POSTs are refused with `403` and you cannot log in. Every rejection is
  logged at WARN with the offending *and* the expected origin, so the cause is one log line;
  `ORIGIN_CHECK_ENABLED=false` is the rescue. MCP clients are unaffected — they send no `Origin`.

## [0.2.1] — 2026-08-21

Hotfix for a defect that v0.2.0 made reachable: with CIMD finally advertised, real clients chose
it — and the gateway then refused them.

### Fixed

- **CIMD client documents are no longer rejected for declaring a grant type this server does not
  offer.** A Client ID Metadata Document is published once and presented to *every* authorization
  server, so it names the union of the client's abilities: Claude's lists
  `urn:ietf:params:oauth:grant-type:jwt-bearer` beside `authorization_code` and `refresh_token`.
  The gateway validated that list against its own supported set and rejected the whole client
  (`invalid CIMD client ID: unsupported grant_type …`), so the authorization request failed with
  `invalid_client` and the connector could not complete. Declared `grant_types` and
  `response_types` are now **narrowed** to what this server supports; a document leaving nothing
  supported is still rejected. Narrowing is fail-closed — a client only ever ends up with a subset
  of what it asked for. **DCR stays strict**, because a registration request is addressed to this
  server alone.

  The gap was latent until v0.2.0: before F-015 the metadata never advertised CIMD, so clients
  used the deprecated DCR path and never exercised this code with a real document.

### Known limitations

- **Fetching a CIMD document can fail from datacenter IPs.** `https://claude.ai/oauth/mcp-oauth-client-metadata`
  is reported to answer server-side fetches from datacenter ranges with a Cloudflare challenge
  (HTTP 403) rather than the document
  ([anthropics/claude-ai-mcp#650](https://github.com/anthropics/claude-ai-mcp/issues/650)). Nothing
  a server-side OAuth implementation can solve. Deployments affected by it can set
  `CIMD_ENABLED=false` to fall back to DCR.

## [0.2.0] — 2026-08-21

Closes the standing MCP-spec watch item and ships the fixes for two real connection problems.
Minor rather than patch: F-015, F-016 and the `PROXY_HEADERS` change below each alter behaviour
rather than only repairing a defect.

### Added

- **Loopback redirect URIs now match port-agnostically for the `localhost` hostname**, not only
  for the IP literals `127.0.0.1`/`[::1]`. RFC 8252 §7.3 requires an authorization server to
  accept any port on a loopback redirect, because a native client gets its port from the OS per
  session; §8.3 discourages the hostname form, but native clients use it — so a client
  registering `http://localhost/callback` and redirecting to `http://localhost:54321/callback`
  was rejected while the `127.0.0.1` form of the same request succeeded. Scheme, host, path and
  query must still match exactly, and the tolerance covers `localhost` alone, not `*.localhost`.
- **The consent page warns when a client's redirect URIs are all loopback addresses** — the
  application runs on the operator's own device, and any local program could have claimed that
  port. Recommended by the MCP authorization spec.
- **The AS metadata now advertises `client_id_metadata_document_supported`** (SPEC §1.2), driven
  by whether a CIMD resolver is configured. §1.3 has declared CIMD the primary
  client-identification mechanism since F-005c, but the metadata never announced it — and
  clients select CIMD only when the metadata advertises it *and* offers `none` in
  `token_endpoint_auth_methods_supported`. Without the flag, every client fell back to the
  deprecated DCR path, which registers a fresh client per connection and eventually meets
  `DCR_MAX_CLIENTS`. Served on the OIDC discovery mirror alike.

### Security

- **Client-supplied copies of configured `PROXY_HEADERS` are now dropped before the gateway
  injects its own value.** Previously each configured header was appended without deleting an
  inbound copy first — and because appended values keep their order, a client sending the same
  header name landed *in front of* the injected one, where an upstream reading the first value
  would find the client's instead of the configured upstream credential. Only `Authorization`
  was special-cased. Always reachable in principle; the 2026-07-28 transport makes it routine by
  mirroring tool parameters into client-set `Mcp-Param-*` headers, so the gap moved from
  theoretical to something ordinary traffic walks past. `HEADER_MAPPING` was never affected.
- **Go toolchain raised to 1.26.7** — in `go.mod` and in the digest-pinned builder image alike —
  clearing six standard-library advisories reachable from our code: `html/template`
  (GO-2026-6091, login/consent rendering), `crypto/tls` (GO-2026-6090), `net/http`
  (GO-2026-6089), `net/url` (GO-2026-6218, redirect following on the proxy path),
  `encoding/asn1` (GO-2026-5972, signing-key parsing), and `x/net/idna` via `net/http`
  (GO-2026-5026).
- **Vulnerable indirect modules bumped:** `golang.org/x/text` 0.37.0 → 0.41.0 (GO-2026-5970,
  infinite loop on invalid input) and `google.golang.org/grpc` 1.80.0 → 1.83.1 (GO-2026-6061);
  `golang.org/x/crypto` moves 0.52.0 → 0.55.0 in the same step. `govulncheck` reports **zero
  reachable vulnerabilities** afterwards.
- **Dependabot now covers indirect Go modules** (`allow: dependency-type: all`), grouped into a
  single weekly PR. Version updates previously tracked only dependencies declared explicitly in
  `go.mod` — which is why both module advisories above went unnoticed until the weekly
  `govulncheck` run started failing on 2026-07-27.

### Changed

- **Verified against the final MCP authorization spec 2026-07-28**, closing the watch item that
  had stood since the release candidate. The authorization surface needed no change — all six
  authorization SEPs remain satisfied and CIMD-first with a DCR fallback still matches the spec,
  which now formally deprecates DCR. Conformance is recorded requirement by requirement in
  **`SPEC.md` §4**, including what belongs to the upstream and what does not apply.
- **`mark3labs/mcp-go` 0.50 → 0.58**, which required migrating the stdio backend's logging to
  `log/slog` (the library dropped its own logger interface). Adds `go.uber.org/zap/exp` for the
  bridge; it pulls in no new transitive dependency.

### Known limitations

- **`Origin` is not validated.** The Streamable HTTP transport has required this since protocol
  2025-03-26 and the gateway never implemented it. Mitigated but not closed: `/mcp` is
  bearer-protected and the operator surface carries CSRF tokens plus `SameSite=Lax`, so a
  **loopback deployment** is the exposed case. See `SPEC.md` §4.2.
- **The stdio backend speaks protocol 2025-11-25**, because `mcp-go`'s stable line does; only its
  v1.0.0 pre-release implements 2026-07-28. The transparent backend, the documented primary mode,
  is unaffected.

### Upgrade notes

- **Check `PROXY_HEADERS` before upgrading.** If any deployment relies on *clients* supplying a
  header whose name is also listed in `PROXY_HEADERS`, that client value is now dropped rather
  than forwarded alongside the configured one. Intended setups — where the gateway injects an
  upstream credential the client never sees — are unaffected and get stricter.
- **No schema or config migration.** No env var changed name, meaning or default.

## [0.1.1] — 2026-07-09

Security-hardening patch: the low-severity follow-ups from the F-006b adversarial audit
(none a vulnerability on their own — defence-in-depth, fail-fast, and hygiene). Delivered as
F-012a–d; see `features/F-012-audit-low-severity-follow-ups-from-f.md` for the per-finding
rationale.

### Added

- **Per-session anti-CSRF token** on every state-changing operator POST (login, consent, both
  settings POSTs, and all WebAuthn ceremonies): a 32-byte `crypto/rand` token in the signed
  session, checked in constant time — defence-in-depth on top of `SameSite=Lax`.

### Changed

- **PKCE is now enforced for _every_ client**, including confidential DCR clients (previously
  public/CIMD clients only) — closes the SPEC §1.5 delta; metadata already advertised S256-only.
- **Passkey login is now discoverable** (`BeginDiscoverableLogin`, empty allow-list), so the
  public `login/begin` response no longer enumerates the operator's credential IDs to anonymous
  callers; new passkey registrations require a **resident** key.
- **Operator session cookie is signed _and_ encrypted** with HKDF-derived auth+AES-256 subkeys,
  separate from the Fosite token secret (which is unchanged).
- **DCR registration cap is enforced atomically** inside the write transaction (no
  count-then-insert TOCTOU); an over-cap registration returns `503 temporarily_unavailable`.
- **Startup fails fast** on malformed boolean env vars and on RSA signing keys smaller than
  **2048 bits** (`JWT_PRIVATE_KEY`, adopted legacy keys, and manifest keys alike).
- Login-flow uniformity/robustness: an empty password takes the same bcrypt path and
  byte-identical error as a wrong one; the multi-hash bcrypt comparison runs in constant time
  (no early break); logout clears the whole session and expires the cookie; the stored
  post-login redirect target is validated same-origin.
- SQLite backend opens with `SetMaxOpenConns(1)` and `busy_timeout`/WAL/`synchronous=NORMAL`/
  `foreign_keys=ON` pragmas (serialised writes, fewer "database is locked" errors).

### Security

- Proxy JWT verification now requires `exp` to be present (`WithExpirationRequired`).
- Redirect-following on the proxy path caps buffered bodies at 4 MiB (larger bodies stream;
  a redirect is passed through untouched).
- CIMD documents are held to the same grant/response-type whitelist as DCR registrations.

### Upgrade notes

- **One-time operator re-login.** The session-cookie format changed (now encrypted); existing
  operator sessions are invalidated once. Issued access/refresh tokens are **unaffected** (Fosite
  keeps the raw secret).
- **Startup is now stricter.** Fix any malformed boolean env vars and replace RSA signing keys
  below 2048 bits **before** upgrading, or the gateway will refuse to start.
- **Passkeys must be resident (discoverable).** Passkeys stored in a synced keychain
  (e.g. iCloud Keychain) are resident and keep working. A **non-resident** passkey enrolled
  before v0.1.1 can no longer complete login; rescue by deleting the passkey records in
  `DATA_PATH`, which re-activates the password fallback (SPEC §1.12 lockout-rescue), then
  re-enrol.

## [0.1.0] — 2026-07-08

Initial public release. `mcp-oauth-gateway` is a hard fork of
[`sigbit/mcp-auth-proxy`](https://github.com/sigbit/mcp-auth-proxy) (see [`FORK.md`](FORK.md));
everything below is relative to that base.

### Added

- **CIMD client identification** (MCP spec 2025-11-25, primary mechanism) with dial-time
  SSRF guards, size/time limits and caching; DCR kept as the deprecated fallback with
  TTL/cap/validation and a `DCR_ENABLED` switch.
- **Complete discovery/401 surface:** RFC 9728 PRM, full RFC 8414 AS metadata,
  `WWW-Authenticate` challenge, RFC 9207 `iss`, optional OIDC-discovery mirror.
- **Token binding & lifecycle:** RFC 8707 `resource`→`aud` binding, `jti`/`client_id`/`scope`
  claims, revocation endpoint (RFC 7009) with a fail-closed proxy-side revocation check,
  configurable TTLs, storage sweeper.
- **Key management:** key directory with atomic manifest, RS256/ES256, automatic interval
  rotation with a retiring window (outstanding tokens stay verifiable), multi-key JWKS,
  manual `rotate-key` ops command.
- **Passkey/WebAuthn operator login** with a session-gated settings page; the password
  fallback can be disabled (env hash stays as break-glass rescue).
- **Abuse protection:** per-IP rate limits on register/token/login/authorize, account
  lockout, structured auth events (`login_ok`, `login_fail`, `token_issued`, `register`,
  `rate_limited`, `revoked`).
- **Consent screen** showing the requesting client's identity and scopes.
- **Packaging:** digest-pinned non-root distroless image with a built-in healthcheck
  (`healthcheck` subcommand), multi-arch (amd64/arm64) GHCR releases, `.env.example`,
  health-gated Compose example, `setup.sh` quickstart.

### Changed (relative to the forked base)

- Rebranded to `mcp-oauth-gateway`; bundled Google/GitHub login providers removed (generic
  OIDC stays, off by default).
- Hardened against the findings of an adversarial security audit (0 critical / 1 high /
  9 medium — all fixed; see F-006b/F-007a/F-007b in
  `features/F-006-verify-against-claude-security-review.md` and
  `features/F-007-release-hygiene.md`): consent client
  identity, CIMD SSRF denylist, fail-closed `/revoke`, `X-Forwarded-*` spoof protection,
  CIMD cache bound + authorize rate limit, lockout re-arm DoS, no internal-error disclosure,
  bare-IP `TRUSTED_PROXIES` normalisation, http-issuer startup warning, TLS-aware cookie
  `Secure` flag, Slowloris `ReadHeaderTimeout`, `0700` data dir.
- Container image runs as non-root **without interpreters** — stdio upstreams that need
  `npx`/`uvx` now run as a separate service or custom image.
- Image default ports are non-privileged: `LISTEN=:8080`, `TLS_LISTEN=:8443` (publish host
  80/443 onto them).

### Security

- Release-gate `govulncheck` run: bumped `golang.org/x/net` to v0.55.0 (GO-2026-5026),
  `quic-go` to v0.59.1 (GO-2026-5676) and the Go toolchain to 1.26.5 (GO-2026-5856) — all
  three were reachable; zero reachable vulnerabilities at release.
- Verified against the MCP **2026-07-28 specification release candidate**: all six
  authorization-hardening SEPs are satisfied (RFC 9207 `iss` supplied on success+error;
  DCR accepts native/localhost redirect URIs per RFC 8252 and tolerates `application_type`;
  refresh tokens issued independent of an `offline_access` scope; issuer-bound tokens;
  no-path issuer makes the `.well-known` suffix forms equivalent). Re-check planned when
  the final spec publishes on 2026-07-28.

### Upgrade notes

- **No compatibility with `sigbit/mcp-auth-proxy` data directories** (hard fork; the
  storage namespace changed). Start with a fresh `DATA_PATH`.
- First start generates signing keys and the HMAC secret into `DATA_PATH`; a pre-F-005d
  single `private_key.pem` is adopted automatically (kid preserved).
