---
id: F-047
title: Move the repository protection to the kit's rulesets
type: change
status: BACKLOG
size:
created: 2026-12-17
done:
depends-on:
superseded-by:
---

# F-047 — Move the repository protection to the kit's rulesets

## Intake

**Problem:** `main` and the release tags are protected by two rulesets the project set up
itself in F-039, `main` and `release tags`. The coding kit's repository protection owns only
rulesets with its own names (`coding-kit-default-branch`, `coding-kit-release-tags`): it reads
the project's pair as foreign, reports the protection as `partial` and asks again in every
conventions sync — deferred in the sync of 2026-12-17. Worse, it lists a foreign ruleset
without its state, so a ruleset left disabled after the emergency path goes unnoticed; the kit
restores only its own. The emergency path in `CONTRIBUTING.md` is kept by hand under the old
names.

**Goal:** The protection runs under the kit's two rulesets, so `/coding-kit:update-conventions`
checks it in every run and offers to restore a ruleset that differs or is disabled, and
`CONTRIBUTING.md` carries the kit's "Repository protection" section. What must stay the same:
the protection itself — the default branch cannot be deleted or force-pushed, `v*` tags cannot
be moved or deleted while creating one stays allowed, no bypass for anyone, immutable releases
stay on — and at no moment are the refs unprotected.

**Solution sketch:**
- Kit first, then the old pair: answer the repository protection question of the next
  conventions sync with yes — `repo-protection.sh apply` creates the kit's two rulesets and
  reads them back, and `repo-protection` goes into `OPTIONAL` — then delete `main` and
  `release tags`; `repo-protection.sh check` must then report `protection active` with no
  foreign ruleset left. For a short time both pairs hold, never neither.
- `CONTRIBUTING.md`: the kit block brings a "Repository protection" section with the emergency
  path and a sentence at the force-push in "Commit email policy". The project's "Releases"
  section ("What is protected", "When something goes wrong") overlaps; merge the two so the
  release-specific failure cases stay, and switch the four mentions of the old names.
- Texts that name no ruleset (`THREAT-MODEL.md`, `SECURITY.md`, `CHANGELOG.md`) stay; feature
  files such as F-039 and F-044 are records and stay as written.
- Rejected: declining the kit's protection for good with a `setting:repo-protection` row — no
  work, but no check of the rulesets either; keeping both pairs — duplicate rules and an
  emergency path with four switches.

**Dependencies:** none (builds on F-039, done).

**Still to analyse:**
- Whether the probe-tag proof of F-039 (AC-2, AC-3) is repeated against the kit's tag ruleset,
  or the read-back of `check` is enough.
- Whether the merged `CONTRIBUTING.md` takes the kit section and adds only the release cases,
  or keeps its own text as a registered deviation.
- Whether the change needs a changelog entry, since nothing changes for operators.
