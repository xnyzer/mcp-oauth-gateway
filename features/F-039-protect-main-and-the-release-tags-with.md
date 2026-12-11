---
id: F-039
title: Protect main and the release tags with rulesets and immutable releases
type: change
status: DONE
size: M
created: 2026-12-09
done: 2026-12-11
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
- Immutable releases switched on; the release workflow creates each release as a draft and
  then publishes it, the order GitHub recommends for immutable releases, so it stays
  compatible.
- Everything through the GitHub API with the operator's go, read back afterwards; no bypass.
- The release workflow checks the changelog section before it publishes anything; a release
  guide in `CONTRIBUTING.md`; operators pin the image by digest, the own deployment included.

**Dependencies:** none.

**Analysed (2026-12-11):** no bypass for anyone — the emergency path is switching a ruleset off
for the duration; a broken release is fixed forward with a new patch release; operators pin the
image by version and digest. Details in the Specification.

## Specification

### Acceptance criteria

- [x] AC-1 — Given the repository's rulesets, when they are read through the GitHub API, then a
  branch ruleset applies to `main` (`~DEFAULT_BRANCH`), enforcement `active`, no bypass actors,
  with exactly the rules `deletion` and `non_fast_forward` — no pull request and no status-check
  rule. A push that rewinds `main` by one commit is refused by GitHub, and the next ordinary push
  to `main` goes through. Before F-039 the repository has no ruleset (read 2026-12-11).
  — proof: the ruleset `main` read back on 2026-12-11 — `active`, no bypass actors,
  `~DEFAULT_BRANCH`, the rules `deletion` and `non_fast_forward`, `current_user_can_bypass:
  never`; `rules/branches/main` lists exactly these two; a push rewinding `main` from `5500a61` to
  `f83cba0` was refused (GH013 "Cannot force-push to this branch") and `main` stayed on
  `5500a61`; the next ordinary push, `5500a61..b2aeffd`, went through
- [x] AC-2 — Given the repository's rulesets, when they are read through the API, then a tag
  ruleset applies to `refs/tags/v*`, enforcement `active`, no bypass actors, with the rules
  `deletion` and `update`; creating a tag stays allowed. On a probe tag `v-ruleset-probe` (it
  matches `v*`, not the release trigger `v*.*.*`), pushing it succeeds, moving it to another
  commit is refused, and deleting it is refused. — proof: the ruleset `release tags` read back on
  2026-12-11 — `active`, no bypass actors, `refs/tags/v*`, the rules `deletion` and `update`,
  `current_user_can_bypass: never`; the probe tag `v-ruleset-probe` on `5500a61`: the push
  created it, moving it to `f83cba0` was refused (GH013 "Cannot update this protected ref"),
  deleting it was refused (GH013 "Cannot delete this tag"), and it stayed on `5500a61`
- [x] AC-3 — Given the emergency path that `CONTRIBUTING.md` describes, when it is followed on
  the probe tag — the tag ruleset switched to `disabled`, the probe deleted, the ruleset switched
  back to `active` — then the probe is gone, the ruleset reads `active` again with its rules
  unchanged, and the eleven release tags `v0.1.0` to `v0.5.2` still point at their commits.
  — proof: on 2026-12-11 (F-039a) the ruleset `release tags` was switched to `disabled`, the
  probe deleted, the ruleset switched back to `active` and read back with target and rules
  unchanged; `git ls-remote --tags` matched the record taken before the step — `v0.1.0` to
  `v0.5.2`, no probe; `CONTRIBUTING.md`, Releases, describes this path
