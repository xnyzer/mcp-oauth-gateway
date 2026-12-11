---
id: F-044
title: Take over the pending Go module updates and ship them in 0.5.3
type: change
status: DONE
size: M
created: 2026-12-11
done: 2026-12-11
depends-on:
superseded-by:
---

# F-044 — Take over the pending Go module updates and ship them in 0.5.3

## Intake

**Problem:** Dependabot's go-modules group pull request #42 is open with three updates that carry
no advisory — `github.com/mark3labs/mcp-go` 1.7.0 → 1.8.0, `go.etcd.io/bbolt` 1.5.0 → 1.5.1 and
`golang.org/x/arch` 0.33.0 → 0.34.0 (state at intake, its CI green). F-042 kept them out of the
0.5.2 security release. Left alone, the distance to upstream grows week by week, and the next
security fix has to move many modules at once (F-036 moved 48).

**Goal:** `main` carries the module set of the go-modules group pull request as it stands at
build time, after a local check, and the gateway behaves as before — in particular the stdio
backend, whose MCP client and server come from mcp-go, still serves clients. What stays the
same: the data on disk and the configuration. The updates ship in release 0.5.3, which the
operator's own deployment then runs.

**Solution sketch:**
- Take over `go.mod`/`go.sum` from the pull request's head at build time on `main` as a commit
  of our own (`CONTRIBUTING.md`); Dependabot then closes the pull request itself.
- mcp-go 1.8.0 changes the behaviour of its Streamable HTTP server — among others a POST
  without a session ID is answered with `400`, a terminated or unknown session is refused, an
  unknown protocol version in `_meta` is answered with an error. The stdio backend
  (`pkg/backend`) serves clients through that server, so its tests and a check against a stdio
  upstream show whether clients still connect. Deployments with a URL upstream do not use it;
  the published image runs stdio upstreams only when built on with an interpreter.
- bbolt is the storage layer: 1.5.1 changes the library as well (deleting nested buckets, log
  formatting), on paths the gateway does not take — see Embedding.
- A changelog entry under `[Unreleased]` for what users of a stdio upstream may notice.
- Rejected: merging the pull request on GitHub (`CONTRIBUTING.md`: it is the notice, not the
  change). Taking only bbolt and x/arch — only if the check of mcp-go fails.
- Release 0.5.3 along the new release path (F-039) and its deployment to the operator's own
  instance with the digest routine.

**Dependencies:** none.

**Analysed (2026-12-11):** the group pull request still holds the three updates; mcp-go 1.8.0's
session rules do not reach the stateless stdio backend, and a test now pins that mode; bbolt and
x/arch change nothing on the gateway's path. Details in the Specification.

## Specification

### Acceptance criteria

