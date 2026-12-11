---
id: F-045
title: Limit the proxied paths to a configured allowlist
type: feature
status: DONE
size: L
created: 2026-12-11
done: 2026-12-11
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
  `/mcp/tenant-a/../../v1/admin/delete` and its percent-encoded form pass and reach the upstream
  unchanged (shown with a standard-library reproduction of the forwarding path) — an upstream that
  resolves dot segments would then serve a path outside the allowlist. Paths with dot segments,
  raw or encoded, are refused, and the path forwarded is the one that was checked.
- Credit the contributor in the commit and the changelog; close #31 with thanks and a pointer to
  the commit (operator's go).

**Dependencies:** none.

**Still to analyse:** whether the dot-segment hardening covers the whole proxy surface or only
the allowlist; `404` (like the reserved namespaces, as proposed) or `403`; how the contributor is
credited (`Co-authored-by` with the address of their commits, or the changelog alone); the
setting's name (`PROXY_ALLOWED_PATHS`, as proposed). Settled in the specification (Decisions,
2026-12-11).

## Specification

### Rules and examples

- **R1 — The allowlist limits the proxied paths.** With `PROXY_ALLOWED_PATHS` set, a path is
  forwarded only when it equals an entry or lies below it, on a segment boundary.
  Entry `/mcp`: `/mcp`, `/mcp/`, `/mcp/messages` pass; `/mcpx`, `/v1/admin/delete`, `/`, `/MCP`
  do not. Entry `/mcp/tenant-a`: `/mcp/tenant-a/x` passes; `/mcp/tenant-b`, `/mcp` do not.
- **R2 — Dot segments are refused everywhere.** On the whole proxy surface, with or without an
  allowlist, a path is refused when a segment of its decoded form is `.` or `..`; segments are
  split at `/` and at `\`, and a segment is read up to its first `;`.
  Refused: `/mcp/../admin`, `/mcp/%2e%2e/admin`, `/mcp/.%2e/admin`, `/mcp/./x`,
  `/mcp/..;/admin`, `/mcp\..\admin`, `/x/../.idp/register`.
  Not refused for this reason: `/mcp/..hidden`, `/mcp/file.json`, `/mcp/.config`, `/mcp/...`.
- **R3 — Encoded separators are refused everywhere.** A path whose raw form carries `%2F` or
  `%5C` (any case) is refused: the gateway checks the decoded path, but forwards the raw one,
  and an upstream that does not decode them would read other segments than the ones checked.
  Refused: `/mcp%2F..%2Fadmin`, `/mcp%2Fmessages`, `/mcp%5cx`. Not refused: `/mcp/a%20b`.
- **R4 — Checks run before the token, in a fixed order:** dot segments and encoded separators
  (`400`), reserved namespaces (`404`), allowlist (`404`), then the bearer token (§1.11.1).
  Nothing refused by R1–R3 reaches the upstream.
- **R5 — A wrong allowlist stops the start.** Each entry starts with `/`; trailing slashes and
  surrounding spaces are dropped; `/` alone, an entry with a `.` or `..` segment, an entry
  containing `%`, `?` or `#`, and an entry that is or lies inside a reserved namespace
  (`/.idp`, `/.auth`, `/.well-known`) are refused; so is a setting that is set but holds no
  entry. The error names `PROXY_ALLOWED_PATHS` and the entry.

### Acceptance criteria

- [x] AC-1 — Given `PROXY_ALLOWED_PATHS=/mcp` and a valid token, when a client requests `/mcp`,
  `/mcp/` or `/mcp/messages`, then the request reaches the upstream with its path unchanged;
  when it requests `/mcpx`, `/v1/admin/delete` or `/`, then the gateway answers `404`
  `not_found` and the upstream receives nothing. — proof:
  `TestProxyRouter_AllowlistLimitsForwardedPaths`, `TestE2EAllowlistLimitsUpstream`
