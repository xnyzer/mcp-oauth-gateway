---
id: F-039
title: Protect main and the release tags with rulesets and immutable releases
type: change
status: BACKLOG
size:
created: 2026-12-09
done:
depends-on:
superseded-by:
---

# F-039 — Protect main and the release tags with rulesets and immutable releases

## Intake

**Problem:** `main` and the release tags `v*` are unprotected: force-pushing `main`, or deleting or
moving a published tag, is possible for anyone with push rights — the maintainer by mistake, a
leaked token, a tool with write access. Published releases can be changed as well (GitHub API,
2026-12-09: `immutable` is false for v0.5.1). The attack on Trivy's GitHub Action in March 2026
moved version tags to malicious commits; only the immutable release stayed untouched. These
features are free for public repositories; F-032 left them out because they change how the
maintainer pushes and tags.

**Goal:** `main` cannot be force-pushed or deleted, a release tag cannot be moved or deleted, and
a published release cannot be changed. What stays the same: the maintainer pushes to `main`
directly — no pull request required — and Dependabot and the release workflow keep working.

**Solution sketch:**
- A branch ruleset for `main` that blocks force-pushes and deletion, without required pull
  requests or checks.
- A tag ruleset for `v*` that blocks updates and deletion.
- Immutable releases switched on; the release workflow publishes a release in one step, which
  should stay compatible.
- Everything through the GitHub API with the operator's go, read back afterwards.

**Dependencies:** none.

**Still to analyse:** whether the rulesets need a bypass (release workflow, Dependabot, the
maintainer); how a broken release is fixed once its tag cannot move (a new patch release); a hint
for operators to pull the image by digest — GHCR tags stay movable, and immutable releases do
not protect them.
