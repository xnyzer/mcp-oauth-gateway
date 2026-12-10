---
id: F-040
title: Take over pending Dependabot updates and name the scanned image
type: change
status: DONE
size: S
created: 2026-12-09
done: 2026-12-10
depends-on:
superseded-by:
---

# F-040 — Take over pending Dependabot updates and name the scanned image

## Intake

**Problem:** Two Dependabot pull requests are waiting, both green in CI: #41 groups the action
updates — `jdx/mise-action` 5.3.0 → 5.5.0 in three places, CodeQL's `init` and `analyze` 4.39.4 →
4.39.5 — and is the first grouped action PR since F-032 pinned every action by commit; #40 moves
two indirect Go modules (`golang.org/x/sys` 0.50.0 → 0.51.0, `golang.org/x/tools` to 0.53.0).
Separately, `scripts/scan-image.sh` does not name the image it scanned: a CI log shows the
packages and the result, but which image the weekly scan of the latest release read follows only
from the workflow.

**Goal:** The updates of #40 and #41 are on `main`, taken over as `CONTRIBUTING.md` describes,
and both pull requests are closed; every scan names the image and platform it read. What stays
the same: the gateway's behaviour, the Go toolchain and the pinning rule.

**Solution sketch:**
- Take over the changes on `main` — the action pins exactly as Dependabot wrote them, commit SHA
  plus release comment; `go.mod` and `go.sum` from #40 — check locally, push; then see whether
  Dependabot closes both pull requests itself (F-032a: it does so when it rebases them).
- `scan-image.sh` names image and platform in the line that lists the scanned packages and in
  every failure message that names the image.

**Dependencies:** none.

**Still to analyse:** answered in the specification (EC-2, Decisions).

## Specification

### Acceptance criteria

- [x] AC-1 — Given Dependabot PRs #40 and #41, when F-040 is built, then `main` carries exactly
  their changes — `go.mod` and `go.sum` from #40, the five action pins from #41 as Dependabot
  wrote them (commit SHA plus release comment), each SHA checked against its release tag
  upstream — `just check` is green locally, and CI, vulncheck and CodeQL are green on the
  pushed commit. — proof: `git diff` against both PR heads is empty; `gh api` resolves v5.5.0 to
  `7e2b3c3` and the annotated v4.39.5 to `915412f`, the pinned SHAs; `go mod tidy -diff` is
  empty, `go mod verify` passes, `just check` is green; on `d018718` CI (`check`,
  `workflow-lint`, `image-build`), vulncheck (`govulncheck`, both `image-scan` jobs) and CodeQL
  succeeded (2026-12-10)
- [x] AC-2 — Given the push, when Dependabot has run on it, then #40 and #41 are closed and
  neither branch is merged — closed by Dependabot, or by hand with a pointer to the commit
  (EC-2). — proof: Dependabot closed #41 at 17:31:32 UTC and #40 at 17:31:55 UTC on 2026-12-10,
  about two minutes after the push, without merging, and deleted both branches
- [x] AC-3 — Given any image scan, when `scan-image.sh` lists the OS packages it read, then that
  line names the image as passed (e.g. `registry:ghcr.io/xnyzer/mcp-oauth-gateway:0.5.1`) and
  the platform; every failure message that names the image names the platform too. — proof:
  shellcheck clean; a stand-in for Grype ran all four outcomes; the logs on `d018718` read
  "OS packages scanned in docker:mcp-oauth-gateway:ci (linux/amd64): …" in `image-build` and
  "… in registry:ghcr.io/xnyzer/mcp-oauth-gateway:0.5.1 (linux/amd64)" and "(linux/arm64)" in
  the two `image-scan` jobs

### Edge cases

- EC-1 — Dependabot replaces #40 or #41 with a newer PR before the build (as #39 replaced #36 in
  F-036) → take over the newest PR instead and record it as a deviation.
- EC-2 — #40 or #41 is still open after Dependabot's run on the push (that Dependabot closes an
  action PR on its own has not been observed yet) → close it by hand with a comment naming the
  commit, on the operator's go; this marks only the releases already on `main` as proposed.

### Non-goals

- The external PR #31 — in no feature, left untouched.
- The image digest in the scan line — a release tag names the release, and reading the digest
  would tie the script to the layout of Grype's report.
- A check that the three Go pins name the same release → F-038.

### Tests

- AC-1 → `git diff` against each PR head is empty for the files taken over; `gh api` resolves
  each release tag to the pinned SHA; `go mod tidy -diff` is empty; `just check`; the CI,
  vulncheck and CodeQL runs on the full commit SHA.
