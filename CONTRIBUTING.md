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
`private/blocklist.txt` — see `private/README.md`) on staged changes.

## Code style

Follow `CODING-STANDARDS.md` — it is the binding reference, including the stack-specific
section at the end. Run `just check` before committing.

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
