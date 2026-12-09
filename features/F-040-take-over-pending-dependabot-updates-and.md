---
id: F-040
title: Take over pending Dependabot updates and name the scanned image
type: change
status: BACKLOG
size:
created: 2026-12-09
done:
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
- `scan-image.sh` names image and platform in the line that lists the scanned packages.

**Dependencies:** none.

**Still to analyse:** whether Dependabot closes #40 and #41 on its own after the push or needs a
rebase; whether the changelog needs an entry (CI-only actions and indirect modules — likely not).