- [x] AC-1 — Given the head of the go-modules group pull request at build time (#42: mcp-go
  1.7.0 → 1.8.0, bbolt 1.5.0 → 1.5.1, x/arch 0.33.0 → 0.34.0 when specified), when its updates
  are taken over on `main` as a commit of our own, then `go.mod` and `go.sum` carry exactly the
  module versions of that head, `go mod tidy` changes nothing, `just check` and `just vulncheck`
  are green — the latter with only the reviewed go-jose findings — and after the push CI is
  green and #42 is closed without being merged. — proof: `go.mod` and `go.sum` identical to the
  head of #42 (`4d58dec`) and a second `go mod tidy` without change; `just check` green; `just
  vulncheck` with 0 problems, only GO-2026-6810, -6812 and -6813 accepted; on the push of
  `79bcb0c` CI (check, image-build, workflow-lint), CodeQL and vulncheck green; Dependabot closed
  #42 at 17:14:54 UTC on 2026-12-11 without merging it ("Looks like these dependencies are
  updatable in another way")
- [x] AC-2 — Given the stdio backend's handler, when a client sends a request of a pre-2026-07-28
  protocol without a session ID, then the gateway serves it and does not answer `400` — the
  stateless mode that keeps mcp-go 1.8.0's session rules away from the gateway. With
  `WithStateLess(true)` taken out in a scratch copy, the same test fails, because the request is
  then refused. The backend's existing protocol tests stay green with mcp-go 1.8.0.
  — proof: `TestStdioBackendServesRequestsWithoutASessionID`
  (`pkg/backend/proxy_stateless_test.go`) green with mcp-go 1.8.0, and so are the backend's other
  tests; red samples in a scratch copy without `WithStateLess(true)`: the test fails because the
  server hands out a session ID, and with that assertion taken out it fails on the follow-up
  request — expected 200, actual 400 (2026-12-11)
- [x] AC-3 — Given `CHANGELOG.md` `[Unreleased]`, when it is read, then a "Changed" entry names
  the three module updates, says that only deployments with a stdio upstream run mcp-go, what
  their clients may notice — a protocol version per request that the library does not know is
  answered with the error the specification defines, and malformed parameters with "Invalid
  Params" — and that there is nothing to do besides upgrading. — proof: `CHANGELOG.md`
  `[Unreleased]`, Changed, read against the criterion; that the error names the versions the
  gateway speaks was checked in mcp-go 1.8.0's source
- [x] AC-4 — Given the release commit with the section `[0.5.3]` in `CHANGELOG.md`, when the
  annotated tag `v0.5.3` is pushed, then the release workflow runs green — its changelog check
  before the build —, GHCR carries `0.5.3` and `0.5` for linux/amd64 and linux/arm64, the
  GitHub release `v0.5.3` is the latest and reads `immutable: true`, and `gh release verify
  v0.5.3` passes. This release also proves F-039's AC-4 and the live half of its AC-5.
  — proof: the release workflow on `v0.5.3` green, its step "release notes from CHANGELOG"
  right after the runtime-base check and before QEMU, Buildx, the GHCR login and the build;
  GHCR `0.5.3` and `0.5` are both
  `sha256:026cbfa20ac9b9cbc3dd7391ca27c5f18e491ade976a9d0affd2fd63fb581a8d`, for linux/amd64 and
  linux/arm64; the release `v0.5.3` is the latest, reads `immutable: true` and carries the
  changelog section as `just release-notes 0.5.3` prints it; `gh release verify v0.5.3` passes,
  for `v0.5.2` it fails (2026-12-11)
- [x] AC-5 — Given the operator's own deployment, when 0.5.3 is deployed with the routine in the
  private deployment notes, then its compose file names `0.5.3` with the digest GHCR serves for
  it — read on the workstation, not on the host —, the container runs that digest, reports
  v0.5.3 and turns healthy, `/healthz` answers 200 and `/mcp` without a token 401 through the
  public address, and a connected Claude client still works without connecting anew.
  — proof: on 2026-12-11 `gh release verify v0.5.3`
  passed and the registry gave the digest of `0.5.3`, read on the workstation; on the host the
  compose file and the data were backed up, the image line set to
  `0.5.3@sha256:026cbfa20ac9b9cbc3dd7391ca27c5f18e491ade976a9d0affd2fd63fb581a8d`, and
  `docker compose pull` and `docker compose up -d --wait` reported the container healthy; it
  runs that digest and reports v0.5.3; through the public address `/healthz` answered 200 and
  `/mcp` without a token 401; the operator's Claude connector kept working without connecting
  anew

### Edge cases

- EC-1 — The group pull request has grown by build time → take over what it holds then; each new
  module gets the same check — direct or indirect, on the gateway's path or not, what changes
  there — and the changelog entry names it.
- EC-2 — `just vulncheck` turns red on a finding with a fix in a new module version → fix it on
  `main` before the release (F-043's rule); the release waits.
- EC-3 — The runtime base has a newer digest before the tag → move it in a commit of its own
  first (`CONTRIBUTING.md`, Dependency updates); the workflow would refuse to build otherwise.
- EC-4 — The release workflow fails → `CONTRIBUTING.md`, Releases: before anything is published,
  switch the tag ruleset off, delete the tag, switch it on again, fix and tag again; once
  something is published, fix forward with 0.5.4.
- EC-5 — The deployment or a probe fails → back to 0.5.2 with the backup set taken before
  (compose file and data), as the private notes describe.

### Non-goals

- No change to the gateway's code beyond the new test; the stdio backend stays stateless.
- Only the go-modules group: no other Dependabot pull request, and not the external pull request
  #31.
- No image signing or build provenance (F-039's non-goal).

### Tests

- AC-1 → `go.mod`/`go.sum` compared with the pull request's head (fetched, not merged); `go mod
  tidy` leaves no diff; `just check`; `just vulncheck`; after the push the CI run and `gh pr
  view 42` (state, merged or not, by whom it was closed).
- AC-2 → a Go test in `pkg/backend` that sends such a request over HTTP to the handler; red
  sample in a scratch copy without `WithStateLess(true)`.
- AC-3 → manual: read the entry against the criterion.
- AC-4 → the workflow run (step order in its log), `gh api` on the release (`immutable`,
  latest), `gh release verify v0.5.3`, `docker buildx imagetools inspect` for both tags.
- AC-5 → on the host with the operator's go: compose file, the container's image digest,
  `--version`, health; the public probes; the operator checks a Claude connection.

### Embedding

- **Checked 2026-12-11:** #42 still holds the three updates, its checks green. mcp-go runs only in
  the stdio backend (`pkg/backend/proxy.go`), which serves clients through mcp-go's Streamable
  HTTP server in stateless mode; the operator's own deployment fronts a URL upstream and does not
  run it. mcp-go 1.8.0's session rules — a POST without a session ID answered with 400, a
  terminated or unknown session refused, session owners — act through the session manager, and
  the stateless one accepts every request; owners apply only with `WithSessionOwner`, which the
  gateway does not set. Two changes reach clients: a protocol version in `_meta` the library does
  not know is answered with `UnsupportedProtocolVersionError`, as 2026-07-28 defines, and
  malformed parameters with "Invalid Params". The existing tests drive real HTTP sessions through
  the backend, but their client is mcp-go as well and does not notice whether the server is
  stateless (→ AC-2).
- **bbolt 1.5.1** changes the library too, not only the `cmd/bbolt` tool as the intake read the
  release notes: deleting a bucket with child buckets no longer skips some of them; log messages
  format errors with `%v`; the consistency check reports freed overflow pages. The gateway keeps
  one top-level bucket and never deletes buckets, so only the log format reaches it.
- **x/arch 0.34.0** reaches the build through sonic (gin's JSON), which uses only the x86
  instruction decoder; 0.34.0 changes the Go-syntax formatter and comments, not the decoder.
- **Touches:** `go.mod`, `go.sum`, `pkg/backend` (the new test), `CHANGELOG.md`; with the release
  `CLAUDE.md` (state: the public and deployed version); the private deployment notes and the host.
  The licences of the three modules do not change; `just check` runs the licence check.
- **F-039:** the release proves its AC-4 and the live half of its AC-5; F-039 is booked and
  closed with `/coding-kit:step-done` for F-039 after the release.
- No conflict with the goals, non-goals or an ADR.

### Open questions

None.

### Decisions

- 2026-12-11 — **F-044 ends with release 0.5.3 and its deployment** (operator, as recommended):
  the intake planned no release of its own, but F-039 can only be closed on a release published
  after the switch to immutable releases, and the new release path — changelog check before the
  build, immutable release, digest routine — should run for the first time without the pressure
  of a security fix.
- 2026-12-11 — **A test pins the stdio backend's stateless mode** (operator, as recommended): it
  is the reason mcp-go 1.8.0's session rules do not reach the gateway, and no existing test would
  notice it going.

## Plan

**Size:** M — few files and no product code, but it ends with a release along the new release
path and a deployment to the operator's own instance, each step acting on GitHub or the host.

**Approach:** take the modules over on `main`, pin the stateless mode with a test, then release
and deploy — each substep proven on what it acts on, the release on GitHub, the deployment on
the host and through the public address.
- **Taking over:** `go get` the versions the pull request's head names, then `go mod tidy`; the
  head is fetched into a local ref and compared with the result — `go.mod` and `go.sum` must not
  differ. This holds whatever `main` has moved since Dependabot's base.
- **The test** goes into a file of its own in `pkg/backend`, beside the protocol tests whose
  helpers it reuses: `proxy_protocol_test.go` is already past the 300-line target
  (`CODING-STANDARDS.md` §2). It sends an initialize and a follow-up request of a
  pre-2026-07-28 protocol over HTTP without a session ID and expects both served.
- **Release and deployment** follow `CONTRIBUTING.md`, Releases, and the private deployment
  notes as written in F-039, so this run is also their first test; anything that does not match
  the written steps is fixed in the docs in the same substep.
- **Rejected:**
  - Merging #42 on GitHub: the pull request is the notice, not the change (`CONTRIBUTING.md`).
  - Checking out `go.mod`/`go.sum` from the pull request: it would carry over whatever its base
    held; `go get` plus the comparison proves the same versions on today's `main`.
  - The test in `proxy_protocol_test.go`: the file would grow further past the target.
- **Detection:** no new module, tool or language — three version moves. No endpoint, no
  configuration.

### F-044a — The module updates, the stateless test and the changelog entry

- PR head fetched; `go get` of the three versions, `go mod tidy`; compared with the head.
- `pkg/backend/proxy_stateless_test.go`: the request without a session ID (AC-2); red sample in
  a scratch copy without `WithStateLess(true)`.
- `CHANGELOG.md` `[Unreleased]`: the "Changed" entry (AC-3).
- `just check`, `just vulncheck`.
- After the commit and the push (operator's go): CI green; #42 closed by Dependabot — if it is
  still open after Dependabot's run on the push, closed by hand with a comment naming the commit
  (operator's go).
- Proof: AC-1, AC-2, AC-3.

### F-044b — Release 0.5.3

- `just check-runtime-base`; a newer digest moves first, in a commit of its own (EC-3).
- `CHANGELOG.md`: `[Unreleased]` becomes `[0.5.3] — <date>` with a short introduction for
  operators; `CLAUDE.md`: v0.5.3 is public. `just release-notes 0.5.3`, `just check`.
- Release commit and push, annotated tag `v0.5.3` and its push — each with the operator's go.
- The workflow watched to the end; then the release (`immutable`, latest), `gh release verify
  v0.5.3`, and GHCR's two tags for both platforms.
- Proof: AC-4; the evidence for F-039's AC-4 and the live half of its AC-5.

### F-044c — Deployment of 0.5.3 to the own instance

- On the workstation: `gh release verify v0.5.3` and the digest of `0.5.3` from the registry.
- On the host, with the operator's go: compose file and data backed up, image line set to
  `0.5.3@<digest>`, `docker compose pull`, `docker compose up -d --wait`; the container's digest,
  `--version`, health; the public probes; the operator checks a Claude connection.
- The private notes (backup set, state) and their mirror of the compose file; `CLAUDE.md`: the
  deployment runs 0.5.3.
- Proof: AC-5. Then `/coding-kit:step-done` for F-039 books its closing.

## History

### F-044a — done 2026-12-11

**Implemented:** `go.mod` and `go.sum` take over the go-modules group pull request #42 — mcp-go
1.8.0, bbolt 1.5.1, x/arch 0.34.0 — through `go get` of those versions and `go mod tidy`, and
match its head (`4d58dec`) exactly; a second `go mod tidy` changes nothing.
`pkg/backend/proxy_stateless_test.go` speaks plain HTTP to the stdio backend's handler: an
`initialize` and a `ping` of protocol 2025-06-18 without a session ID must both be answered, and
the server must hand out no session ID. `CHANGELOG.md` `[Unreleased]` has a "Changed" entry for
the module updates.

AC-1 holds locally: the files match the pull request's head, `just check` is green, and `just
vulncheck` reports no problem beside the three reviewed go-jose findings. Its last part — CI on
the push and #42 closed — is booked with F-044b.

**Decisions:**
- The test reads the reply as plain JSON only: without notifications during the request the
  server answers in JSON, and a change would fail the test loudly (independent review: a branch
  for server-sent events never ran and went).
- The protocol header goes with every request, `initialize` included, where the server does not
  need it; the helper keeps to three parameters (`CODING-STANDARDS.md` §3) and uses the test's
  own context.

**Deviation from plan:**
- Two red samples instead of one, so that both of the test's assertions are seen failing:
  without `WithStateLess(true)` the test first fails on the session ID the server hands out, and
  only with that assertion taken out does it reach the refused follow-up request. The
  independent review held that the 400 was never seen red; rejected, as the second sample had
  shown it, and repeated with the final test — the evidence is now recorded here.

**Findings:** None.

### F-044b — done 2026-12-11

**Implemented:** Release 0.5.3, step by step along `CONTRIBUTING.md`, Releases: the runtime base
was current; `CHANGELOG.md` `[Unreleased]` became `[0.5.3] — 2026-12-11` with an introduction
for operators, and `CLAUDE.md` names v0.5.3 as public; `just release-notes 0.5.3` printed the
text the release carries, and `just check` was green. The release commit `8886118` and the
annotated tag `v0.5.3` went to GitHub; the release workflow checked the changelog before it built
anything, pushed the multi-arch image to GHCR and published the release, which GitHub made
immutable and attests. With it AC-1 is complete as well: CI was green on the takeover, and
Dependabot closed #42 itself.

**Decisions:**
- The release commit came before this booking, on the operator's word: the workflow reads the
  changelog section from the tagged commit, so it had to be on `main` before the tag; the
  booking follows in a commit of its own.

**Deviation from plan:** None — the written release steps matched; the docs needed no
correction.

**Findings:** None.

### F-044c — done 2026-12-11

**Implemented:** The operator's own deployment runs 0.5.3. On the workstation `gh release verify
v0.5.3` passed and the registry gave the digest of `0.5.3`; on the host the compose file and the
data directory were backed up, the image line moved from `0.5.2@sha256:3667b77a…` to
`0.5.3@sha256:026cbfa2…`, `docker compose pull` fetched the new image while 0.5.2 kept serving,
and `docker compose up -d --wait` recreated the container, which turned healthy within seconds.
The private deployment notes name 0.5.3 and the new backup set, their mirror of the compose file
is updated, and `CLAUDE.md` says the deployment runs 0.5.3.

**Decisions:** None beyond the plan.

**Deviation from plan:** None — the digest routine written in F-039c ran as written, its first
change of version.

**Findings:** None.