- [x] AC-4 — Given immutable releases switched on (`enabled: true`, read back through the API),
  when the next release is published by the release workflow, then the workflow finishes green
  without a change to how it creates the release, the release reads `immutable: true`, and
  `gh release verify` passes for its tag; for `v0.5.2`, published before, it fails, as
  immutability applies only to releases published after the switch. — proof: immutable releases
  read `enabled: true` (F-039a); release 0.5.3, published by the release workflow on 2026-12-11
  (F-044b), ran green with the same pinned release action, which creates a draft and publishes
  it; `v0.5.3` reads `immutable: true`; `gh release verify v0.5.3` passes ("Release v0.5.3
  verified"), for `v0.5.2` it fails ("no attestations", exit 1)
- [x] AC-5 — Given a tag whose commit has no `CHANGELOG.md` section for its version, when the
  release workflow runs, then it stops before it logs in to GHCR or builds — no image and no
  release are published. The same check runs locally before tagging; it passes for a version
  that has a section and fails, naming the version, for one that has none. — proof:
  `release.yml` runs `scripts/release-notes.sh` as step 4, right after the runtime-base check
  and before QEMU, Buildx, the GHCR login and the build — the run on `v0.5.3` shows that order
  and was green; a tag without its section stops there: the step, run locally as the runner
  runs it, failed with exit 1 naming the version, and the red samples in scratch copies failed
  (F-039b); `just release-notes` passes for 0.5.2 and 0.5.3 and fails for 9.9.9, naming it
- [x] AC-6 — Given `CONTRIBUTING.md`, when it is read, then a section "Releases" says how a
  release is cut (changelog section, runtime base current, the local checks, annotated tag, the
  workflow, `gh release verify`), that `main` and the `v*` tags are protected without exception
  and releases are immutable, and what to do when it goes wrong: a release workflow that failed
  before anything was published (EC-1), a published release that is broken (EC-3), and history
  that must be rewritten (EC-4). The commit-email section's note on scrubbing history points
  there. — proof: `CONTRIBUTING.md`, Releases, read against the criterion: the four steps
  (changelog section with `just release-notes`, `just check` and `just check-runtime-base`,
  annotated tag, workflow and `gh release verify`), what is protected, and the items for a
  release that failed before publishing, an image without a release, a broken release and
  rewritten history; the note in Commit email policy points there
- [x] AC-7 — Given `README.md` (Upgrades) and `docker-compose.example.yml`, when they are read,
  then they show the image pinned by version and digest (`…:<version>@sha256:<digest>`), say why
  — the image tags on GHCR can be moved, a digest cannot — and how to read the digest of a
  version. `SECURITY.md` and `THREAT-MODEL.md` name the protected refs and immutable releases
  beside the other supply-chain measures, and `CHANGELOG.md` `[Unreleased]` has a Security entry
  for operators. — proof: `README.md` (Upgrades) and `docker-compose.example.yml` read against
  the criterion; `docker pull` of `0.5.2@<index digest>` succeeded, `docker compose config` read
  the example's image line with real values, a digest from another image failed ("not found");
  `SECURITY.md` (Supported versions), `THREAT-MODEL.md` (Notable caveats) and `CHANGELOG.md`
  `[Unreleased]` Security read
- [x] AC-8 — Given the operator's own deployment, when its compose file is read and the gateway
  is redeployed, then the image is pinned by version and digest, the running container's image
  has that digest, the gateway turns healthy, and the private deployment notes describe the
  update routine with the digest. — proof: on 2026-12-11 the compose file on the
  host names `ghcr.io/xnyzer/mcp-oauth-gateway:0.5.2@sha256:3667b77a6d47ce6e47099d5f3e79b3e475ea4b811fe75b0c9f4e048cd8b1ae1f`,
  the digest of the multi-arch index GHCR serves for 0.5.2 (`docker buildx imagetools
  inspect`); `docker compose pull` resolved it and `docker compose up -d --wait` recreated the
  container, which reported healthy; the running container's image is that digest and reports
  v0.5.2; through the public address `/healthz` answered 200 and `/mcp` without a token 401;
  the private deployment notes describe the update with the digest, their `sed` line tested on
  a copy of the compose file

### Edge cases

- EC-1 — The release workflow fails before anything is published (runtime base outdated, no
  changelog section, registry unreachable) → a transient cause: re-run the workflow. A cause
  that needs a change: switch the tag ruleset off, delete the tag, switch the ruleset on and
  read it back, then fix on `main` and tag again — creating a tag needs no switch; on the
  maintainer's word (the F-042 rule, now with the ruleset step).
- EC-2 — The image is on GHCR, but the GitHub release failed → re-run the failed job; if the
  cause needs a code change, fix forward with the next patch version — something was published,
  so the tag stays.
- EC-3 — A published release turns out broken → fix forward with a new patch release; the
  broken release's notes (still editable on an immutable release) get a line pointing to the
  fix. The release is not deleted: its tag name could never be used again.
- EC-4 — History must be rewritten after a leak (`git filter-repo`, `CONTRIBUTING.md`) → switch
  the `main` ruleset off for the force-push, switch it on and read it back; the same for the
  tag ruleset if a tag must move.
- EC-5 — Deleting `main` → GitHub refuses to delete the default branch anyway; the `deletion`
  rule is a second layer, so there is no red sample for it — the probe tag covers deletion.

### Non-goals

- No required pull requests, reviews or status checks on `main`: the maintainer keeps pushing
  directly (goal of the intake).
- The releases `v0.1.0` to `v0.5.2` stay mutable: immutability applies only to future releases,
  and recreating them would change their dates and notify watchers. The tag ruleset protects
  their tags.
- No image signing or build provenance on GHCR (cosign, attestations): the GHCR tags stay
  movable, and the digest pin is the answer here; a possible follow-up of its own.
- No signed commits or tags.

### Tests

- AC-1 → `gh api` on the ruleset and on the rules for `main` (read back); red sample: a push
  that rewinds `main` by one commit is refused (if it is not, `main` is pushed back at once);
  the next ordinary push, the docs commit, goes through.
- AC-2 → `gh api` read back; red sample on the probe tag: push (allowed), move and delete
  (both refused).
- AC-3 → the emergency path on the probe tag, then the ruleset read back and `git ls-remote
  --tags` against the tags before.
- AC-4 → `gh api` on the setting now; at the next release: `immutable` on the release, `gh
  release verify <tag>` (passes), and against `v0.5.2` (fails); the workflow run green.
- AC-5 → the local check against a version with a section (passes) and in a scratch copy of
  `CHANGELOG.md` without it (fails, names the version); the workflow's step order read; the
  next release runs through the same check.
- AC-6, AC-7 → manual: read the sections against the criteria.
- AC-8 → on the host, with the operator's go: digest in the compose file, the running image's
  digest, health status.

### Embedding

- **Checked 2026-12-11:** the repository has no ruleset and no branch protection; immutable
  releases are off; all eleven releases read `immutable: false`; the only remote tags are
  `v0.1.0` to `v0.5.2`. GitHub's documentation: immutable releases lock the tag and the assets
  of releases published after the switch; title and notes stay editable; each gets a release
  attestation that `gh release verify` checks. The pinned `softprops/action-gh-release` (v3.0.5)
  creates a release as a draft and then publishes it — the order GitHub recommends for immutable
  releases (read in its source at the pinned commit). The release workflow never creates or
  moves a tag.
- **Unaffected:** Dependabot, CI, CodeQL and `vulncheck` never write to `main` or to tags; their
  workflows only read. A pull request merged on GitHub (external contributions) lands as a new
  commit, which the rules allow.
- **What it does not stop:** a token with admin rights can switch the rulesets and the setting
  off; the GHCR image tags stay movable (AC-7). It stops mistakes, a compromised action in the
  release workflow, and tokens without admin rights.
- **Changes with it:** the F-042 rule for a failed release (re-tag before anything is
  published) needs the ruleset step (EC-1); the `CONTRIBUTING.md` note on scrubbing history
  needs it too (EC-4).
- **Touches:** repository settings (two rulesets, immutable releases — each through the API with
  the operator's go, read back), `.github/workflows/release.yml`, the changelog check (script and
  just recipe), `CONTRIBUTING.md`, `README.md`, `docker-compose.example.yml`, `SECURITY.md`,
  `THREAT-MODEL.md`, `CHANGELOG.md`, `.claude/convention-overrides.md` (rows for `CONTRIBUTING.md`
  and the `justfile`), and the private deployment notes and host (AC-8).
- **Closing:** AC-4 needs the next release; F-039 stays `IN-PROGRESS` until then. If F-044 ends
  with a release, that release proves it.
- **Template:** the kit sets up repository settings but has no rulesets or immutable releases —
  a proposal to the template (`propose-to-template`) once they run.
- No conflict with the goals, non-goals or an ADR.

### Open questions

None.

### Decisions

- 2026-12-11 — **No bypass** (operator, as recommended): a bypass holds for a person whatever
  token they use, so an admin bypass would let a mistake or a stolen token of the maintainer
  through without a prompt; only workflows would be stopped. The emergency path is switching a
  ruleset off for the duration — a deliberate, audited step.
- 2026-12-11 — **Live red samples** (operator, as recommended): a rewind of `main` and a probe
  tag, instead of reading the settings back alone — the F-029 lesson that a check must look at
  what actually happens. The probe's cleanup rehearses the emergency path (AC-3).
- 2026-12-11 — **F-039 closes with the next release** (operator, as recommended): immutability
  can only be shown on a release published after the switch.
- 2026-12-11 — **In scope as well** (operator): the changelog check before the build (AC-5),
  the release guide (AC-6), the digest hint (AC-7) and the operator's own deployment pinned by
  digest (AC-8).
- 2026-12-11 — **A tag ruleset as well as immutable releases** (Claude's proposal): immutability
  protects only releases published after the switch; the ruleset protects the eleven existing
  tags and a new tag in the minutes before its release is published.
- 2026-12-11 — **Creating tags stays unrestricted** (Claude's proposal): tagging is the normal
  release step of the single maintainer, and the only workflow with write access never creates
  a tag; a creation rule would only add a bypass for the maintainer.

## Plan

**Size:** M — about ten files with small changes and no product code, but it changes repository
settings and the release routine, several steps act on GitHub and the host, and the last
criterion can only be proven by the next release.

**Approach:** settings first, each proven on what GitHub actually does; then the release
workflow and the docs; then the own deployment. F-039 stays `IN-PROGRESS` after F-039c until the
next release proves AC-4 and the live half of AC-5; that booking closes it.
- **Settings** through `gh api` with the operator's go per call, each read back. The rulesets
  get names that say what they protect (`main`, `release tags`).
- **Red samples on the live repository**, each with the operator's go: a rewind of `main` with
  `--force-with-lease` on the current head (refused; if accepted, `main` is pushed back at
  once); the probe tag `v-ruleset-probe` on the current head — it matches `v*` but not the
  release trigger `v*.*.*`, and no other workflow runs on tags.
- **The changelog check becomes a script** (`scripts/release-notes.sh`, the workflow's `awk`
  unchanged): the workflow and a just recipe run the same code, so the red sample tests what the
  release runs, and the maintainer sees the release text before tagging.
- **Rejected:**
  - The rulesets as JSON files in the repository: a second home for the settings that drifts
    unless a check compares it with GitHub — upkeep for settings that rarely change.
    `CONTRIBUTING.md` names the rules; the API is the source.
  - A bypass for the maintainer (Decisions).
  - Only reordering the workflow steps, without a script: the check could not run before
    tagging, and its red sample would test a copy.
- **Detection:** no new tool, language or dependency — a POSIX shell script beside the existing
  ones (F-041 brings shellcheck to all of them). No endpoint, no configuration.

### F-039a — Rulesets and immutable releases

- Remote tags recorded (`git ls-remote --tags`), for AC-3.
- Branch ruleset `main`: target `branch`, `~DEFAULT_BRANCH`, enforcement `active`, no bypass
  actors, rules `deletion` and `non_fast_forward` → read back (`rulesets/<id>` and
  `rules/branches/main`).
- Red sample: the rewind of `main` refused.
- Tag ruleset `release tags`: target `tag`, `refs/tags/v*`, `active`, no bypass actors, rules
  `deletion` and `update` → read back.
- Probe tag: push (allowed), move and delete (both refused); then the emergency path — ruleset
  `disabled`, probe deleted on GitHub and locally, ruleset `active`, read back, tags compared
  with the record.
- Immutable releases on (`PUT …/immutable-releases`) → read back; `gh release verify v0.5.2`
  fails (the negative half of AC-4).
- Proof: AC-1 (the ordinary push is the next commit), AC-2, AC-3; AC-4 in part.

### F-039b — Changelog check in the release workflow, and the docs

- `scripts/release-notes.sh VERSION`: prints the `CHANGELOG.md` section of that version, fails
  naming the version when there is none; `just release-notes VERSION`.
- `release.yml`: the step runs the script right after the runtime-base check, before QEMU,
  Buildx, the GHCR login and the build.
- `CONTRIBUTING.md`: a section "Releases" (AC-6); the scrubbing note in "Commit email policy"
  points there.
- `README.md` (Upgrades) and `docker-compose.example.yml`: version and digest, why, and how to
  read the digest — the command checked against the published 0.5.2 image.
- `SECURITY.md`, `THREAT-MODEL.md`: protected refs and immutable releases among the supply-chain
  measures; `CHANGELOG.md` `[Unreleased]`: a Security entry for operators.
- `.claude/convention-overrides.md`: the rows for `CONTRIBUTING.md` and the `justfile` name the
  additions ("Since" unchanged).
- Proof: AC-5 locally — the recipe against `0.5.2` (passes) and against a scratch copy of
  `CHANGELOG.md` without that section (fails, names the version); the step order read;
  actionlint at the pin CI uses; AC-6, AC-7 read; `just check` green.

### F-039c — The own deployment pinned by digest

- The digest of `0.5.2` read from GHCR and compared with the running container's image.
- On the host, each step with the operator's go: compose file backed up, the image line set to
  version and digest, `docker compose up -d`, health checked; the running image's digest
  compared again.
- The private deployment notes: the update routine with the digest.
- Proof: AC-8.

### Closing — at the next release

- The release workflow green with the new step order (AC-5 live), the release `immutable: true`,
  `gh release verify` passes (AC-4). Booked with `/step-done`; F-039 becomes `DONE`.

## History

### F-039a — done 2026-12-11

**Implemented:** Two rulesets created through the GitHub API and read back: `main` (ID
29289875) on the default branch with the rules `deletion` and `non_fast_forward`, and
`release tags` (ID 29290512) on `refs/tags/v*` with `deletion` and `update`; both `active`,
without bypass actors, and GitHub reports `current_user_can_bypass: never` for the maintainer.
Immutable releases are on (`enabled: true`). The red samples ran on the live repository: the
rewind of `main` and the move and deletion of the probe tag `v-ruleset-probe` were refused.
The emergency path followed — `release tags` switched to `disabled`, the probe deleted, the
ruleset switched back to `active` and read back with its rules unchanged — and left the remote
tags exactly as recorded before the step: `v0.1.0` to `v0.5.2`, no probe.

AC-3 stays open although its run is proven: the criterion names the path as `CONTRIBUTING.md`
describes it, and that text comes with F-039b, which checks AC-3 off. AC-4 in part: the
setting reads `enabled: true`, `gh release verify v0.5.2` fails ("no attestations for tag
v0.5.2", exit 1), and every release published before reads `immutable: false`; the positive
half needs the next release.

**Decisions:**
- The commands that Claude Code's permission check refuses — a force-push to a tag and the
  deletion of a remote tag — ran in the operator's terminal after the operator's go, not through
  another route such as the Git references API: going around the check would defeat it. Claude
  read every result back with `git ls-remote`.

**Deviation from plan:**
- The probe tag's move, its refused deletion and its deletion in the emergency path were run by
  the operator, not by Claude (Decisions).
- The first rewind attempt never reached GitHub: in zsh, `:r` after a variable is a modifier,
  so the refspec arrived garbled and git stopped locally; repeated with the variable in braces.
- The probe was a lightweight tag; the plan did not say which kind.

**Findings:**
- The `v*` tags were unprotected only while the probe was deleted; with the steps following
  each other, the emergency path takes about a minute.
- GitHub returns the `update` rule of a tag ruleset without its parameter
  (`update_allows_fetch_and_merge`) when it is read back; the red sample shows that it blocks
  updates.
- The two pitfalls — zsh's `:r` modifier in a refspec, and Claude Code refusing tag
  force-pushes and tag deletions — are in the knowledge graph.

### F-039b — done 2026-12-11

**Implemented:** `scripts/release-notes.sh VERSION` prints the `CHANGELOG.md` section of a
version and fails, naming the version, when there is none — also when the section holds only
blank lines or the version is not SemVer; `just release-notes VERSION` runs it before tagging.
`release.yml` runs it right after the runtime-base check, before QEMU, Buildx, the GHCR login
and the build, and writes the text to the runner's temp directory, where the release step
reads it. `CONTRIBUTING.md` has a section "Releases": the four steps of a release, what the
rulesets and immutable releases protect, what to do when a release goes wrong, and how a
ruleset is switched; the scrubbing note in "Commit email policy" points there. `README.md`
(Upgrades) and `docker-compose.example.yml` pin the image by version and digest and say how to
read the digest; `setup.sh` names the digest among the placeholders. `SECURITY.md`,
`THREAT-MODEL.md` and `CHANGELOG.md` `[Unreleased]` (Security) name the protected refs and
immutable releases.

Proven locally (AC-5, local half): the script's text for 0.5.2 equals the old workflow step's
except for one trailing blank line; the workflow line run with `bash -e` gives 29 lines for
`v0.5.2` and exit 1 naming 9.9.9 for `v9.9.9`; red samples in scratch copies — the 0.5.2
heading removed, a section of blank lines, only a `0.5.20` heading, malformed versions, a
missing file — all fail with their reason, and without the blank-section guard the blank
section passes; actionlint at CI's pin green. The live half of AC-5 comes with the next
release.

**Decisions:**
- The release text goes to `$RUNNER_TEMP`, not the workspace: the check now runs before the
  build, and the `Dockerfile` copies the whole context (`COPY ./ /app`, no `.dockerignore`), so
  a file in the workspace would enter the builder.
- The script is stricter than the step it replaces: a section of blank lines fails, and the
  version must be SemVer before it reaches `awk`. The step's own `::error::` annotation goes;
  the script's message names the version in the log.
- From the independent review: (1) in the emergency path for a failed release the tag ruleset
  is switched on again right after the deletion — creating a tag needs no switch — so the tags
  are unprotected for one step only; EC-1 says so now. (2) The "history must be rewritten" item
  names the tag ruleset as well, and that the tag of an immutable release cannot move even with
  the ruleset off. (3) The changelog entry no longer overclaims: title and notes stay editable,
  and the protection is the rulesets'.

**Deviation from plan:**
- Beyond the plan: `setup.sh` names the digest among the placeholders, and `THREAT-MODEL.md`
  says the GHCR tags stay movable.
- AC-5 stays open until the next release runs the new step order (Closing).

**Findings:** None.

### F-039c — done 2026-12-11

**Implemented:** The operator's own deployment pins the gateway image by version and digest:
its compose file names `0.5.2@sha256:3667b77a…`, the digest GHCR serves for 0.5.2 — the image
the container already ran, so the binary did not change. The compose file was backed up first;
`docker compose pull` confirmed the digest against GHCR, and `docker compose up -d --wait`
recreated the container, which turned healthy within seconds. The private deployment notes
have the new routine: on the workstation, verify the release's attestation and read the new
version's digest from the registry; on the host, set version and digest with one `sed` line and
start with `--wait`. Their local mirror of the compose file is updated.

**Decisions:**
- The digest stays (operator, after asking whether it must always be used from now on): only
  the image line carries it, every command besides the update stays the same, and an update
  costs one extra command — reading the digest.
- Only the compose file was backed up, not the data directory: the image did not change
  (operator, as proposed).
- The digest is read from the registry on the workstation, never taken from the host — the host
  would only confirm its own state.

**Deviation from plan:**
- The routine starts with `docker compose up -d --wait` instead of `up -d` and a separate status
  check: Compose itself waits until the container is healthy.
- A flaw in the new routine, found while re-reading: it put the digest after `sha256:`, although
  the digest command prints it with that prefix; the `sed` line now takes the output unchanged,
  tested on a copy of the compose file.
- From the independent review: (1) the header comment of the compose file still named v0.5.1,
  stale since the 0.5.2 deployment; it now names no version and points to the image line, so it
  cannot go stale again — changed on the host (comment only, no restart, the file validated) and
  in the mirror. (2) The backup name in the routine used a placeholder the notes did not explain;
  it now uses the new version's placeholder like the rest of the routine.

**Findings:** None.

**Closed 2026-12-11:** release 0.5.3 (F-044b) proved the last two criteria — it is the first
immutable release, attested and verified, and the release workflow ran its changelog check
before the build. Every criterion of F-039 holds.
