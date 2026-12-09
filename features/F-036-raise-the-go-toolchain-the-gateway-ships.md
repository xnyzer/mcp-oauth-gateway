---
id: F-036
title: Raise the Go toolchain the gateway ships with
type: fix
status: IN-PROGRESS
size: M
created: 2026-11-22
done:
depends-on:
superseded-by:
---

# F-036 — Raise the Go toolchain the gateway ships with

## Intake

**Problem:** The released binary is built with the toolchain go1.27.2, and govulncheck reports two
standard-library vulnerabilities the code reaches: **GO-2026-6859**, an HTTP/1 server crash from a
`MaxBytesReader` header race in `net/http` — reachable through the gateway's own server, so a remote
crash of a public auth boundary — and **GO-2026-6809**, compromised intermediate certificates not
distrusted in `crypto/x509`, reachable through every outbound TLS call (CIMD fetch, OIDC, upstream).
The `vulncheck` workflow has been red since its scheduled run on 2026-11-16.

**Goal:**
- *Is:* v0.5.0 and `main` build with go1.27.2; govulncheck finds 2 reachable vulnerabilities (fixed
  in go1.27.3 and go1.27.4); the deployment runs 0.5.0.
- *Should:* the toolchain that builds, tests and ships the gateway is at least go1.27.4,
  govulncheck reports nothing reachable, a patch release is out and deployed.
- *Reproduce:* the `vulncheck` workflow, or govulncheck locally under the toolchain of `go.mod`.

**Solution sketch:**
- Move the three pins together to **go1.27.5**, as the project rule requires: the `toolchain`
  line of `go.mod`, the exact `go` pin in `mise.toml`, and the digest-pinned `golang:1.27` builder
  image (a digest that carries the new release); a build guard keeps them together from then on.
  The `go` line stays. The module set of PR #36 and the runtime digest of PR #29 ship in the same
  release.
- Prove it on the shipped artefact, not only on the source: govulncheck under the new toolchain,
  and the Go version embedded in the binary of the built image — the lesson of F-029.
- A patch release through the tag → release workflow, the two advisories in the changelog, then
  the proven deployment routine; the signing key carries over, so clients keep their tokens.

**Dependencies:** none.

**Analysed (2026-12-09):** the four findings govulncheck reports as not called are in
`mark3labs/mcp-go`, `golang.org/x/net` (two) and `golang.org/x/crypto` — not F-033's frozen
exporters; the module set of PR #36 closes all four (scan under go1.27.5: no vulnerability left).
F-034 stays out of the patch release (see Decisions).

## Specification

### Acceptance criteria

- [ ] AC-1 — Given the tree after F-036, when govulncheck runs under the toolchain that `go.mod`
  names — locally and in the `vulncheck` workflow on `main` — then it reports no vulnerability at
  all: none reachable, none in imported packages, none in required modules. Under v0.5.0's tree
  (go1.27.2, the old modules) the same scan reports GO-2026-6859 and GO-2026-6809 as reachable.
- [x] AC-2 — Given the three Go pins — the `toolchain` line of `go.mod`, the `go` pin in
  `mise.toml` with its `mise.lock` entries, and the digest of the `golang:1.27` builder — when
  F-036 is built, then all three name go1.27.5, and the binary in the built image reports go1.27.5
  as the release it was built with. — proof: the three pins name go1.27.5 (`mise.lock` checksums
  for all seven platforms match go.dev's; builder digest `sha256:d4287285…` is
  `golang:1.27.5-bookworm`, whose environment says `GOLANG_VERSION=1.27.5`); `go version` on the
  binary of local builds for linux/arm64 and linux/amd64 reports go1.27.5, no toolchain download
  during the build
- [x] AC-3 — Given a builder image whose own Go release differs from the `toolchain` line of
  `go.mod` — older or newer — when the image is built, locally or in CI's `image-build` job, then
  the build fails with a message that names both releases; with matching releases it builds.
  — proof: local builds with the `toolchain` line at go1.27.4 (image newer) and go1.27.6 (image
  older) fail at the guard, naming both releases; without a `toolchain` line the build fails
  naming "none"; matching releases build; counter-sample: without the guard, go1.27.4 built
  silently with go1.27.5. CI's `image-build` job runs the same Dockerfile from the push on
