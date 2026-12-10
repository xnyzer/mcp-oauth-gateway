---
id: F-041
title: Lint the shell code with shellcheck
type: change
status: BACKLOG
size:
created: 2026-12-10
done:
depends-on:
superseded-by:
---

# F-041 — Lint the shell code with shellcheck

## Intake

**Problem:** No shell code in the repository is checked by shellcheck. The five scripts in
`scripts/` are linted nowhere, and neither are the `run:` steps of the workflows, where logic
such as resolving the release tag for the weekly image scan lives: the CI job `workflow-lint`
runs actionlint with `-shellcheck=`, chosen in F-013 to avoid the dependency. A quoting or
exit-code mistake shows only when the step runs, and some steps run once a week or only at a
release.

**Goal:** Every script in `scripts/` and every `run:` step is checked by shellcheck, locally in
`just check` and in CI, with one pinned version. What stays the same: the behaviour of the
scripts and the workflows, and the rule that every tool is pinned in `mise.toml`.

**Solution sketch:**
- Workflows: the coding-kit template has this since 3.11.0 — `just check` calls the managed
  `scripts/workflow-lint.sh`, which runs actionlint with shellcheck, and `mise.toml` pins both
  for projects on GitHub. The project is on template 3.7.0; `/coding-kit:update-conventions`
  brings it, and the CI job `workflow-lint` with its own `go install` then has no purpose left.
- Scripts: the template has no convention for `scripts/*.sh`, and three of the five scripts are
  managed by it. Propose to the template (`propose-to-template`) that `just check` lints them
  too, instead of changing the managed `justfile` and `mise.toml` by hand. At severity
  `warning` all five are clean today (F-040); at `info` the managed `features-index.sh` reports
  SC2016 for an awk program that is single-quoted on purpose — a decision for the template.
- Rejected: shellcheck in `mise.toml` and a line in `just check`, built by hand now — it
  duplicates what the template delivers and makes two managed files deviate.

**Dependencies:** none.

**Still to analyse:**
- Whether F-041 is the full template sync from 3.7.0 to the current release, or takes over
  only the files the workflow lint needs.
- A template sync before F-035 offers `CODING-STANDARDS.md` again as a full replacement; in
  that run the file is deferred.
- Whether the scripts wait for the template or get a project-local check until it arrives.