- [x] AC-2 — Given `PROXY_ALLOWED_PATHS=/mcp`, when a request outside the list carries no
  token or an invalid one, then the answer is `404` all the same; when a request inside the
  list carries no token, then the answer is the `401` challenge of SPEC §1.11.2. — proof:
  `TestProxyRouter_AllowlistLimitsForwardedPaths` (valid, invalid and no token outside; 401
  challenge inside)
- [x] AC-3 — Given `PROXY_ALLOWED_PATHS` unset or empty, when a client with a valid token
  requests a path outside the reserved namespaces and free of R2/R3 patterns, then it is
  forwarded exactly as before this feature. — proof:
  `TestProxyRouter_ForwardsOrdinaryPathsUnchanged`, `TestNewRootCommand_ProxyAllowedPaths`
  (unset, empty)
- [x] AC-4 — Given any configuration, with or without allowlist, when the request path matches
  R2 or R3 (every "refused" example above), then the gateway answers `400` with
  `{"error":"invalid_request"}` (RFC 6750 §3.1), with or without a token, and the upstream
  receives nothing; the "not refused" examples are not answered `400`. — proof:
  `TestProxyRouter_RefusesAmbiguousPaths` (with and without allowlist), counter-examples in
  `TestProxyRouter_ForwardsOrdinaryPathsUnchanged` and
  `TestProxyRouter_AllowlistLimitsForwardedPaths`, `TestE2EAmbiguousPathsNeverReachUpstream`,
  `TestE2EAllowlistLimitsUpstream`
- [x] AC-5 — Given an allowlist that breaks R5 (`mcp`, `/`, `//`, `/mcp/../x`, `/mcp%2F`,
  `/mcp?x`, `/.idp`, `/.well-known/x`, `,`), when the gateway starts, then it refuses to start
  with an error naming `PROXY_ALLOWED_PATHS`; given `/mcp/, /sse`, then it starts and uses
  `/mcp` and `/sse`. — proof: `TestNewProxyRouter_ValidatesAllowedPaths`,
  `TestNewRootCommand_RejectsEmptyProxyAllowedPaths`, `TestE2EAllowlistRefusedAtStart`
- [x] AC-6 — Given `PROXY_ALLOWED_PATHS` or the flag `--proxy-allowed-paths`, when the gateway
  starts, then the value reaches the proxy, the flag winning over the variable (SPEC §3). —
  proof: `TestNewRootCommand_ProxyAllowedPaths`, `TestRun_PassesProxyAllowedPathsToProxyRouter`
- [x] AC-7 — Given the change, when SPEC (§0, §1.11, §3.1, SR-7), README (upstream section and
  configuration reference), `.env.example`, `THREAT-MODEL.md` and `CHANGELOG.md` are read,
  then they describe R1–R5 and the new `400`; the changelog calls out the behaviour change for
  existing deployments and credits pull request #31 without naming the contributor. — proof:
  independent review in `/step-done` of F-045a and F-045b; `just check`
- [x] AC-8 — Given the release, when it is published, then it is an immutable GitHub release
  with the multi-arch image on GHCR, the operator's instance runs it pinned by digest, and a
  live probe answers a dot-segment request with `400` (and, with an allowlist set there, a
  path outside it with `404`). — proof: release workflow green; `gh release verify v0.6.0`
  passes, `immutable: true`; GHCR `0.6.0`/`0.6` for linux/amd64 and linux/arm64; the
  operator's instance runs `0.6.0` pinned by digest; live probes: dot-segment and encoded paths
  `400`, `/v1/admin` `404` with `PROXY_ALLOWED_PATHS=/mcp`

### Edge cases

- EC-1 — Query string with dots (`/mcp?next=/../admin`) → only the path is checked; forwarded.
- EC-2 — Empty segments: `/mcp//x` with entry `/mcp` → forwarded; `//mcp` → `404`.
- EC-3 — `/healthz` and the PRM document with an allowlist set → unchanged `200`; they are
  routes of their own and never reach the proxy check.