- AC-2 → `gh pr view` for #40 and #41: closed, not merged, and by whom.
- AC-3 → `shellcheck scripts/scan-image.sh`; the logs of the push: the CI job `image-build`
  names `docker:mcp-oauth-gateway:ci (linux/amd64)`, the two `image-scan` jobs of vulncheck name
  `registry:ghcr.io/xnyzer/mcp-oauth-gateway:0.5.1` with their platform.

### Embedding

- Touches `go.mod`, `go.sum`, the workflows `ci.yml`, `codeql.yml` and `vulncheck.yml`, and
  `scripts/scan-image.sh`. Of the two modules only `golang.org/x/sys` is compiled into the
  binary; it ships with the next release. The gateway's behaviour, the Go toolchain and the
  pinning rule stay as they are.
- `CONTRIBUTING.md` ("Dependency updates") already describes this way of taking over updates;
  it needs no change.
- The push is the first time a grouped action PR is taken over on `main`: whether Dependabot
  closes #41 itself confirms or corrects the graph note that action PRs stay open until closed
  by hand.
- The vulncheck run on the push scans the 0.5.1 image. Should it find a fixable vulnerability,
  the line of AC-3 still prints (it comes before the count), and the finding is handled as
  `CONTRIBUTING.md` describes, outside F-040.
- No follow-up F-number.

### Open questions

None.

### Decisions

- 2026-12-10 — No `CHANGELOG.md` entry: neither module update fixes an advisory or changes
  behaviour, and the action pins and the scan line do not ship.

## Plan

**Size:** S — six files but about 15 changed lines, eleven of them copied from Dependabot; the only
open point is whether Dependabot closes #41 itself (EC-2), and the reach is CI plus two indirect
modules.

**Approach:**
- Before building, confirm that #40 and #41 are still Dependabot's newest PRs (EC-1).
- Copy `go.mod`, `go.sum` and the three workflow files from the PR heads onto `main` — the PR
  bases differ from `main` only in files the PRs do not touch — and prove with `git diff`
  against the heads that the copies equal the PRs' changes. Resolve the new release tags
  (`jdx/mise-action` v5.5.0, `github/codeql-action` v4.39.5) upstream and compare them with
  the pinned SHAs.
- `scan-image.sh`: the packages line reads "OS packages scanned in IMAGE (PLATFORM): …"; the
  three failure messages that name the image add the platform.
- Check locally: `go mod tidy -diff`, `go mod verify`, `shellcheck`, `just check`. No local
  image scan — Grype's database needs about 3.5 GB, and the push runs the scan in CI for both
  sources.
- One commit at `/step-done`; the push on the operator's word; then the runs on the full SHA
  and the PR states prove AC-1 to AC-3 and are booked, as in F-032.

## History

### F-040 — done 2026-12-10

**Implemented:** `go.mod` and `go.sum` come unchanged from the head of #40 (`golang.org/x/sys`
0.51.0, `golang.org/x/tools` 0.53.0), the three workflows from the head of #41
(`jdx/mise-action` v5.5.0, `github/codeql-action` v4.39.5); `git diff` against both heads is
empty. Each new SHA is the commit behind its release tag upstream — CodeQL's tag is annotated
and was resolved to its commit. `scripts/scan-image.sh` names the image as passed and the
platform in its packages line and in its three failure messages. Checked locally:
`go mod tidy -diff` is empty, `go mod verify` passes, `just check` is green, shellcheck is
clean, and a stand-in for Grype ran all four outcomes — a clean scan exits 0; no packages, a
fixable match and a missing count exit 1 — each line naming image and platform. The criteria
wait for the push: the runs on the pushed commit (AC-1, AC-3) and Dependabot's run (AC-2).

**Decisions:** none beyond the specification.

**Deviation from plan:** three commits instead of one — the module update, the action pins, and
the scan line with this entry — because `CODING-STANDARDS.md` §10 asks for one concern per
commit; each take-over can be reverted on its own.

**Findings:**
- EC-1 did not occur: #40 and #41 were still Dependabot's newest pull requests.
- The five shell scripts in `scripts/` are checked by shellcheck nowhere: F-013 kept it out of
  the workflow lint, and it is no project tool (here it ran once through `mise x`) → a
  candidate for `/add-feature`.
- Dependabot closes a grouped action PR itself once its updates are on `main` — #41 within two
  minutes of the push, as with the go-modules group; closing by hand is not needed.

**Closed 2026-12-10:** the runs after the push of `d018718` proved AC-1 and AC-3, and Dependabot's
closing of #40 and #41 proved AC-2; every criterion of F-040 holds.