- [x] AC-4 — Given the module set of PR #36 and the current distroless runtime digest (PR #29),
  when `just check` and the image build run, then both are green and the existing tests pass
  unchanged — the gateway behaves as before. — proof: `just check` green under go1.27.5 with the
  tests unchanged; local image builds with the module set of PR #39 (F-036a) and the distroless
  digest `sha256:8ce6dd87…`
- [ ] AC-5 — Given the tag `v0.5.1`, when the release workflow finishes, then GHCR carries `0.5.1`
  and `0.5` for linux/amd64 and linux/arm64, the GitHub release shows the CHANGELOG section
  `[0.5.1]` with the F-037 and F-036 entries, and the binary in the published image reports
  go1.27.5.
- [ ] AC-6 — Given the deployment switched to 0.5.1, when the live probe of `docs/VERIFICATION.md`
  §4 sends `client_assertion_type` to `/.idp/token`, then it answers `401` — 0.5.0 answers `400`;
  the other scripted §4 checks pass, and Claude stays connected without a new authorization,
  because the signing key carries over.

### Edge cases

- EC-1 — `golang:1.27-bookworm` moves to another digest before the build (a Debian rebuild, or a
  new Go release) → pin the digest that carries the release `go.mod` names; a new Go release
  moves all three pins together, which AC-3 enforces from then on.
- EC-2 — Dependabot updates #36 or #29 before the push → take over the PR's state at build time
  if its CI is green; after the push Dependabot closes both as obsolete; if it does not, close
  them by hand with a pointer to the commit.
