---
id: F-042
title: Close the x/net IDNA advisory with a patch release
type: fix
status: DONE
size: M
created: 2026-12-10
done: 2026-12-11
depends-on:
superseded-by:
---

# F-042 — Close the x/net IDNA advisory with a patch release

## Intake

**Problem:** The gateway requires `golang.org/x/net` v0.63.0, which GO-2026-7051
(CVE-2026-97044) affects: IDNA processing of a crafted host name costs excessive CPU.
govulncheck reports it as reachable through the built-in ACME path — `serveACME` calls
`autocert.HostWhitelist`, which calls `idna.Profile.ToASCII` on the host name a TLS client
sends — so a deployment that obtains its certificate through built-in ACME lets anyone burn CPU
without credentials. Deployments that end TLS at a reverse proxy do not reach it. The 0.5.1
image carries the affected version; the standard library's part of the advisory is fixed by
go1.27.5 already.

**Goal:**
- *Is:* `go.mod` requires `golang.org/x/net` v0.63.0; `govulncheck ./...` with go.mod's toolchain
  reports GO-2026-7051 with the trace above (vulncheck run on `d0ab054`, 2026-12-10).
- *Should:* the module is at a release that fixes the advisory, govulncheck no longer reports it,
  and a patch release ships the fix with a Security entry in the changelog.
- *Reproduce:* run `govulncheck ./...` as the vulncheck workflow does.

**Solution sketch:**
- Raise `golang.org/x/net` to v0.65.0, the current release (the fix is in v0.64.0), then
  `go mod tidy`; x/crypto and x/text move along. If Dependabot proposes it first, take that pull
  request over on `main` (`CONTRIBUTING.md`). PR #42 stays out of the release.
- A Security entry for 0.5.2 in `CHANGELOG.md`: who is affected (built-in ACME) and that
  upgrading is all it takes.
- Release 0.5.2 the usual way: `just check-runtime-base`, tag, release workflow. vulncheck stays
  red until F-043 because of the go-jose findings; the release workflow does not depend on it.
- Move the live deployment to 0.5.2, and say in `SECURITY.md` how a fix for a dependency is
  announced: in the release notes, without an advisory of our own.

**Dependencies:** none.

**Still to analyse:** answered on 2026-12-11 — reachability under Embedding, the advisory and the
deployment under Decisions.

## Specification

### Acceptance criteria

- [x] AC-1 — Given the tree after F-042a, when govulncheck runs under the toolchain `go.mod`
  names — locally and in the `vulncheck` workflow on `main` — then it reports neither
  GO-2026-7051 nor GO-2026-7052 at any level (not reachable, not in an imported package, not in
  a required module), and the only findings left are the go-jose v3 advisories F-043 handles.
  Under the tree before (x/net v0.63.0) the same scan reports GO-2026-7051 as reachable and
  GO-2026-7052 in an imported package. — proof: govulncheck v1.11.0 under go1.27.5 locally
  (F-042a) and the `govulncheck` job of `vulncheck` on `main` at the release commit `28a0788`
  (go1.27.5 linux/amd64) report only go-jose v3 — GO-2026-6810, -6812 and -6813 reachable, one
  more in an imported package — and neither x/net ID; the counter-scan of the tree before
  reported GO-2026-7051 reachable and GO-2026-7052 in an imported package (2026-12-11)
- [x] AC-2 — Given the module change, when `just check` runs, then it is green with the tests
  unchanged; `go.mod` moves `golang.org/x/net` to v0.65.0 and only what that release requires
  along (`golang.org/x/crypto` v0.61.0, `golang.org/x/text` v0.45.0); no module is added or
  removed, and `go mod tidy` has nothing left to change. — proof: `just check` green under
  go1.27.5 with the tests unchanged; `go mod tidy -diff` empty; the `go.mod` diff shows exactly
  the three lines; a local build lists x/net v0.65.0, x/crypto v0.61.0 and x/text v0.45.0
  (2026-12-11)