- EC-4 — Upstream target with a path of its own (`http://upstream:3000/base`) → the allowlist
  is matched against the inbound path, before it is joined onto the target.
- EC-5 — `HTTP_STREAMING_ONLY` with GET-SSE → outside the list `404` first; inside it `405`
  after the token check, as today.
- EC-6 — Duplicate entries → accepted, no effect.
- EC-7 — Existing deployment upgraded without the setting → no config change; requests matching
  R2/R3 are now `400` instead of forwarded (called out in the changelog).
- EC-8 — Unencoded backslash (`/mcp\..\admin`) → `400` like its encoded form.

### Non-goals

- Rewriting or normalising paths: the gateway refuses, it never forwards a path other than the
  one it received.
- Patterns or wildcards in the allowlist, and rules per method, client or scope.
- Upstreams that decode a path twice (`%252e%252e`): their bug, not the gateway's.
- A restrictive default: unset still forwards every non-reserved path (goal of the intake).
- A separate audit event: the access log already records path and status of refused requests.

### Tests

Unit tests in `pkg/proxy` (table-driven, an upstream recorder that must stay empty for every
refused request), a wiring test in `pkg/mcp-proxy`, and an end-to-end test through the real
transparent backend; every new assertion gets a red probe in a scratchpad copy.

- AC-1 → `pkg/proxy` table test: allowed paths reach the recorder unchanged, others `404`.
- AC-2 → the same test without and with an invalid token: `404` outside, `401` inside.
- AC-3 → `pkg/proxy` test without allowlist: arbitrary non-reserved paths still forwarded.
- AC-4 → `pkg/proxy` table test over every R2/R3 example and counter-example, with and without
  allowlist and token; plus an end-to-end test sending the raw requests through the transparent
  backend to an `httptest` upstream that must receive nothing.
- AC-5 → `NewProxyRouter` (or config) table test over the invalid and the normalised entries;
  the error text names the setting.
- AC-6 → `pkg/mcp-proxy` wiring test (as in the pull request) and a `main` test for flag and
  variable.
- AC-7 → review against R1–R5 in `/step-done`; `just check`.
- AC-8 → manual: release workflow green, `docker buildx imagetools inspect` digest pinned on
  the host, live probe with `curl --path-as-is` against the instance.

### Embedding

- **Code:** `pkg/proxy/proxy.go` (checks, config field), `pkg/mcp-proxy/main.go` and
  `router.go` (wiring), `main.go` (flag and variable). `handleProxy` already runs to about 105
  lines, over the limit of CODING-STANDARDS §3; the new checks and the existing header
  injection move into functions of their own in the same step.
- **SPEC:** §0 (public list, endpoint overview row 1.11), §1.11 (heading, path rules R1–R4),
  §3.1 (R5), SR-7 (how it is enforced and that unset forwards everything).
- **Docs:** README (upstream section, configuration reference), `.env.example`,
  `THREAT-MODEL.md` (elevation row), `CHANGELOG.md`; release and deployment follow
  `CONTRIBUTING.md` ("Releases") and the digest routine of the operator notes.
- **Silently assumed:** no real MCP client sends dot segments or encoded slashes — HTTP
  clients remove dot segments before sending (RFC 3986 §5.2.4), and MCP paths carry no
  encoded slash; the changelog names the change so an operator can object.
- **Pull request #31:** stays open until this feature is built, then is closed with thanks and
  a pointer to the commit, on the operator's word.
- No new dependency, no new endpoint, no ADR (the rules live in SPEC). No follow-up feature.

### Decisions

- 2026-12-11 — Dot segments are refused on the whole proxy surface, not only with an
  allowlist: the reserved-namespace check has the same gap (`/x/../.idp/register` passes it and
  reaches the upstream).
- 2026-12-11 — Refuse rather than normalise: the forwarded path stays the one that was
  checked, and no conforming client sends dot segments.
- 2026-12-11 — `404` outside the allowlist, like the reserved namespaces; `403` would claim a
  decision about a caller the gateway has not identified yet. `400 invalid_request` for dot
  segments and encoded separators (RFC 6750 §3.1), so the access log shows tampering.