- EC-3 — govulncheck reports something new at build time (the Go vulnerability database still
  lacks go1.27.5's advisories, state 2026-12-04) → a module or toolchain bump that closes it
  belongs in F-036; anything else is reported before the release.
- EC-4 — `mise lock` finds no go1.27.5 download for one of the lockfile platforms → stop and
  report; no platform is dropped from the lockfile.
- EC-5 — the switch to 0.5.1 fails, or the probe still answers `400` → back to the pinned `0.5.0`
  tag (no data-layer change since 0.5.0, so the volume and the signing key stay compatible), and
  the cause is found before the next attempt.

### Non-goals

- No move to go-jose v4 and no Fosite bump: that arrives with the next Fosite release (F-037).
- F-034 is not part of 0.5.1.
- PR #37 (`mise-action`, CI only) and PR #31 (external contribution) are not part of this
  feature or the release.
- The `go` language line stays `1.27.0`.

### Tests

- AC-1 → `govulncheck -show verbose ./...` under the `go.mod` toolchain; the `vulncheck` workflow
  run after the push; the counter-scan of v0.5.0 was run while preparing this spec (2026-12-09).
- AC-2 → `go version` on the binary copied out of a locally built image (Docker must run); the
  three pins compared by hand; `just check` green under mise's Go.
- AC-3 → red sample: build with the `toolchain` line set to go1.27.4 and once to go1.27.6 — both
  fail and name both releases; restored, the build passes; the CI `image-build` job runs the same
  guard on every pull request.
- AC-4 → `just check` and a local image build; CI on the push.
- AC-5 → manual: the release run, `docker buildx imagetools inspect` for both platforms, the
  release page, `go version` on the binary from the published image.
- AC-6 → manual: the §4 probes against the public URL; a Claude tool call after the switch.

### Embedding

- Touches `go.mod`/`go.sum`, `mise.toml`/`mise.lock`, the `Dockerfile` (builder digest, guard,
  runtime digest), `CHANGELOG.md` (`[Unreleased]` becomes `[0.5.1]`), `CODING-STANDARDS.md` §11
  (the build now enforces that builder and `go.mod` agree) and the status lines of `CLAUDE.md`
  (0.5.1 public and deployed).
- After the push: Dependabot closes #36 and #29; the `vulncheck` workflow turns green; the three
  go-jose alerts stay open (F-037 decision).
- The guard turns every future Dependabot bump of the builder digest that carries a new Go
  release red until `go.mod` and `mise.toml` move along — intended, and the earliest signal of a
  Go patch release.
- No conflict with the goals, non-goals or an ADR; no follow-up feature.

### Open questions

None.

### Decisions

- 2026-12-09 — **go1.27.5 instead of go1.27.4:** the newest patch release, with further security
  fixes in `net/http`, `encoding/json` and `mime/multipart`; the Go vulnerability database does
  not list them yet, so govulncheck cannot judge their reachability — for a public HTTP server
  that is reason enough.
- 2026-12-09 — **PR #36 taken over locally** as a commit of its own, not merged on GitHub:
  nothing leaves the machine before the push, and the local commits stay as they are.
- 2026-12-09 — **PR #29 joins 0.5.1**, with the distroless digest current at build time: it is
  the runtime base of the shipped image.
- 2026-12-09 — **A build guard in the `Dockerfile`** (Claude's proposal, accepted): with
  `GOTOOLCHAIN=auto` an older builder downloads the release `go.mod` names, but a newer one builds
  silently with its own — then CI tests another release than the one that ships (the F-029
  lesson).
- 2026-12-09 — **F-034 stays out of 0.5.1:** it is not specified yet, and waiting for it would
  delay the fix for a remote crash.
- 2026-12-09 — **Release 0.5.1** (patch): security fixes ship as patch releases; it also ships
  F-037.

## Plan

**Size:** M — about eight files with small changes and a solution at hand, but it changes the
shipped artefact and ends in a release and a deployment.

**Approach:** move the dependencies first, then the toolchain and the images, then ship — each
step proven on what ships, not only on the source.
- **Modules:** `go.mod` and `go.sum` exactly as PR #36's head (or its state at build time, EC-2),
  as a local commit of our own.
- **Toolchain:** the three pins to go1.27.5; `mise.lock` regenerated so that only the `go` entry
  moves.
- **Guard:** one `RUN` line in the builder stage, before `go mod download`, compares the builder
  image's own Go release (queried with `GOTOOLCHAIN=local`, so nothing is downloaded) with the
  `toolchain` line of `go.mod` and fails with both names on any difference. A missing `toolchain`
  line fails too.
- **Rejected:** `GOTOOLCHAIN=local` in the builder instead of a guard — an older image would then
  build silently with its own release, because the `go` line (`1.27.0`) is still met; a static
  check in `just check` — it cannot see which Go a digest carries without pulling the image.
- No new dependency (versions move only; PR #36 adds no module, the licence check runs in
  `just check`), no new endpoint, no new configuration; nothing new enters the stack, so the
  standards detection has no finding.

### F-036a — Take over the module set of PR #36

- `go.mod`/`go.sum` from PR #36; `go mod tidy -diff` empty.
- `CHANGELOG.md` `[Unreleased]`: one Security entry for the module updates — mcp-go
  (GO-2026-6911), x/net (GO-2026-6866, GO-2026-6860), x/crypto (GO-2026-5932), present in the
  build though not called.
- Proof: `just check` green (still under go1.27.2); govulncheck shows only the two
  standard-library findings, which F-036b closes.
- Fulfils the module half of AC-1 and AC-4.

### F-036b — Toolchain go1.27.5, builder guard and runtime digest

- `go.mod` `toolchain go1.27.5`; `mise.toml` `go = "1.27.5"` and `mise.lock`; `Dockerfile`: the
  `golang:1.27-bookworm` digest that carries go1.27.5 (multi-arch index), the guard with a
  comment saying why, and the current `distroless/static-debian13:nonroot` digest (PR #29 or
  newer).
- `CODING-STANDARDS.md` §11: the build now enforces that builder and `go.mod` agree.
- `CHANGELOG.md` `[Unreleased]`: the Security entry for go1.27.5 (GO-2026-6859, GO-2026-6809 and
  the further fixes of go1.27.4 and go1.27.5) and the refreshed runtime base.
- Proof: govulncheck with no finding at all; `just check` green under mise's go1.27.5; a local
  image build and `go version` on its binary (Docker Desktop must run); the guard's red samples
  with `toolchain go1.27.4` and `go1.27.6`, `go.mod` backed up and restored by `diff`.
- Fulfils AC-1 (local), AC-2, AC-3 and AC-4.

### F-036c — Release 0.5.1 and deployment

- `CHANGELOG.md`: `[Unreleased]` becomes `[0.5.1] — <date>`, committed before the tag, because
  the release workflow reads that section.
- Each outward step only on the user's explicit word: push `main` (CI and `vulncheck` green);
  tag `v0.5.1` and push it; check GHCR tags and platforms, the release page and `go version` on
  the published binary; deploy by the proven routine; the §4 probes and a Claude tool call.
- After the deploy: the status lines of `CLAUDE.md` (0.5.1 public and deployed); #36 and #29
  closed by Dependabot or by hand (EC-2).
- Fulfils AC-1 (workflow), AC-5 and AC-6.

## History

### F-036a — done 2026-12-09

**Implemented:** `go.mod` and `go.sum` taken over byte for byte from Dependabot PR #39, the
successor of #36: 48 modules move to newer versions — among them `mark3labs/mcp-go` 1.2.1 →
1.7.0, `golang.org/x/net` 0.61.0 → 0.63.0, `golang.org/x/crypto` 0.58.0 → 0.60.0 and
`golang-jwt` 5.3.1 → 5.4.0 — and two indirect modules are new (`cenkalti/backoff/v7` in place of
v5, `go.opentelemetry.io/otel/sdk/trace/x`); Fosite does not move. The toolchain line stays
go1.27.2 until F-036b. `CHANGELOG.md` `[Unreleased]` has a Security entry for the four module
advisories and for golang-jwt's stricter parsing.
Proven so far (AC-1 and AC-4 stay open until F-036b and F-036c): govulncheck under go1.27.2
reports nothing in imported packages or required modules, only the two standard-library
advisories F-036b closes; `just check` green with the tests unchanged (race detector,
golangci-lint 0 issues, licence check 127 packages allowed, the two new modules included);
`go mod tidy -diff` empty, `go mod verify` passes. The image is not yet built locally with the
new modules (Docker was not running) — F-036b does that; PR #39's own CI built it, on a base
without F-037.

**Decisions:** golang-jwt 5.4.0 is taken along: its changes only tighten parsing — a token with
a line break, `exp` of 0 in `MapClaims` or an `aud` of the wrong type is now rejected. The
proxy checks bearer tokens with `MapClaims`, so it only becomes stricter (fail-closed), and the
gateway issues no such token.

**Deviation from plan:** PR #39 instead of #36, under EC-2: Dependabot closed #36 on the day of
the build ("updatable in another way") and opened #39 with green CI — 48 instead of 33 updates,
newer mcp-go, x/net and x/crypto, plus golang-jwt and the two new indirect modules, so the
plan's "PR #36 adds no module" (true for #36) no longer holds. Where specification and plan name
#36, #39 is meant; F-036c's closing of #36 applies to #39. The `mise-action` PR named in the
non-goals, #37, was likewise replaced by #38 — still not part of this feature.

**Findings:** none.

### F-036b — done 2026-12-09

**Implemented:** The three Go pins name go1.27.5: the `toolchain` line of `go.mod`; the `go` pin
in `mise.toml` with its `mise.lock` entry — only the Go entry moves, and the checksums of all
seven platforms match go.dev's; and the builder digest `golang:1.27-bookworm@sha256:d4287285…`,
the same image as `golang:1.27.5-bookworm`. A guard in the builder stage of the `Dockerfile`,
before `go mod download`, asks the image for its own Go release — with `GOTOOLCHAIN=local`, from
outside the module, so nothing is downloaded — and fails the build, naming both, when it differs
from the `toolchain` line or that line is missing. The runtime base moves to the current
`distroless/static-debian13:nonroot` digest `sha256:8ce6dd87…`. `CODING-STANDARDS.md` §11 says
the build enforces the match; `CHANGELOG.md` has the entry "Built with Go 1.27.5".
Proven: govulncheck under go1.27.5 (database of 2026-12-04) finds no vulnerability at all;
`just check` green; image builds and guard as recorded at AC-2 to AC-4. AC-1 stays open until
the `vulncheck` workflow runs on `main` (F-036c).

**Decisions:** `ENV GOTOOLCHAIN=auto` is removed from the builder (independent review): with the
guard in front it could no longer download anything, and the image itself sets
`GOTOOLCHAIN=local` — the line was dead code, and without it the build cannot fetch a toolchain
even if the guard were gone.

**Deviation from plan:**
- The guard's samples ran in copies of the working tree in the scratchpad instead of backing up
  and restoring `go.mod` in the project, so the project file was never altered.
- The distroless digest is newer than PR #29's from October; the plan allowed "PR #29 or newer".
  #29 is therefore obsolete and gets closed in F-036c.
- Two files beyond the plan: the comment of the `go` pin in `mise.toml` and its reason in
  `.claude/convention-overrides.md` said "both are bumped together"; both now name the three
  pins and the guard.

**Findings:** none.