- [x] AC-3 — Given the release commit, when `CHANGELOG.md` `[0.5.2]` and `SECURITY.md` are read,
  then the changelog names GO-2026-7051 with its CVE, says who is affected — built-in ACME:
  `TLS_HOST` set, or an https `EXTERNAL_URL` without `NO_AUTO_TLS` — and who is not — behind a
  reverse proxy, with an own certificate, plain HTTP — and that upgrading is all it takes; and
  `SECURITY.md` says that a fix for a vulnerability in a dependency is announced in the release
  notes, while one in the gateway's own code is also published as a security advisory.
  — proof: `CHANGELOG.md` `[0.5.2] — 2026-12-11` with the GO-2026-7051 entry (CVE, who is
  affected and who is not, upgrading is all it takes) and the announcement sentence of
  `SECURITY.md`, read against the criterion
- [x] AC-4 — Given the tag `v0.5.2`, when the release workflow finishes, then GHCR carries
  `0.5.2` and `0.5` for linux/amd64 and linux/arm64, pointing at the same index; the GitHub
  release shows the `[0.5.2]` section; and the binary in the published image lists
  `golang.org/x/net` v0.65.0, go1.27.5 and module version `v0.5.2` in its build info. — proof:
  the release run for `v0.5.2` is green; `0.5.2` and `0.5` point at the same index
  (`sha256:3667b77a…`) with linux/amd64 and linux/arm64; the release `v0.5.2` is published and
  latest, its text the CHANGELOG section; both published binaries report go1.27.5, module
  `v0.5.2`, x/net v0.65.0 and the release commit as `vcs.revision`
- [x] AC-5 — Given the deployment switched to 0.5.2, when the scripted probes of
  `docs/VERIFICATION.md` §4 run against the public URL, then they pass as under 0.5.1, the
  settings page shows 0.5.2, and Claude stays connected without a new authorization, because
  the signing key carries over. — proof: after the switch the container is healthy and reports
  v0.5.2; healthz and discovery `200` (PRM resource = issuer, `S256` only, `iss` parameter on),
  `POST /mcp` without a token `401` with `WWW-Authenticate`, the client-assertion probe `401`;
  the operator saw 0.5.2 on the settings page after logging in, and a Claude tool call worked
  without a new authorization. The rate-limit probe of §4 was not run live

### Edge cases

- EC-1 — Dependabot opens an alert or a pull request for x/net before the push, or rebases
  PR #42 after it → nothing extra is taken over; a PR for x/net closes itself once `main` has
  the update; #42 stays open and outside 0.5.2.
- EC-2 — A newer x/net release or a new advisory appears before the tag → a finding with a fix
  that the gateway reaches or imports belongs in F-042 (raise again, rerun AC-1); a finding
  without a fix goes to F-043.
- EC-3 — The runtime base gets a new digest before the tag → move it in a commit of its own
  before the release commit (`CONTRIBUTING.md`); the release workflow refuses to build on an
  older one.
- EC-4 — The release workflow fails — 0.5.2 is the first release through the workflow changes
  of F-032 (actions pinned by commit, runtime-base gate) → if nothing was published (no image
  tag, no GitHub release), fix on `main` and set the tag again, on the user's word; once
  anything is published, fix forward with 0.5.3 — a published tag never moves.
- EC-5 — The switch to 0.5.2 fails, or a probe fails → back to the pinned `0.5.1` tag (no
  data-layer change since 0.5.1, so the volume and the signing key stay compatible); the cause
  is found before the next attempt.

### Non-goals

- The go-jose v3 findings: `vulncheck` stays red on them until F-043; the release workflow does
  not run govulncheck, so it does not wait for it (→ F-043).
- PR #42 (mcp-go 1.8.0, bbolt 1.5.1, x/arch 0.34.0) is not part of 0.5.2; it is taken over
  afterwards in a step of its own.
- No repository security advisory of our own, and no test of the IDNA behaviour itself: the
  upstream fix carries its tests; the module version and govulncheck are the proof.

### Tests

- AC-1 → `govulncheck -format json ./...` under go1.27.5, both IDs checked at every level; the
  `govulncheck` job on `main` after the push, whose only findings must be the go-jose ones. The
  counter-scan of the tree before ran while preparing this spec (2026-12-11).
- AC-2 → `just check`; `go mod tidy -diff` empty; the `go.mod` diff shows exactly three lines.
- AC-3 → manual: read both sections against the criterion.
- AC-4 → manual: the release run, `docker buildx imagetools inspect` for both platforms, the
  release page, `go version -m` on the binary read from the published image.
- AC-5 → manual: the §4 probes against the public URL, the version on the settings page, a
  Claude tool call after the switch.

### Embedding

