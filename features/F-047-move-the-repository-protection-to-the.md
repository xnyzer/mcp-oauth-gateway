---
id: F-047
title: Move the repository protection to the kit's rulesets
type: change
status: DONE
size: M
created: 2026-12-17
done: 2026-12-18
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
- Kit first, then the old pair: the plugin's `repo-protection.sh apply` creates the kit's two
  rulesets and reads them back; the old pair is deleted once they are proven; a conventions
  sync then takes the block `repo-protection` into `OPTIONAL`. For a short time both pairs
  hold, never neither.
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

## Specification

### Acceptance criteria

- [x] AC-1 — Given the repository, when the kit's `repo-protection.sh check` reads it, then
  `coding-kit-default-branch` and `coding-kit-release-tags` are `active`, immutable releases
  are `enabled`, the result is `protection active`, and no `other` line is left. Negative:
  before the change the same check reports `partial` with `other main` and
  `other release tags` (read 2026-12-17). — proof: `repo-protection.sh check` on 2026-12-17:
  before, `partial` with `other main` and `other release tags`; after the deletion,
  `coding-kit-default-branch` and `coding-kit-release-tags` `active`, `immutable-releases
  enabled`, `protection active`, no `other` line.
- [x] AC-2 — Given `main`, when GitHub's effective rules for the branch are read
  (`gh api repos/{owner}/{repo}/rules/branches/main`), then `deletion` and `non_fast_forward`
  apply, each from the ruleset ID of `coding-kit-default-branch` and from no other ruleset.
  Negative: before the change both come from the ruleset `main` (ID 29289875). — proof:
  `gh api …/rules/branches/main` on 2026-12-17: before, both rules from 29289875; with both
  pairs in force, from 29855323 and 29289875; after the deletion, `deletion` and
  `non_fast_forward` from 29855323 only — the ID of `coding-kit-default-branch` in
  `gh api …/rulesets`.
- [x] AC-3 — Given the kit's tag ruleset `active`, when it is switched to `disabled`, then
  `check` no longer reports `protection active` but names `coding-kit-release-tags` as
  differing in its enforcement; when `repo-protection.sh apply` runs, the ruleset is `active`
  again and `check` reports `protection active`. The step runs while the old pair still holds,
  so the tags are never unprotected. — proof: on 2026-12-17, while `main` and `release tags`
  still held, `coding-kit-release-tags` was switched to `disabled` through the API; `check`
  reported `differs enforcement=disabled` and `protection partial`; `apply` reported
  `updated coding-kit-release-tags` and `protection active`; a second `check` read `active`.
- [x] AC-4 — Given `CONTRIBUTING.md`, then it carries the kit's "Repository protection"
  section and its sentence at the force-push ("Commit email policy"), with `repo-protection`
  in `OPTIONAL` and the base set by the conventions sync; "Releases" points to that section
  and keeps only what is particular to this project (immutable releases after 0.5.2,
  `gh release verify`, image tags on GHCR not protected, the release failure cases, the API
  way to switch a ruleset); the failure cases name the kit's rulesets. Negative: no living doc
  names the old rulesets any more — a search for `` `main` ruleset ``, ``ruleset `main` `` and
  `` `release tags` `` outside `features/` finds nothing. — proof: on 2026-12-18
  `.claude/template-answers` reads `OPTIONAL=graphiti,repo-protection`; the conventions sync
  set the base of `CONTRIBUTING.md` with the kit's section, and `template-sync.sh status`
  reports the file as `extends` (registered); "Releases" points to "Repository protection",
  and its first failure case names `coding-kit-release-tags`; `git grep` for the three
  patterns outside `features/` and `.claude/template-base/` finds nothing; `just check` green.

### Edge cases

- EC-1 — `apply` fails or does not end with `protection active` → nothing is deleted, the old
  pair keeps protecting; stop and report.
- EC-2 — Deleting an old ruleset fails (API error, missing permission) → the kit pair already
  protects; `check` lists the old one as `other` until a retry succeeds.
- EC-3 — A release tag is pushed during the switch → protected by whichever pair holds;
  creating a tag stays allowed by both.
- EC-4 — GitHub returns the tag ruleset's `update` rule without its parameter (seen in F-039)
  → `check` compares rule types only; not a finding.
- EC-5 — The AC-3 sequence breaks off between disabling and `apply` → the old pair still
  protects the tags; switch the kit ruleset back on through the API (`CONTRIBUTING.md`) and
  read it back before anything else.

### Non-goals

- No change to what is protected: no new rules, no required pull requests or status checks.
- No probe push to `main` or a `v*` tag: AC-2 and AC-3 read GitHub's own evaluation and the
  kit's detection instead; F-039 proved the same rule types against a probe tag.
- No change to records (F-039, F-044) and no `CHANGELOG.md` entry: nothing changes for
  operators.

### Tests

- AC-1 → `repo-protection.sh check`, output before and after.
- AC-2 → `gh api repos/{owner}/{repo}/rules/branches/main`, rule types and ruleset IDs compared
  with the IDs from `gh api repos/{owner}/{repo}/rulesets`.
- AC-3 → the sequence disable → `check` → `apply` → `check`, each output recorded.
- AC-4 → the search over the living docs; `just check` green.

### Embedding

- Touches: the repository settings on GitHub (two rulesets created, two deleted),
  `.claude/template-answers` (`OPTIONAL`), `CONTRIBUTING.md` and its base in
  `.claude/template-base/`, and the registry row of `CONTRIBUTING.md`, whose reason names the
  "Releases" section and what protects `main` — the first three through one
  `/coding-kit:update-conventions` run.