- 2026-12-11 — Dot segments include the `\` separator and `;` path parameters, which Java
  servlet containers and Windows servers read as `/` and `..`.
- 2026-12-11 — Encoded separators (`%2F`, `%5C`) are refused as well (R3), so decoded and
  forwarded path have the same segments.
- 2026-12-11 — Setting name `PROXY_ALLOWED_PATHS` / `--proxy-allowed-paths`, as proposed in
  the pull request; it sits with `PROXY_HEADERS` and `PROXY_BEARER_TOKEN`.
- 2026-12-11 — Credit: the code commit carries a `Co-authored-by` trailer with the
  contributor's GitHub noreply address; the changelog credits pull request #31 without a name.
- 2026-12-11 — Release and deployment of the operator's instance belong to this feature,
  as with F-044.

## Plan

**Size:** L — the effort alone is M (about 11 files, about 400 lines) and the open questions are
settled, but the change sits on the auth boundary: new checks run in front of the token
validation of the proxy surface, and the dot-segment rule changes behaviour for every
deployment.

**Approach:** One path guard at the top of `handleProxy` runs R2/R3, the reserved namespaces
and the allowlist in the order of R4; the token check follows unchanged. `handleProxy` is split
on the way — path guard, token validation, header injection — so that no function stays over the
limit of CODING-STANDARDS §3. The allowlist takes the design and the parts of pull request #31
that fit (`isPathAllowed` with segment matching, the normalisation of the entries, the config
field and its wiring, the shape of its tests), written on `main` from `gh pr diff 31` — the pull
request's branch is never fetched. The entries are validated where the reserved namespaces are
known, in `pkg/proxy`, and the error names the setting; "set but holds no entry" uses the
existing allow-list parser of the OIDC settings. Rejected: normalising the path (`path.Clean`,
gin's `RedirectFixedPath`) and forwarding the cleaned form — the upstream would receive a path
other than the one the client sent, `RawPath` would have to be rebuilt by hand, and gin's
option only covers registered routes, not the proxy's catch-all. Rejected as well: merging the
pull request and hardening afterwards — it carries an executable binary, predates 0.5.0 and never
ran CI.

No new dependency, framework or tool (detection skipped). New configuration:
`PROXY_ALLOWED_PATHS` / `--proxy-allowed-paths`. No new endpoint; the proxy surface gains the
answer `400 invalid_request`.

### F-045a — Refuse dot segments and encoded separators on the proxy surface

The path guard with R2 and R3 in front of the existing reserved-namespace check (R4 without the
allowlist yet), and the split of `handleProxy`. Unit tests over every example and
counter-example of R2/R3, a no-change test for ordinary paths, and an end-to-end test through
the transparent backend whose `httptest` upstream must receive nothing. SPEC §0 and §1.11 state
the rule, the changelog records it as a security change with the behaviour change for existing
deployments. Fulfils AC-3, AC-4 (without allowlist), part of AC-7; EC-1, EC-2, EC-3, EC-7,
EC-8.

### F-045b — Add the PROXY_ALLOWED_PATHS allowlist

The allowlist (R1), its place in the guard (R4) and the startup validation (R5); the field in
`proxy.Config` and `mcp-proxy.Config`, the flag and variable in `main.go`, the wiring in
`router.go`. Tests: allowlist matching with and without token, the startup table, the wiring
test, flag over variable, and AC-4 again with an allowlist set. Docs: SPEC §0, §1.11, §3.1 and
SR-7, README (upstream section, configuration reference), `.env.example`, `THREAT-MODEL.md`,
changelog entry crediting pull request #31. The commit carries the `Co-authored-by` trailer of
the contributor. Afterwards, on the operator's word: close #31 with thanks and a pointer to the
commit. Fulfils AC-1, AC-2, AC-4 (with allowlist), AC-5, AC-6, the rest of AC-7; EC-4, EC-5,
EC-6.

### F-045c — Release and deploy

The release (version by `CONTRIBUTING.md`, expected 0.6.0) through the release workflow, then
the operator's instance on the new image pinned by digest, following the routine of the
operator notes; whether the instance sets `PROXY_ALLOWED_PATHS`, and to what, is decided in
this step. Live probes with `curl --path-as-is`: a dot-segment request answers `400`, and with an
allowlist set a path outside it answers `404`. The release commit is made and pushed before
`/step-done`, on the operator's word; every outward step is asked for on its own. Fulfils AC-8.

## History

### F-045a — done 2026-12-11

**Implemented:** A path guard now runs first on the proxy surface (`pkg/proxy/path.go`): a `.`
or `..` segment in the decoded path — `\` read as a separator, a segment cut at its first `;` —
or an encoded `/` or `\` in the path as sent (`RawPath`) or as forwarded (`EscapedPath`, what
the reverse proxy sends) is answered `400 invalid_request`; then the reserved namespaces answer
`404`, and only then is the token checked. `handleProxy` (`pkg/proxy/proxy.go`) shrank from
about 105 lines to 15 and calls the guard, `authenticate` (token and revocation) and
`injectUpstreamHeaders` (credential and claim headers), each a function of its own; the token
and header paths behave as before and their tests pass unchanged. New tests:
`TestProxyRouter_RefusesAmbiguousPaths` (19 paths, with and without token, nothing reaches the
upstream), `TestProxyRouter_ForwardsOrdinaryPathsUnchanged` (13 paths forwarded byte for byte)
and `TestE2EAmbiguousPathsNeverReachUpstream`, which writes raw request targets to the socket
and runs them through the whole gateway and the real transparent backend; every assertion was
seen red in a scratchpad copy. SPEC §0 and §1.11 state the rule; the changelog lists it under
Unreleased → Security with the behaviour change. Proven so far: AC-3 with the setting unset,
AC-4 without an allowlist, EC-1, EC-2 (`/mcp//x`), EC-3 (`/healthz`), EC-7, EC-8; the allowlist
halves follow in F-045b, so no criterion is checked off yet.