- **Reachability, checked 2026-12-11:** for x/net the advisory names only symbols of
  `x/net/idna`. The trace govulncheck prints is the startup call that converts the configured
  host (`serveACME` → `autocert.HostWhitelist`); the path open to anyone is autocert's
  `GetCertificate`, which converts the server name of every TLS handshake and is reached
  through the TLS config — a function value the static trace does not show. The other importers
  of `x/net/idna` in the build (`x/net/http/httpguts`, the client side of `x/net/http2`, quic-go's
  `http3`) are not reached. The gateway's own HTTP server uses the standard library's HTTP/2,
  fixed by go1.27.5, so GO-2026-7052 is not reached either.
- Touches `go.mod`/`go.sum`, `CHANGELOG.md` (`[Unreleased]` becomes `[0.5.2]`; it also ships the
  supply-chain entry of F-032 that is already there), one sentence of `SECURITY.md`, and the
  status lines of `CLAUDE.md` (0.5.2 public and deployed). No product code, no configuration, no
  data-layer change.
- Besides x/net, 0.5.2 ships what landed since 0.5.1: x/sys and x/tools from F-040 (no
  advisory, no changelog entry, as decided there). The builder image is the same digest under a
  tag that names the release (F-032a); the other changes since 0.5.1 are CI, tests and tooling.
- After the push, `vulncheck` stays red on go-jose only (F-043); the weekly image scan picks up
  0.5.2, as it scans the latest release.
- `THREAT-MODEL.md` stays as it is: a fixed dependency, no new mitigation.
- No conflict with the goals, non-goals or an ADR. Follow-up: taking over PR #42 after the
  release (no F-number yet).

### Open questions

None.

### Decisions

- 2026-12-11 — **x/net v0.65.0 instead of v0.64.0:** the current release, which Dependabot would
  propose next. x/crypto 0.61.0 and x/text 0.45.0 move along but change no package compiled
  into the gateway, and from v0.64.0 to v0.65.0 no compiled x/net package changes (compared).
- 2026-12-11 — **PR #42 stays out of 0.5.2:** none of its updates carries an advisory; bbolt is
  the data layer and mcp-go changes the stdio backend's behaviour, so they deserve a check of
  their own, and the way back to 0.5.1 stays trivial.
- 2026-12-11 — **The deployment moves to 0.5.2** although TLS ends at the reverse proxy there:
  `SECURITY.md` supports only the latest release, and the live probes verify it.
- 2026-12-11 — **No security advisory of our own; `SECURITY.md` says how dependency fixes are
  announced:** the vulnerability is in a dependency that has its own advisory
  (CVE-2026-97044), and nobody imports the gateway as a Go module, so a repository advisory
  would warn no one in addition.
- 2026-12-11 — **Release 0.5.2 (patch) before F-043:** security fixes ship as patch releases;
  F-043 changes only CI and does not change the image.

## Plan

**Size:** M — four files with small changes and a solution at hand, but it ends in a public
release and a deployment, two outward steps with checks of their own.

**Approach:** raise x/net on `main` as a commit of our own, then ship — each step proven on what
ships, not only on the source, as in F-036.
- **Module:** `go get golang.org/x/net@v0.65.0`, then `go mod tidy`; exactly three lines of
  `go.mod` move (proven in a scratch copy on 2026-12-11).
- **Rejected:** waiting for Dependabot — there is neither an alert nor a pull request yet, and a
  fix for a denial of service open to anyone should not wait for a weekly run; fixing `main`
  without a release — whoever runs the image keeps the vulnerable version until the next
  release; releasing only after F-043 — F-043 changes CI, not the image.
- Versions move only: no new framework, dependency, language or toolchain, so the standards
  detection has no finding; no new endpoint, no new configuration; the licence check runs in
  `just check`.

### F-042a — Raise x/net and document the fix

- `go.mod`/`go.sum`: x/net v0.65.0, with x/crypto v0.61.0 and x/text v0.45.0; `go mod tidy -diff`
  empty.
- `CHANGELOG.md` `[Unreleased]` → `Security`: GO-2026-7051 (CVE-2026-97044) — who is affected and
  who is not, upgrading is all it takes; GO-2026-7052 (CVE-2026-97047) named as present in the
  build but not called.
- `SECURITY.md`: the sentence on announcements — a fix for a dependency in the release notes,
  naming the upstream advisory; a fix in the gateway's own code also as a security advisory.
