---
id: F-044
title: Take over the pending Go module updates from Dependabot
type: change
status: BACKLOG
size:
created: 2026-12-11
done:
depends-on:
superseded-by:
---

# F-044 — Take over the pending Go module updates from Dependabot

## Intake

**Problem:** Dependabot's go-modules group pull request #42 is open with three updates that carry
no advisory — `github.com/mark3labs/mcp-go` 1.7.0 → 1.8.0, `go.etcd.io/bbolt` 1.5.0 → 1.5.1 and
`golang.org/x/arch` 0.33.0 → 0.34.0 (state at intake, its CI green). F-042 kept them out of the
0.5.2 security release. Left alone, the distance to upstream grows week by week, and the next
security fix has to move many modules at once (F-036 moved 48).

**Goal:** `main` carries the module set of the go-modules group pull request as it stands at
build time, after a local check, and the gateway behaves as before — in particular the stdio
backend, whose MCP client and server come from mcp-go, still serves clients. What stays the
same: the data on disk, the configuration, and no release of its own — the updates ship with
the next regular release.

**Solution sketch:**
- Take over `go.mod`/`go.sum` from the pull request's head at build time on `main` as a commit
  of our own (`CONTRIBUTING.md`); Dependabot then closes the pull request itself.
- mcp-go 1.8.0 changes the behaviour of its Streamable HTTP server — among others a POST
  without a session ID is answered with `400`, a terminated or unknown session is refused, an
  unknown protocol version in `_meta` is answered with an error. The stdio backend
  (`pkg/backend`) serves clients through that server, so its tests and a check against a stdio
  upstream show whether clients still connect. Deployments with a URL upstream do not use it;
  the published image runs stdio upstreams only when built on with an interpreter.
- bbolt is the storage layer: its release notes name only changes to the `cmd/bbolt` tool;
  confirm that the library the gateway uses does not change.
- A changelog entry under `[Unreleased]` for what users of a stdio upstream may notice.
- Rejected: merging the pull request on GitHub (`CONTRIBUTING.md`: it is the notice, not the
  change). Taking only bbolt and x/arch — only if the check of mcp-go fails.

**Dependencies:** none.

**Still to analyse:** whether the group pull request has grown by build time and what that
brings; whether the tests cover the stdio backend with a real client session or a live check
through a stdio upstream is needed; which of mcp-go's server changes a user of a stdio upstream
can notice.
