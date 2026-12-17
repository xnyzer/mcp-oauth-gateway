# Contributing to mcp-oauth-gateway

Thanks for your interest in contributing!

## Setup

Toolchain management is via [mise](https://mise.jdx.dev) — it provides every tool this
repo needs (including `just`, `lefthook`, `gitleaks` and the stack toolchain). Activate it
once per machine: `eval "$(mise activate zsh --shims)"` at the very end of `~/.zshrc`
(bash: at the end of `~/.bashrc`, which `~/.bash_profile` must load on macOS), then
restart the terminal and the editor; `mise doctor` reports `shims_on_path: yes`.

```
mise install   # install pinned toolchain
just setup     # install dependencies + git hooks
just check     # full gate: format check, lint, types, tests — must be green
```

If you work with Claude Code, read `HOW-TO-CODE-WITH-CLAUDE.md` — it documents the
project workflow and the coding-kit plugin skills this repo is built around.

`.git-blame-ignore-revs` lists commits that only reformat code. GitHub's blame view skips
them by itself; a local blame needs the file as a flag:

```
git blame --ignore-revs-file .git-blame-ignore-revs <path>
```

Do not set the file as `blame.ignoreRevsFile` in the git config: `git blame` then aborts on
every checkout that does not have it yet, such as the tag `v0.6.1`. (F-046)

## License of contributions

This project is licensed under **Apache-2.0** (see `LICENSE`). By submitting a
contribution you agree that it is licensed under the same terms (inbound = outbound).

## Commit email policy

This repository's history may be public. Commit emails must use the GitHub noreply format:

```
<numeric-id>+<github-username>@users.noreply.github.com
```

Do not use a private or corporate email address. If a real email slips into history, it
has to be scrubbed with `git filter-repo` and force-pushed — preventing is far cheaper
than cleaning.
The repository protection below blocks that force-push; take its emergency path.

## Commit messages

- **Conventional Commits** (`feat:`, `fix:`, `docs:`, `refactor:`, `chore:`, …),
  English, imperative mood.
- Where a commit involves a design choice, describe the *why* briefly in the body
  (`Decision: X over Y because …`).
- End the body with `Co-Authored-By: Claude <noreply@anthropic.com>` when applicable.

## Secrets policy

Never commit secrets, tokens, passwords, private keys, private email addresses, or
deployment internals (IPs, hostnames, key names). Operational internals belong in the
gitignored `private/` directory. The pre-commit hook runs gitleaks (secrets) and a
privacy lint (local paths, IPs, emails, plus terms from an optional gitignored
`private/blocklist.txt` — see `private/README.md`) on staged changes. A value it blocks
that is legitimate in this project — say, the network address of a private range in a
documented list of blocked ranges — goes into `privacy-allowlist.txt` as one exact value
with a reason; ranges and prefix lengths are refused.

## Code style

Follow `CODING-STANDARDS.md` — it is the binding reference, including the stack-specific
section at the end. Run `just check` before committing.

## Repository protection

Two rulesets without bypass protect the history: `coding-kit-default-branch` keeps the
default branch from being deleted or force-pushed, `coding-kit-release-tags` keeps tags
`v*` from being deleted or moved — creating one stays allowed. Releases published since
the protection was set up are immutable: their tag and assets cannot change.

- **A broken release** is never replaced: fix it and publish the next patch version.
- **Emergency** (maintainers only, e.g. a secret in the history): rotate the secret
  first. Then set the rulesets that block the fix to *Disabled* (Settings → Rules →
  Rulesets) — a history rewrite needs both, since it also moves the tags of rewritten
  commits —, do the fix, and set them back to *Active* right away; the next run of
  `/coding-kit:update-conventions` checks that both rulesets are active again. The tag
  of an immutable release stays fixed even then: only deleting the release frees it, and
  its name can never be used again.

## Pull requests

- Target the `main` branch; CI must be green.
- Describe the change and the reasoning. Keep changes focused — one concern per PR.
- Squash-merge is the default; branches are deleted after merge.

## Dependency updates

Dependabot proposes updates weekly for the Go modules, the builder image in the `Dockerfile`
and the GitHub Actions (`.github/dependabot.yml`); its alerts and security updates cover known
vulnerabilities.

- **Updates land on `main` after a local check**, not by merging Dependabot's pull request:
  `just check`, and a local image build when the `Dockerfile` changes. Dependabot's pull
  request is the notice; its branch is not merged.
- **The Go release moves in two places together:** the `toolchain` line in `go.mod` and the
  tag and digest of the builder image in the `Dockerfile`. mise takes Go from `go.mod`, so
  `mise lock go` then refreshes `mise.lock` (`CODING-STANDARDS.md` §11). `just check` fails
  while the builder's tag, `mise.lock` or the Go running the tests names another release
  (`go_release_test.go`), and the image build fails when the builder carries another Go release
  than `go.mod` names — so a builder pull request can never be merged on its own: apply it on
  `main` with the `toolchain` line, then close it.
- **Dependabot remembers every pull request that was not merged.** Closed by hand or closed by
  Dependabot itself, it counts as already proposed for that dependency and version, and
  Dependabot does not propose that version again. For a base image the version is the tag. A
  tag that names a release is safe: the builder's next Go release has a new tag. A tag that
  never changes is silenced for good by its first closed pull request — that is what happened
  to the runtime base (distroless `nonroot`, PR #29), so Dependabot does not track its digest.
- **Before a release, move the runtime base to the current digest.** Between releases a newer
  digest changes nothing that ships; the release is where the image is built.
  `just check-runtime-base` says whether it is current, and the release workflow refuses to
  build on an older one.
- **The image's OS packages are scanned** for known vulnerabilities that have a fix: CI scans
  every image it builds, and the weekly `vulncheck` run scans the image of the latest release
  (`just scan-image`, Grype). A finding means the runtime base needs its current digest — or,
  if distroless has not published the fix yet, a few days' wait.
- **A Go vulnerability without a fix is reviewed, not ignored.** The `vulncheck` run fails on
  every vulnerability the code reaches, and on every one with a fix in a package the build
  imports. A reachable one without a fix passes only with an entry in
  `.github/vulncheck-accepted.json`: its ID and module, the F-number of the feature that
  reviewed it, a reason checked against the code, and a re-check date about three months
  ahead. Add an entry in a commit of its own, never just to turn a run green. The run fails
  again when a fix appears (upgrade, then remove the entry), when the finding is no longer
  reachable (remove the entry) or when the date has passed (review it again, then renew the
  date or fix it). `just vulncheck` runs the same check locally (F-043).

## Releases

A release is an annotated SemVer tag `vX.Y.Z` on `main`, set by the maintainer. The release
workflow builds the multi-arch image, pushes it to GHCR as `X.Y.Z` and `X.Y`, and publishes the
GitHub release with the version's changelog section as its text.

1. **Changelog:** `[Unreleased]` in `CHANGELOG.md` becomes `## [X.Y.Z] — YYYY-MM-DD`, in a
   commit pushed before the tag — the workflow reads the section from the tagged commit.
   `just release-notes X.Y.Z` prints the text the release will carry and fails without a
   section; the workflow runs the same check before it builds anything.
2. **Checks:** `just check` and `just check-runtime-base` green; a runtime base that is not
   current moves first (Dependency updates).
3. **Tag:** `git tag -a vX.Y.Z -m vX.Y.Z`, then `git push origin vX.Y.Z`.
4. **Verify:** once the workflow is green, `gh release verify vX.Y.Z` passes, and GHCR carries
   both tags for linux/amd64 and linux/arm64.

**What is protected.** The two rulesets of "Repository protection" hold for everyone, the
maintainer included; pushing to `main` and creating a new tag work as before. Releases published
after 0.5.2 are immutable: once out, their tag and files are locked — the title and notes stay
editable — and GitHub signs an attestation that `gh release verify` checks. The image tags on
GHCR are not protected, which is why operators pin the image by digest (`README.md`, Upgrades).
(F-039, F-047)

**When something goes wrong:**

- **The workflow fails before anything is published** (no image on GHCR, no release): if the
  cause has passed, such as an unreachable registry, re-run the workflow. If the fix needs a
  commit, the tag has to move: switch the ruleset `coding-kit-release-tags` off, delete the
  tag, switch the ruleset on again and check that it reads active; then fix on `main` and tag
  again — creating a tag needs no switch.
- **The image is on GHCR, but the release failed:** re-run the failed job. If the fix needs a
  commit, release the next patch version — something is published, so the tag stays.
- **A published release is broken:** release the next patch version with the fix, and add a
  line to the broken release's notes that points to it. Do not delete the release: its tag
  name could never be used again.
- **History must be rewritten** (for instance after a leak, Commit email policy): take the
  emergency path in "Repository protection".

A ruleset is switched in the repository settings (Rules → Rulesets) or through the API:
`gh api repos/{owner}/{repo}/rulesets` lists them with their IDs, and
`gh api -X PUT repos/{owner}/{repo}/rulesets/ID -f enforcement=disabled` (or `=active`)
switches one. Switch it on again right after the change — until then the refs are
unprotected.