**Decisions:** A raw `\` is refused even without dots, because the reverse proxy forwards it as
`%5C`: R3 checks the path as sent and as forwarded. The `400` body carries an
`error_description` next to `error`, like the proxy's `401`. The e2e tests get a helper
`issueAccessToken` for the token flow; the reserved-namespace test uses it instead of its own
copy.

**Deviation from plan:** none.

**Findings:** The guard closes a gap that predates this feature: `/x/../.idp/register` passed
the reserved-namespace check and reached the upstream unchanged. The independent review found
that checking only the forwarded form let `/mcp%2F|x` through — Go rebuilds that path from the
decoded form and forwards `/mcp/%7Cx`, so the upstream saw the checked segments, but R3 names
the client's own form; the raw form is now checked as well, with a test.

### F-045b — done 2026-12-11

**Implemented:** `PROXY_ALLOWED_PATHS` (flag `--proxy-allowed-paths`) limits the proxied paths.
The path guard in `pkg/proxy/path.go` gained its third stage after the ambiguous-path and
reserved-namespace checks: with an allowlist, a decoded path that neither equals an entry nor
lies below one on a segment boundary is answered `404`, before the token is looked at.
`NewProxyRouter` validates the entries and stops the start with an error naming the setting and
the entry; `main.go` refuses a value that names no entry, with the parser the OIDC allow-lists
use, and the list travels through `pkg/mcp-proxy` (`Config.ProxyAllowedPaths`,
`newProxySurface`) to the proxy. New tests: `TestProxyRouter_AllowlistLimitsForwardedPaths`,
`TestProxyRouter_AllowlistComesBeforeStreamingCheck`, `TestNewProxyRouter_ValidatesAllowedPaths`,
the ambiguous-path test also with an allowlist, `TestRun_PassesProxyAllowedPathsToProxyRouter`,
`TestNewRootCommand_ProxyAllowedPaths` and `TestNewRootCommand_RejectsEmptyProxyAllowedPaths`,
and end to end `TestE2EAllowlistLimitsUpstream` and `TestE2EAllowlistRefusedAtStart`; every
assertion was seen red in a scratchpad copy. SPEC §0, §1.11, §3.1 and SR-7, README,
`.env.example`, `THREAT-MODEL.md` and the changelog describe the allowlist; the README also
explains the `400` of F-045a. EC-4 rests on the code alone: the guard reads the inbound path
before the reverse proxy joins it onto the target, and the e2e harness has no target with a
path of its own.

**Decisions:** An entry containing `\` stops the start as well (R5 named `%`, `?`, `#`): a
request with a backslash is always refused, so the entry could never match. The check is split
by what each part knows — `main.go` catches a value without entries, the proxy checks each
entry, as only it knows the reserved namespaces. An empty value means no allowlist; R5's "set
but holds no entry" means a value such as `,`. On the user's word, the help text of
`--http-streaming-only` was corrected along the way: it claimed a backend mode the flag never
set and now says what it does, a `405` for GET-SSE requests.

