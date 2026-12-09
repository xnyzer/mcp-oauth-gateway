---
id: F-032
title: Harden the repository and the supply chain
type: feature
status: DONE
size: M
created: 2026-10-12
done: 2026-12-09
depends-on:
superseded-by:
---

# F-032 — Harden the repository and the supply chain

## Intake

**Problem:** GitHub's free security features for public repositories are switched off here:
secret scanning, push protection and Dependabot security updates. The actions are pinned by
major tag rather than by commit, and nothing scans the built image — `govulncheck` covers the
Go code and standard library, not the runtime base image. F-029 was a reminder that a check
which does not look at the shipped artefact reports green regardless.

**Idea:** Switch on what costs nothing, and close the two gaps in what CI verifies. Mostly
settings and workflow changes, no product code.

**Solution sketch:**
- Enable secret scanning with push protection and Dependabot security updates in the
  repository settings (operator action, or via the API with the operator's go).
- Pin third-party actions to commit SHAs, with the version as a comment so Dependabot keeps
  them current (CODING-STANDARDS §7: pinned versions).
- Scan the built container image for known vulnerabilities in CI and on a schedule, with a
  permissively licensed scanner — the image-level counterpart to `vulncheck.yml`.
- CodeQL code scanning through the template workflow; its first run decides signal versus noise
  (AC-6).
- **Dependabot and base-image digests** (from F-031d): closing a Dependabot PR by hand silences
  the tag it proposed. The builder therefore moves to a tag that names the Go release, and a
  superseded PR is closed without leaving an ignore condition behind (AC-3).

**Analysed (2026-12-09):** the scanner is Grype (Decisions); CodeQL is adopted on trial (AC-6);
the digest silence fits Dependabot's ignore-on-close, which for a tag-and-digest pin covers every
later digest of the same tag. All four cases match: after #1, #7 and #17 were closed by hand, no
digest PR came for that tag although it moved; #29 only came because `static-debian13` was a new
image name. Dependabot's `show … ignore conditions` turns the match into proof (AC-3).

**Dependencies:** none.

## Specification

### Acceptance criteria

- [x] AC-1 — Given the repository's security settings, when they are read through the GitHub API,
  then secret scanning, push protection and Dependabot security updates report `enabled`, and
  Dependabot alerts and private vulnerability reporting are still on. Before F-032 the first three
  report `disabled` (read 2026-12-09). — proof: read back through the API on 2026-12-09 after
  each change: `secret_scanning`, `secret_scanning_push_protection` and
  `dependabot_security_updates` enabled, automated security fixes enabled, vulnerability alerts
  on (204), private vulnerability reporting enabled
- [x] AC-2 — Given every workflow in `.github/workflows/`, when it references an action, then the
  reference is a full 40-character commit SHA with the release as a trailing comment, and the
  repository's Actions policy requires SHA pins. With the policy on, a workflow that still
  references an action by tag is refused by GitHub before it runs; the pinned workflows run green.
  — proof: CI (check, workflow-lint, image-build), `vulncheck` and CodeQL ran green on `main` at
  `e9ce6ec` with every action SHA-pinned and the repository policy on; red sample: a manual
  `vulncheck` run at `v0.5.1` was refused while setting up the job ("…is not allowed … because all
  actions must be pinned to a full-length commit SHA"); `release.yml` uses Node actions only, its
  first pinned run is the next release
- [x] AC-3 — Given the builder pinned on the patch tag `golang:1.27.5-bookworm` (digest kept),
  when the image is built, then the F-036 guard passes, and it still fails when the `toolchain`
  line of `go.mod` names another release. Dependabot's update log for the docker ecosystem shows
  why digest PRs stopped: no ignore conditions, but every Dependabot PR that was not merged —
  closed by hand or by Dependabot itself — listed as an existing pull request, keyed by
  dependency and tag. `CONTRIBUTING.md` describes this and how updates land. — proof: local
  build with the patch tag green, the binary runs (`--version`); red sample in a scratch copy with
  `toolchain go1.27.4`: the guard fails and names go1.27.5 and go1.27.4; Dependabot logs of the
  docker ecosystem, 2026-12-09 at 14:31, 15:01 and 15:07 UTC: `ignore-conditions` empty,
  `existing-pull-requests` #1, #7, #17 and #29 — #29 still listed after Dependabot had closed it
  itself at 15:05; `just check` green
- [x] AC-4 — Given an image built from the `Dockerfile`, when `just scan-image` scans it — locally
  and in CI's `image-build` job — then Grype lists the image's OS packages (at least
  `ca-certificates`, `tzdata`, `base-files`, `netbase`), the run fails on any OS-package
  vulnerability that has a fix, and passes otherwise; the Go binary is not scanned. An image with
  a known fixable OS-package vulnerability (an outdated Debian base) makes the same recipe fail.
  — proof: locally — the published 0.5.1 image green for linux/amd64 and linux/arm64 with six
  Debian packages read; red samples: `debian:12.0-slim` with 152 vulnerabilities that have a fix,
  an image without OS packages, and 106 Go modules without the exclusion — and in CI's
  `image-build` at `cf4407e` (no vulnerabilities; `base-files`, `ca-certificates`, `media-types`,
  `netbase`, `tzdata`, `tzdata-legacy` read)
- [x] AC-5 — Given the latest published release on GHCR, when the `vulncheck` workflow runs — weekly,
  on push and by hand — then a second job scans that image for linux/amd64 and linux/arm64 with
  the rule of AC-4, and a finding turns the run red. — proof: `vulncheck` on the push of
  `cf4407e`: `image-scan` green for linux/amd64 and linux/arm64, each reading the six Debian
  packages of the latest release, 0.5.1; the weekly schedule and the manual trigger run the same
  job, and a finding fails it (AC-4's recipe)
- [x] AC-6 — Given `.github/workflows/codeql.yml` from the coding-kit template, configured for Go,
  when it runs on `main`, then it finishes green and uploads its results to code scanning; every
  alert of the first run is either filed as an F-number (real) or dismissed with a reason (false
  positive). If most alerts of the first run are false positives, the workflow goes again and the
  `skip` row records why. — proof: CodeQL on `main` at `e9ce6ec` green and uploaded (CodeQL
  2.27.6, 34 queries, 0 results); 0 open alerts, so nothing to triage; it scanned 65 of 65
  non-test Go files and 5 of 5 HTML templates, built by autobuild with go1.27.5, which Go fetched
  for the `toolchain` line
- [x] AC-7 — Given the runtime base pinned in the `Dockerfile` (`distroless/static-debian13:nonroot`),
  when a release is cut — a just recipe before tagging, and the release workflow before it builds
  — then a pinned digest that is not the registry's current `nonroot` digest stops the release
  with a message that names both digests; a current digest lets it pass. Dependabot does not
  track this digest (AC-3). — proof: `just check-runtime-base` green against the pinned digest;
  red in scratch copies with the older digest from F-031d (both digests named), with an
  unreachable registry (EC-6) and without a digest pin; `release.yml` runs the same script before
  it builds — its first live run is the next release

### Edge cases

- EC-1 — Grype lists no OS packages for the distroless image → AC-4 fails at the package check;
  switch to Trivy (binary pinned through mise, a release after the March 2026 incident) and record
  the reason in Decisions.
- EC-2 — Debian has a fix, but distroless has not yet published a digest that carries it → the
  scan stays red; wait for the distroless rebuild (usually days). If that blocks urgent work, an
  ignore entry for exactly that vulnerability, with its reason, which the commit moving the digest
  removes.
- EC-3 — Dependabot's `show` lists no ignore condition → the suspicion is disproved; the operator
  reads the Dependabot update log of the docker ecosystem (repository Insights → Dependency graph
  → Dependabot) and the cause found goes into History. The patch-tag pin stays regardless (see
  Decisions).
- EC-4 — A composite action references inner actions by tag → the SHA policy refuses it; replace
  the step instead of switching the policy off. Checked 2026-12-09: `golang/govulncheck-action` v1
  pins its inner actions by SHA, every other action used (CodeQL's `init`/`analyze` included) is
  a Node action.
- EC-5 — CodeQL does not support the template's `build-mode: none` for Go → use the mode CodeQL
  supports for Go, register the deviation as an `adapt` row, and offer the fix to the template
  (`propose-to-template`).
- EC-6 — The registry cannot be reached when the release check runs → the release stops
  (fail-closed); run it again once the registry answers.

### Non-goals

- No switch to Renovate (see Decisions).
- No scan of the Go binary in the image: govulncheck (reachable, standard library included) and
  Dependabot alerts (every module) cover it.
- No live test of push protection: if the gate failed, a credential-shaped string would land in a
  public repository.
- No rulesets for `main` or the release tags and no immutable releases — also free, but they
  change how the maintainer pushes and tags; a follow-up of their own if wanted.

### Tests

- AC-1 → `gh api` on the repository before (recorded) and after; the setting changes go through
  the API with the operator's go, one by one.
- AC-2 → every `uses:` line checked against the SHA format; red sample: with the policy on, a
  manual run of `vulncheck` at the commit before the pins is refused; after the push, CI,
  `vulncheck` and CodeQL run green. `release.yml` only runs on a tag — its actions are all Node
  actions, so the policy has nothing transitive to refuse; the next release proves it.
- AC-3 → a local image build with the patch tag; red sample: `toolchain` line set to another
  release, the build fails at the guard; Dependabot's update log of the docker ecosystem (read by
  the operator, Insights → Dependency graph → Dependabot).
- AC-4 → `just scan-image` against the published 0.5.1 image (package list, green); red sample: the
  same recipe against an outdated Debian image fails; CI's `image-build` job on the push.
- AC-5 → a manual run of `vulncheck` after the push; both platforms in the log.
- AC-6 → the first CodeQL run on `main`; the triage list goes into History.
- AC-7 → the recipe against the pinned digest when it is current (passes) and in a scratch copy
  with an older digest (fails, both digests named); the release workflow runs the same recipe.

### Embedding

- **Touches:** `.github/workflows/ci.yml`, `release.yml`, `vulncheck.yml`, the new `codeql.yml`,
  `.github/dependabot.yml`, the `Dockerfile` (builder tag), `mise.toml`/`mise.lock` and the
  `justfile` (Grype, `scan-image`), `.claude/convention-overrides.md`, `CODING-STANDARDS.md` §7
  (actions pinned by SHA, enforced) and §11 (builder on the patch tag), `SPEC.md` §3.3 (builder
  tag), `SECURITY.md`, `THREAT-MODEL.md` and `CLAUDE.md` (what watches the supply chain),
  `CONTRIBUTING.md` (a short dependency-update section — SR-11 asks for a documented update path,
  and none exists), `CHANGELOG.md`.
- **Outward actions**, each with the operator's go at build time: three repository settings, the
  Actions policy, Dependabot comments (`show`, `unignore`), dismissing CodeQL alerts.
- **Silent assumptions:** with SHA pins Dependabot proposes every action release, not only majors
  (#38 already shows it for `mise-action`) — more PRs, so the github-actions updates are grouped
  into one weekly PR like the Go modules. Dependabot security updates may open PRs for modules the
  project bumps on `main` anyway; Dependabot closes those itself after the push, as it does with
  the go-modules group. The three go-jose alerts get no PR (no fixed v3) and stay open (F-037).
- **Template:** Grype has no kit convention (detection: `tool:grype unknown`) — built by hand in
  `mise.toml` and the `justfile`, offered to the template afterwards. `codeql.yml` is a managed
  template file: taken from the current template, its `skip` row removed; its baseline arrives
  with the next `/coding-kit:update-conventions`.
- **No conflict** with the goals, non-goals or an ADR. SR-11 (maintained dependencies, documented
  update path) is served better than before.
- **Follow-up:** rulesets and immutable releases (non-goals) — offered via `/add-feature`.

### Open questions

None.

### Decisions

- 2026-12-09 — **Dependabot stays; no switch to Renovate** (operator, as recommended): Dependabot is
  part of GitHub — no third-party app with write access to an auth boundary — and the digest
  problem has a cheap fix. Cost: the `go` pin in `mise.toml` keeps moving by hand, together with
  `go.mod` and the builder (CODING-STANDARDS §11). The `renovate.json` row in the
  convention-overrides records this instead of "decided in F-032".
- 2026-12-09 — **Grype as the image scanner** (operator, as recommended): Apache-2.0, reads the
  package data of distroless images. Trivy, also Apache-2.0, stays the fallback (EC-1): its action
  tags and a release carried malicious code in March 2026.
- 2026-12-09 — **The scan covers OS packages only** (operator, as recommended): govulncheck already
  checks Go code and the standard library for reachability, Dependabot every module; a scan of the
  whole image would repeat both without reachability and need an ignore file as a second home for
  the F-037 decision.
- 2026-12-09 — **CodeQL through the template workflow** (operator, as recommended), with the rule
  for the first run in AC-6.
- 2026-12-09 — **The builder is pinned on the patch tag** (Claude's proposal): closing a Dependabot
  PR silences the tag it proposed, and a Dependabot experiment from May 2026 (merged, rollout
  unclear) suppresses digest-only updates within an unchanged tag. With a tag that names the Go
  release, every Go update is a version change that both leave alone; the F-036 guard and the rule
  that the three Go pins move together stay. The distroless runtime has no version tags; for it,
  the digest PR remains, with the weekly scan of the published image as the net.

## Plan

**Size:** M — about fifteen files with small changes each (workflows, configuration, docs), no
product code; two open points are settled by checks during the build (Grype on distroless,
CodeQL's build mode for Go); it reaches repository settings and CI, not the auth code.

**Approach:** settings and the digest cause first, then the pins, then the scan — each proven on
what GitHub and the image actually do, not on the files alone.
- **Settings** through the GitHub API with the operator's go, one at a time, read back after each.
- **Digest:** Dependabot's `show` command proves the cause, `unignore` clears what closing left
  behind. The builder `FROM` names `golang:1.27.5-bookworm` with the digest it already has — that
  tag points at exactly this digest (checked 2026-12-09), so the build does not change.
- **Pins:** each `uses:` gets the commit SHA of the release its current tag resolves to, with
  that release as a comment — no version moves in this step, so behaviour stays the same. Then
  the repository policy, then the push.
- **Grype through mise and just:** pinned in `mise.toml`, checksums for all seven lockfile
  platforms in `mise.lock`; one recipe `just scan-image` runs the same scan locally and in CI.
  The scan sees OS packages only and fails on any vulnerability with a fix; how Grype is held to
  OS packages (cataloger selection or excluding the binary's path) is settled at build time.
- **Rejected:**
  - `anchore/scan-action` instead of mise and just: one more third-party action in the trust
    chain, and no identical command for the local run.
  - A scheduled check of the pinned digests against the registry: it would turn red after every
    upstream rebuild, while the runtime digest only matters when a release is built — it is
    checked there instead (AC-7). The patch tag covers the builder.
  - zizmor (a workflow linter) instead of the GitHub policy: it checks when the linter runs; the
    policy refuses unpinned actions at run time, transitive ones included. zizmor stays a
    possible later addition.
- **Detection:** `tool:grype` is unknown to the template — built by hand in `mise.toml` and the
  `justfile`, and offered to the template (`propose-to-template`) once it runs. `codeql.yml` is a
  managed template file: rendered from the current template (`template-sync.sh render` into the
  scratchpad), its `skip` row removed. No new Go dependency, no endpoint, no configuration.

### F-032a — Repository settings and the digest cause

- Secret scanning, push protection and Dependabot security updates on, through the API (operator
  go per setting), read back.
- `@dependabot show golang ignore conditions` and the same for `distroless/static-debian13` as a
  comment on an open Dependabot PR (operator go); the answer goes into History; `unignore` for
  each condition found (operator go). No condition found → EC-3.
- `Dockerfile`: the builder on `golang:1.27.5-bookworm`, digest unchanged; `CODING-STANDARDS.md`
  §11 and `SPEC.md` §3.3 say so.
- `CONTRIBUTING.md`: a short section "Dependency updates" — how updates land (on `main`, after a
  local check), how a superseded Dependabot PR is handled (left for Dependabot to close; if it
  is still open after its next run: closed and its condition cleared with `unignore`), that the
  three Go pins move together.
- `.claude/convention-overrides.md`: the `renovate.json` row records "Dependabot stays".
- Proof: AC-1; AC-3 — a local image build with the patch tag and the guard's red sample (Docker
  Desktop needed; watch the free disk space, `docker builder prune` afterwards); `just check`
  green.

### F-032b — Actions pinned and enforced, CodeQL

- All 13 tag references in `ci.yml`, `release.yml` and `vulncheck.yml` pinned by SHA with the
  release as a comment; `dependabot.yml` groups the github-actions updates into one weekly PR.
- `codeql.yml` from the template for Go; if CodeQL does not take `build-mode: none` for Go, the
  supported mode, an `adapt` row and a template proposal (EC-5).
- `CODING-STANDARDS.md` §7: actions are pinned to a full commit SHA, and the repository refuses
  anything else.
- The policy on (operator go) → red sample: a manual `vulncheck` run at the unpinned `main` is
  refused → push (operator go) → CI, `vulncheck` and CodeQL green.
- First CodeQL run triaged with the operator: real alerts → `/add-feature`, false positives
  dismissed with a reason (operator go); mostly noise → the workflow goes again (AC-6).
- Proof: AC-2, AC-6; `just check` green.

### F-032c — Image scan in CI and on the published image

- `mise.toml`/`mise.lock`: Grype, checksums for all seven platforms (none may be dropped).
- `justfile`: `scan-image` — image and platform as arguments; OS packages only, fails on any
  vulnerability with a fix.
- `ci.yml` `image-build`: mise (just and Grype only) and `just scan-image` against the image the
  job loaded.
- `vulncheck.yml`: a second job that finds the latest release and scans its GHCR image for
  linux/amd64 and linux/arm64.
- A just recipe that compares the pinned runtime digest with the registry's current `nonroot`
  digest; `release.yml` runs it before the build, and `CONTRIBUTING.md` says to run it before
  tagging (AC-7).
- Docs: `SECURITY.md`, `THREAT-MODEL.md` and `CLAUDE.md` name what watches the supply chain now;
  `CONTRIBUTING.md` names the scan; `CHANGELOG.md` `[Unreleased]` one Security entry; the
  convention-overrides rows for `ci.yml`, `mise.toml` and the `justfile` say why they deviate.
- Proof: AC-4 — `just scan-image` against the published 0.5.1 image (package list, green) and the
  red sample against an outdated Debian image, locally and without Docker (Grype reads from the
  registry; its database needs a few hundred MB — measure the free space first); AC-5 — a manual
  `vulncheck` run after the push (operator go); AC-7 — the recipe green against the current
  digest and red in a scratch copy with an older one. Then offer `propose-to-template` for Grype.

## History

### F-032a — done 2026-12-09

**Implemented:** The repository settings went on through the GitHub API and were read back after
each change: secret scanning, push protection and Dependabot security updates (all three were
off). The builder in the `Dockerfile` names `golang:1.27.5-bookworm` with the digest it already
had — that tag points at exactly this digest, so the build does not change; the guard's message
now asks to move the builder's tag and digest. `CODING-STANDARDS.md` §11, `SPEC.md` §3.3 (now
without a version number) and the comment on the `go` pin in `mise.toml` say the same; the
comment in `.github/dependabot.yml` says that Dependabot proposes the builder's Go releases and
why it cannot track the runtime base. `CONTRIBUTING.md` has a section "Dependency updates":
updates land on `main` after a local check, a builder PR can never be merged on its own,
Dependabot remembers every PR that was not merged, and the runtime base moves before a release.
In `.claude/convention-overrides.md` the `renovate.json` row records that Dependabot stays, and a
new row covers the `CONTRIBUTING.md` section.

**Decisions:**
- The cause of the missing digest PRs, from three Dependabot logs of the docker ecosystem
  (2026-12-09): no ignore conditions at all — the suspicion of an ignore condition was wrong —
  but `existing-pull-requests` lists every Dependabot PR that was not merged, each keyed by
  dependency and tag. A version listed there counts as already proposed, and for a tag-and-digest
  pin every later digest of the same tag is that version. #29 stayed in the list after Dependabot
  closed it itself. AC-3 rewritten accordingly (operator, twice: first from ignore conditions to
  the PR list, then without the cleanup, which turned out impossible).
- The runtime digest is checked when a release is built (operator, as recommended): Dependabot
  will not propose `distroless/static-debian13:nonroot` again — #29 blocks the tag for good, and a
  PR cannot be deleted — and between releases a newer digest changes nothing that ships. New
  AC-7, built in F-032c. Not chosen: a weekly freshness check (a red run every few weeks without
  changing what ships), documentation alone.
- Merge settings (operator): only squash merges, and branches are deleted after a merge. The
  repository allowed all three merge methods and kept branches, contrary to `CONTRIBUTING.md` and
  to the repository settings the kit sets up.

**Deviation from plan:**
- `show` and `unignore` fell away. The `show` commands went on the closed PR #29, which belongs to
  the docker ecosystem; Dependabot answers commands only on open PRs — no reply and no reaction
  within 15 minutes. The operator read the update log instead (EC-3), and it showed there is no
  ignore condition to clear.
- To test whether a PR that Dependabot closes itself frees the tag, #29 was reopened and
  `@dependabot rebase` posted: Dependabot closed it within a minute ("up-to-date now, so this is
  no longer needed") and deleted its branch, and the next log still listed it.
- The guard's red sample ran in a scratch copy, not in the project tree.

**Findings:**
- The graph note that Dependabot's docker PRs stay open until closed by hand is too strong: on a
  rebase Dependabot closes a PR whose update is already on `main` — it does not free the tag.
- Dependabot applies a cooldown to Docker Hub tags although none is configured ("Skipping tag …
  due to cooldown period"); for gcr.io it has no publication dates, so none applies to distroless.
- Idea, not built: a check in `just check` that the builder tag, the `toolchain` line and the
  `go` pin in `mise.toml` name the same release — the three-pin rule without Docker
  (→ `/coding-kit:add-feature`).

### F-032b — done 2026-12-09

**Implemented:** The 13 tag references in `ci.yml`, `release.yml` and `vulncheck.yml` point at
the commit their tag resolved to on 2026-12-09, with that release as a comment — no version
moved (checkout v7.0.1, setup-go v7.1.0, setup-buildx v4.4.1, build-push v7.4.0, setup-qemu
v4.4.0, login v4.8.0, metadata v6.2.0, action-gh-release v3.0.5, govulncheck-action v1.1.0).
`dependabot.yml` groups the github-actions updates into one weekly PR. `codeql.yml` comes from
the current template, with `build-mode: autobuild` for Go; its `skip` row in the convention
overrides became an `adapt` row. `CODING-STANDARDS.md` §7 states the pinning rule. The
repository's Actions policy requires full-length SHA pins (`sha_pinning_required`, set through
the API with the operator's go and read back).

**Decisions:** EC-5 applied — the CodeQL Action's source says Go does not support build mode
`none` yet, so `codeql.yml` uses `autobuild`, the mode CodeQL supports for Go.

**Deviation from plan:**
- The red sample ran at the tag `v0.5.1` instead of the unpinned `main`: its `vulncheck.yml`
  still references `govulncheck-action@v1`, and GitHub refused the manual run while setting up
  the job ("…is not allowed … because all actions must be pinned to a full-length commit SHA").
  No push was needed for it.
- AC-2 (pinned workflows green) and AC-6 (first CodeQL run, triaged) need the push; both stay
  open here and are booked once the runs are in.

**Findings:**
- The template's `codeql.yml` sets `build-mode: none`, which CodeQL does not support for Go →
  offer the fix to the template (`propose-to-template`).

### F-032c — done 2026-12-09

**Implemented:** Grype 0.122.1 is pinned in `mise.toml` and locked for all seven platforms
(checksums, cosign provenance). `scripts/scan-image.sh` (`just scan-image IMAGE [PLATFORM]`)
scans an image's OS packages: the gateway binary is excluded, Grype reports only
vulnerabilities that have a fix, the script counts them and fails on any, prints the OS
packages it scanned and fails when there are none. CI's `image-build` job scans the image it
loaded; `vulncheck.yml` has a second job, `image-scan`, that scans the latest release on GHCR
for linux/amd64 and linux/arm64. `scripts/check-runtime-base.sh` (`just check-runtime-base`)
compares the runtime base's pinned digest with the registry's current one for its tag, and
`release.yml` runs it before it builds. `CONTRIBUTING.md`, `SECURITY.md`, `THREAT-MODEL.md`,
`CLAUDE.md` and `CHANGELOG.md` name the new checks; the convention overrides cover `ci.yml`,
`mise.toml` and the `justfile`.

Proven locally (AC-4): the published 0.5.1 image is green for linux/amd64 and linux/arm64, with
`base-files`, `ca-certificates`, `media-types`, `netbase`, `tzdata` and `tzdata-legacy` read;
red samples — `debian:12.0-slim` fails with 152 vulnerabilities that have a fix (as many as the
report lists), an image without OS packages fails, and without the exclusion 106 Go modules
show up where the scan reads none.

**Decisions:**
- OS packages only by excluding the binary's path, not by ignore rules for Go matches: the
  binary is not read at all, as AC-4 asks, and a moved binary would bring its modules back
  loudly, not hide them.
- Fixable findings are counted instead of passed through Grype's `--fail-on`: its lowest
  threshold, negligible, sits above "unknown" in Grype's own order, so a fix whose severity
  Debian has not assigned yet would pass (independent review, confirmed in Grype's source).
- A scan that reads no OS packages fails on every run, and every run prints the packages it
  read — a scanner that silently stops reading them would otherwise stay green (the F-029
  lesson).
- The runtime-base check reads gcr.io without a token; a registry that demands one fails it.

**Deviation from plan:**
- The logic lives in two scripts the recipes call: the Go template that counts the findings
  clashes with just's own braces, and the project's other checks are scripts as well.
- AC-4's CI part and AC-5 need the push; both stay open until the runs are in. AC-2 and AC-6
  from F-032b were proven by the runs after the push of 2026-12-09 and are checked off here.

**Findings:**
- Grype's database takes about 3.5 GB unpacked; a local `just scan-image` needs that space.
- The grouping works: Dependabot opened #41 with three action updates and closed #38 as
  superseded by it.
- Grype has no kit convention (`tool:grype unknown`) → proposal to the template offered
  (`propose-to-template`), together with the CodeQL build mode from F-032b.

**Closed 2026-12-09:** the runs after the push of `cf4407e` proved AC-4's CI part and AC-5; every
criterion of F-032 holds.