- Unchanged: `THREAT-MODEL.md`, `SECURITY.md`, `CHANGELOG.md` and `README.md` name no
  ruleset.
- Afterwards a conventions sync no longer asks about the protection and offers to restore a
  kit ruleset that differs or is disabled.
- No follow-up number.

### Open questions

None.

### Decisions

- 2026-12-17 — Proof by reading GitHub's evaluation and by the kit's own detection of a
  disabled ruleset. Recommendation was a probe tag whose deletion is refused; decided without
  any probe push.
- 2026-12-17 — The kit's "Repository protection" section is the home of the protection and
  the emergency path; "Releases" keeps the project-specific facts and the release failure
  cases.
- 2026-12-17 — The old pair is deleted once the kit pair is proven active, not left disabled;
  its settings stay on record in F-039.
- 2026-12-17 — No `CHANGELOG.md` entry.

## Plan

**Size:** M — little effort (one doc file and the repository settings), but open points at
intake and a security setting of the repository.

**Approach:** The protection moves on GitHub first, and the docs follow through the
conventions sync. The plugin's `repo-protection.sh apply` creates the kit's two rulesets next
to the old pair; they are proven (AC-2, AC-3) while the old pair still holds, and only then is
the old pair deleted. A conventions sync afterwards finds the protection `active` and offers the
block `repo-protection`, which brings the kit's section into `CONTRIBUTING.md` together with its
base; "Releases" is then cut down to what is particular to this project. Rejected: the whole
switch inside one conventions sync — the sync asks about the protection before it merges and
never deletes a foreign ruleset, so proof and deletion would fall in the middle of it; editing
the block and `OPTIONAL` by hand — that skips the base the sync sets.

### F-047a — Kit rulesets set up and proven, old pair deleted

- `repo-protection.sh apply`, with the operator's go → both kit rulesets created and read back;
  `check` → the kit pair `active`, the old pair listed as `other` (anything else: EC-1, stop).
- AC-3 while the old pair holds: `coding-kit-release-tags` switched to `disabled` through the
  API → `check` names it as differing → `apply` → `check` reports `protection active`.
- The rulesets `main` and `release tags` deleted through the API, each with the operator's go →
  `check` without `other` lines (AC-1); the effective rules of `main` only from
  `coding-kit-default-branch` (AC-2).
- No repository file changes besides this feature file. Fulfils AC-1, AC-2, AC-3.

### F-047b — CONTRIBUTING.md onto the kit's section

- `/coding-kit:update-conventions`: protection `active` without the block → the block
  `repo-protection` into `OPTIONAL`; the merge of `CONTRIBUTING.md` conflicts at the force-push
  sentence → the kit's sentence; the section "Repository protection" arrives; the base is set.
- "Releases": "What is protected" points to "Repository protection" and keeps immutable
  releases after 0.5.2, `gh release verify` and the unprotected image tags on GHCR; the failure
  cases name `coding-kit-release-tags` and `coding-kit-default-branch`; the history case points
  to the emergency path; the API way to switch a ruleset stays.
- The registry row of `CONTRIBUTING.md` brought to the new state.
- The search for the old names (AC-4), `just check` green. Fulfils AC-4.

**Detection:** no new framework, dependency, language or tool — skipped.
**Endpoints, config, dependencies:** none.

## History

### F-047a — done 2026-12-17

**Implemented:** The plugin's `repo-protection.sh apply` created `coding-kit-default-branch`
(ID 29855323: `~DEFAULT_BRANCH`, `deletion`, `non_fast_forward`) and `coding-kit-release-tags`
(ID 29855325: `refs/tags/v*`, `deletion`, `update`), both `active` without bypass actors and
read back — the same settings as the old pair. With both pairs in force, the AC-3 sequence ran
on the kit's tag ruleset. Then the old rulesets `main` (29289875) and `release tags`
(29290512) were deleted through the API; their settings stay on record in F-039. Immutable
releases were on already and stay on; the 14 release tags on GitHub are unchanged. No
repository file changed — `CONTRIBUTING.md` names the old rulesets until F-047b.

**Decisions:** Each change on GitHub ran with the operator's go: creating the kit pair, the
AC-3 sequence, and each deletion. The deletion ran only behind a `check` that read the kit
pair `active` (EC-1), so the refs were never unprotected.

**Deviation from plan:** none.

**Findings:** none; the independent review had none either.

### F-047b — done 2026-12-18

**Implemented:** A conventions sync took the block `repo-protection` into `OPTIONAL` and merged
`CONTRIBUTING.md` three-way. At the force-push in "Commit email policy" the kit's sentence
replaced the pointer to the deleted `main` ruleset, and the section "Repository protection" with
the emergency path arrived between "Code style" and "Pull requests"; the sync set the file's
base. In "Releases", "What is protected" now points to that section and keeps what only this
project has: releases immutable after 0.5.2, `gh release verify`, and the unprotected image tags
on GHCR. The first failure case names `coding-kit-release-tags`; the history case points to the
emergency path instead of describing it again. The registry row of `CONTRIBUTING.md` describes
the new "Releases". The file now only adds to the template (`extends`).

**Decisions:** The operator answered the sync's commit question with no, so the sync and the
rework land in one commit. The kit's sentence that releases are immutable "since the protection
was set up" stays as the template words it; the precise statement (after 0.5.2) is in "Releases".

**Deviation from plan:** The conventions sync ran on the operator's own call, since the kit
reserves it for the operator; the content is as planned.

**Findings:** From the independent review: the history case said to switch
`coding-kit-release-tags` off only when tags must move, while the kit's emergency path says a
history rewrite needs both rulesets — two instructions for one emergency. The case now only
points to the emergency path, and the registry row names it again.