**Deviation from plan:** none.

**Findings:** The independent review found five points, all fixed: SPEC §3.1 and the code
comment gave a wrong reason for refusing `%`, `?` and `#` in entries (a percent-encoded request
can match them; they are refused because they would not mean what they say); the §1.11
rationale stated a MUST NOT that the default contradicts, and SR-7 claimed the upstream's own
auth protects when no allowlist is set, although the gateway injects the upstream credential;
the §1.11 heading and the README endpoint table still described every path as proxied; README
and changelog called a value without entries "set but empty", although an empty value starts
with no allowlist; and the counter-examples of AC-4 were not tested with an allowlist set.
The commit hook's privacy lint flagged a pre-existing loopback test value in
`TestIsLoopbackHost`, an address of `127.0.0.0/8` outside its allowlist: the file was committed
for the first time since the lint arrived. It is now `127.0.0.0`, a loopback address the lint
already allows, still other than `127.0.0.1`; the case was seen red.

### F-045c — done 2026-12-11

**Implemented:** Release 0.6.0: the changelog's Unreleased section became `[0.6.0]` with an
upgrade note, and `CLAUDE.md` named v0.6.0 as public (release commit `9fbf730`, pushed with the
three commits of F-045 before the tag). The annotated tag `v0.6.0` started the release
workflow, which published the immutable release — `gh release verify` passes — and the
multi-arch image `0.6.0`/`0.6`. The operator's instance moved from 0.5.3 to 0.6.0, pinned by
version and digest after a backup of the compose file and the data, with
`PROXY_ALLOWED_PATHS=/mcp` as an `environment:` entry of the compose file; it came up healthy.
Live probes through the public URL, against a baseline taken on 0.5.3: the fronting reverse
proxy passes dot segments through unchanged, which 0.5.3 answered `401` and 0.6.0 answers
`400`; `/v1/admin`, `/` and `/mcpx` turned from `401` to `404`; `/mcp` keeps its `401`
challenge; `/healthz` and the discovery documents stay `200`. The operator confirmed that the
Claude connector works, a tool call included. `docs/VERIFICATION.md` gained the probe, and
`CLAUDE.md` names 0.6.0 as deployed. Pull request #31 was closed with thanks and a pointer to
the commits, on the operator's word.

**Decisions:** Version 0.6.0, a minor release, as it adds a setting. The operator's instance
takes the allowlist (operator's choice), set in the compose file rather than the env file, as
it is no secret. Deployment by SSH, step by step, after the deployment routine.

**Deviation from plan:** The plan named no runbook change; `docs/VERIFICATION.md` §4 gained the
probe, as it collects the live probe of each security feature.

**Findings:** The independent review found that the runbook text could not tell a fronting
proxy that resolves dot segments from a gateway older than 0.6.0 — both answer `401`; the
paragraph now names both cases and how to tell them apart.