- Two commits, one concern each (`CODING-STANDARDS.md` §10): the module with its changelog entry
  as `fix(deps)`, the `SECURITY.md` sentence as `docs`.
- Proof: govulncheck JSON under go1.27.5 — both IDs absent at every level, only go-jose left;
  `just check` green; the `go.mod` diff shows three lines. The image is built and health-checked
  by CI's `image-build` job on the push (F-042b).
- Fulfils AC-1 (local), AC-2 and the content of AC-3.

### F-042b — Release 0.5.2 and deployment

- `CHANGELOG.md`: `[Unreleased]` becomes `[0.5.2] — <date>` with a short introduction — a
  security release for deployments with built-in ACME; behind a reverse proxy not affected, yet
  only the latest release is supported; nothing to do besides upgrading. Committed as
  `docs: prepare the v0.5.2 release` before the tag, because the release workflow reads that
  section.
- `just check-runtime-base` right before the tag (EC-3).
- Each outward step only on the user's explicit word: push `main` (CI green, `vulncheck` red on
  go-jose only); the annotated tag `v0.5.2` and its push; then check the GHCR tags and platforms,
  the release page and `go version -m` on the published binary; deploy by the proven routine;
  the §4 probes, the version on the settings page, a Claude tool call.
- After the deployment: the status lines of `CLAUDE.md` (0.5.2 public and deployed).
- Fulfils AC-1 (workflow), AC-3 (the section), AC-4 and AC-5.

## History

### F-042a — done 2026-12-11

**Implemented:** `golang.org/x/net` moves from v0.63.0 to v0.65.0; `go get` takes
`golang.org/x/crypto` v0.61.0 and `golang.org/x/text` v0.45.0 along, no other module moves,
and `go mod tidy` leaves nothing to change. `CHANGELOG.md` `[Unreleased]` opens its Security
section with the entry for GO-2026-7051: what anyone could do where built-in ACME is on, who
is affected and who is not, that upgrading is all it takes, and GO-2026-7052 as in the build
but not called. `SECURITY.md` now says that a fix for a dependency is announced in the
release notes, naming the upstream advisory, and that a vulnerability in the gateway's own
code is also published as a security advisory.
Proven so far (AC-1 and AC-3 stay open until F-042b): govulncheck v1.11.0, built and run
under go1.27.5, reports neither GO-2026-7051 nor GO-2026-7052 at any level — its only
findings are the go-jose v3 advisories GO-2026-6810, -6812 and -6813 (reachable) and -6811
(imported only), which F-043 handles; `just check` green with the tests unchanged (licence
check: 127 packages allowed); `go mod tidy -diff` empty; a local build lists go1.27.5 and
the three module versions in its build info.

**Decisions:** none beyond the plan; the booking travels with the second commit, as in F-040.

**Deviation from plan:** none.

**Findings:** none.

### F-042b — done 2026-12-11

**Implemented:** Release 0.5.2. The release commit turns `[Unreleased]` into
`[0.5.2] — 2026-12-11` with an introduction — a security release for deployments with
built-in ACME, nothing to do besides upgrading; deployments behind a reverse proxy are not
affected but should upgrade, as only the latest release is supported. `main` was pushed with
CI and CodeQL green and `vulncheck` red on go-jose only (F-043); the runtime base was current;
the annotated tag `v0.5.2` was pushed, and the release workflow — the first run through the
changes of F-032 — published the image and the GitHub release. The deployment followed the
lean routine: compose file and data backed up, the tag moved, healthy; then the §4 probes, and
the operator's check of the settings page and a Claude tool call. `CLAUDE.md` states 0.5.2 as
public and deployed.

**Decisions:** The operator chose the lean routine over switching on the password login as a
fallback, because no compiled package on the login path changes in 0.5.2 (go-webauthn does not
move, and x/crypto changes none of the packages the gateway uses). The rate-limit probe of §4
was not run live, as in F-036c: it would send more than 60 requests to the production gateway.

**Deviation from plan:** The release commit was made before step-done, on the user's explicit
approval, because the tag must point at the CHANGELOG section the release workflow reads (as
in F-036c).

**Findings:** Taking over Dependabot PR #42 (mcp-go 1.8.0, bbolt 1.5.1, x/arch 0.34.0) has no
F-number yet → `/coding-kit:add-feature`, approval of its own.
