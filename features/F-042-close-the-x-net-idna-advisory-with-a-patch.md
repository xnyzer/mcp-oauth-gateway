---
id: F-042
title: Close the x/net IDNA advisory with a patch release
type: fix
status: BACKLOG
size:
created: 2026-12-10
done:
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
- Raise `golang.org/x/net` to its current release (v0.65.0 at intake; the fix is in v0.64.0),
  then `go mod tidy`; if Dependabot proposes it first, take that pull request over on `main`
  (`CONTRIBUTING.md`).
- A Security entry for 0.5.2 in `CHANGELOG.md`: who is affected (built-in ACME) and that
  upgrading is all it takes.
- Release 0.5.2 the usual way: `just check-runtime-base`, tag, release workflow. vulncheck stays
  red until F-043 because of the go-jose findings; the release workflow does not depend on it.

**Dependencies:** none.

**Still to analyse:** whether `pkg/auth` or gin's HTTP/2 path reach other symbols the advisory
names; whether the project should publish a security advisory of its own; whether and when the
live deployment moves to 0.5.2 (`docs/VERIFICATION.md`).
