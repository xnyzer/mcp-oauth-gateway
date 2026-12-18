---
id: F-041
title: Lint the shell code with shellcheck
type: change
status: DONE
size: M
created: 2026-12-10
done: 2026-12-18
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
- Workflows: delivered by the conventions sync from 3.7.0 to 3.23.0 (5b5ff5a). `just check`
  calls the managed `scripts/workflow-lint.sh`, which runs actionlint with shellcheck on the
  `run:` steps; `mise.toml` pins both. The CI job `workflow-lint` is left over: it turns
  shellcheck off (`-shellcheck=`) and installs actionlint with a second pin outside
  `mise.toml`, so it goes.
- Scripts: the template still has no convention for `scripts/*.sh` (3.23.0). Since
  shellcheck is pinned already, `just check` gets the call; `mise.toml` stays as it is.
  At shellcheck's default severity the project's own scripts are clean, and three of the
  kit's scripts report one false positive each (SC2016 in `features-index.sh`, SC1003 in
  `notices.sh`, SC2094 in `privacy-lint.sh`). The kit's scripts are checked without those
  three rules, in a call of their own, instead of editing them; a proposal asks the kit to
  lint its scripts itself, and the exception goes once it does.

**Dependencies:** none.

**Still to analyse:** answered in the specification (Decisions, 2026-12-18).

## Specification

### Acceptance criteria

- [x] AC-1 — Given the nine scripts in `scripts/` as they are, when `just check` runs, then
  shellcheck checks every `scripts/*.sh` at its default severity — the project's own
  scripts (`check-runtime-base.sh`, `release-notes.sh`, `scan-image.sh`) with every rule,
  all others without SC1003, SC2016 and SC2094 — and `just check` is green. Negative: no
  kit script is changed and no row for one is added to `.claude/convention-overrides.md`.
  — proof: on 2026-12-18 `just check` green; its output shows
  `shellcheck -e SC1003,SC2016,SC2094 scripts/*.sh` and
  `shellcheck scripts/check-runtime-base.sh scripts/release-notes.sh scripts/scan-image.sh`.
  `git status` shows no change in `scripts/`; in the overrides file only the reason of the
  `justfile` row changed.
- [x] AC-2 — Given a script in `scripts/` with a finding at the default severity — an
  unquoted variable (SC2086), in a project script, in a kit script, or in a new script no
  list names yet — when `just check` runs, then it fails and names the file, the line and
  the rule. Negative: a project script with a finding of one of the three excluded rules
  (SC2016, `$` in single quotes) fails `just check` too; the exception does not reach it.
  — proof: on 2026-12-18 each probe made `just check` exit 1 with file, line and rule: a
  new `scripts/probe.sh` with `echo $x`, the same line in `scan-image.sh` and in the kit's
  `release.sh` (SC2086, first call); `echo '$x'` in `scan-image.sh` (SC2016, second call).
  Each probe removed; `scripts/` clean and `just check` green again.
- [x] AC-3 — Given a `run:` step in a workflow with a shellcheck finding (SC2086), when
  `just check` runs, then `scripts/workflow-lint.sh` fails and names the workflow, the
  line and the rule; in CI the same runs in the job `check`, with actionlint and
  shellcheck installed from `mise.lock`. — proof: on 2026-12-18 a temporary
  `.github/workflows/probe.yml` with the `run:` step `echo $x` made `just check` fail at
  `sh scripts/workflow-lint.sh` with `probe.yml:9:9 … SC2086:info`, exit 1; removed,
  `just check` green. CI: the job `check` of the run for 5b5ff5a installed actionlint
  1.7.12 and shellcheck 0.11.0 through mise and ran `sh scripts/workflow-lint.sh`, green.
- [x] AC-4 — Given `.github/workflows/ci.yml` after the change, then it has the jobs
  `check` and `image-build` and no job `workflow-lint`, and actionlint with shellcheck
  passes over it. Negative: nothing in the repository installs actionlint outside mise —
  a search for `actionlint@` finds nothing. — proof: on 2026-12-18 `ci.yml` has the jobs
  `check` and `image-build` only; `just check` green, its `workflow-lint.sh` runs
  actionlint with shellcheck over it; `git grep -n "actionlint@" -- ':!features/'` finds
  nothing — the hits inside `features/` are records (F-013's history, this file's text).
- [x] AC-5 — Given the build is done, then `private/template-migration/proposals.md` holds a
  proposal to the kit that `just check` lints `scripts/*.sh` with shellcheck, naming the
  three false positives with file, line and rule; nothing is sent. — proof: on 2026-12-18
  `propose-to-template` (file mode) appended "template: justfile — lint scripts/*.sh with
  shellcheck in check"; read back, it names SC2016 in `features-index.sh` line 91, SC1003
  in `notices.sh` line 44 and SC2094 in `privacy-lint.sh` line 327; nothing was sent.

### Edge cases

- EC-1 — shellcheck is not installed (no `mise install` yet) → `just check` fails at the
  call ("not found"); it never skips the check silently.
- EC-2 — A new script lands in `scripts/` and nobody adds it to the list of the project's
  own scripts → it is still checked, by the call over all scripts, with every rule except
  the three; the feature that adds it puts it on the list (`/step-done` review).
- EC-3 — A later conventions sync changes a kit script, and the change trips a rule other
  than the three → `just check` fails after the sync; the finding is fixed in that run or
  reported to the kit, never added to the exception list unexamined.
- EC-4 — The kit starts to lint its own scripts → both calls give way to the kit's; the
  exception and the project's reason in the `justfile` row go in that sync.
- EC-5 — A shell script outside `scripts/` or without `.sh` → not covered (there is none
  today); one that is added belongs in `scripts/`.

### Non-goals

- No lint of shell that is not a file in `scripts/`: the shebang recipes of the `justfile`
  (`dist`, `license-check`, `vulncheck`), the commands in `lefthook.yml` and the `RUN`
  lines of the `Dockerfile`. shellcheck reads files, and extracting these would be tooling
  of its own.
- No change to the kit's scripts and no `# shellcheck disable=` line in them.
- No switch from actionlint to another linter: the kit pins it (mise reports actionlint as
  deprecated in favour of `jactionlint`; that is the kit's decision).

### Tests

- AC-1 → `just check` green; its output shows both shellcheck calls. `git diff` touches no
  kit script, and the overrides file has no new row.
- AC-2 → manual probes, each removed afterwards: (1) a temporary `scripts/probe.sh` with
  `echo $x` → `just check` fails with `scripts/probe.sh`, SC2086; (2) the same line added
  for a moment to `scripts/scan-image.sh` and to `scripts/release.sh` → fails, SC2086;
  (3) `echo '$x'` added for a moment to `scripts/scan-image.sh` → fails, SC2016. Then
  `git status` clean in `scripts/` and `just check` green.
- AC-3 → manual probe: a temporary `.github/workflows/probe.yml` with a `run:` step
  `echo $x` → `sh scripts/workflow-lint.sh` fails with SC2086; removed afterwards. CI: the
  log of the job `check` (run of 5b5ff5a) shows mise installing actionlint 1.7.12 and
  shellcheck 0.11.0 and running `sh scripts/workflow-lint.sh`.
- AC-4 → `git grep -n "actionlint@"` empty; `sh scripts/workflow-lint.sh` green. The first CI
  run after the next push confirms the two jobs (the push stays the user's call).
- AC-5 → `private/template-migration/proposals.md` read back after `propose-to-template`
  (file mode).

### Embedding

- Changes: the `check` recipe in the `justfile` (two calls and a comment), the job
  `workflow-lint` out of `.github/workflows/ci.yml`, the reasons of the existing rows for
  `justfile` and `.github/workflows/ci.yml` in `.claude/convention-overrides.md`, the
  reason of F-041 in the recommended order of `features/INDEX.md`;
  `private/template-migration/proposals.md` (not in git).
- Stays: `mise.toml` and `mise.lock` (shellcheck 0.11 is pinned and locked), the kit's
  scripts, `CONTRIBUTING.md` ("full gate" stays true), `SPEC.md`, `THREAT-MODEL.md` — no
  runtime behaviour changes, the image does not change.
- No ruleset requires the status check `workflow-lint` (`gh api …/rules/branches/main`:
  `deletion` and `non_fast_forward` only), so removing the job blocks nothing.
- shellcheck is GPL-3.0: a development tool run as a program of its own, neither linked
  nor shipped, so `license-policy.txt` (runtime dependencies) does not apply; the kit
  pins it already.
- No ADR: the decisions stay within this feature. No follow-up F-number: the kit's answer
  to the proposal arrives through `/coding-kit:update-conventions`.

### Open questions

_(none)_

### Decisions

- 2026-12-18 — F-041 is not the conventions sync: the sync from 3.7.0 to 3.23.0 ran on its
  own (5b5ff5a) and brought the workflow lint with shellcheck; F-041 takes what is left.
- 2026-12-18 — The CI job `workflow-lint` goes instead of being given shellcheck: the job
  `check` runs the same lint with the pinned versions, and a second job would duplicate it
  with a pin of its own.
- 2026-12-18 — Default severity, not `warning`: only the default checks unquoted variables
  (SC2086, severity `info`), the mistake this feature is about; `CODING-STANDARDS.md` §1
  counts linter warnings as errors.
- 2026-12-18 — The kit's scripts are checked without SC1003, SC2016 and SC2094 in a call
  of their own; no `disable` lines in them and no new rows for them. Recommendation was a
  `disable` line with its reason at each of the three places and a row per kit script;
  chose this, because the kit's files stay untouched and the exception goes as soon as the
  kit lints its scripts itself.
- 2026-12-18 — The call with the exception runs over `scripts/*.sh`, not over a list of the
  six kit scripts; the project's own scripts are named in the second call. So a new script,
  the project's or the kit's, is never left out (EC-2); the project's scripts pass both
  calls, which costs well under a second.
- 2026-12-18 — A proposal to the kit is written after the build (file mode, nothing sent).

## Plan

**Size:** M — the effort is small (four tracked files, some 30 lines), but the intake left
one question open (how to treat the kit's scripts), and the change reaches two parts of the
project, CI and the local gate. No runtime, auth or image path is touched.

**Approach:** Two shellcheck calls in the `check` recipe of the `justfile` and the left-over
CI job out; nothing else moves. Detection: no new tool, framework or language — shellcheck
and actionlint are pinned since the conventions sync. Rejected:
- `# shellcheck disable=` lines with a reason in the three kit scripts, and a row for each:
  the user's decision keeps the kit's files untouched (Decisions).
- Severity `warning`: green without any exception, but it loses SC2086, the mistake this
  feature is about.
- A project script that sorts `scripts/` into kit and own scripts by the kit's snapshot in
  `.claude/template-base/scripts/`: no list to keep, but it ties the gate to the kit's
  internal layout and is a script of its own for what two lines do.
- Keeping the CI job and turning shellcheck on in it: the job `check` runs the same lint
  with the pinned versions already.

### F-041a — Drop the redundant CI job

- `.github/workflows/ci.yml`: the job `workflow-lint` goes, with its comment; the heading
  of the project jobs and `image-build` stay.
- `.claude/convention-overrides.md`, row `.github/workflows/ci.yml`: the reason names only
  `image-build` (F-018, Grype F-032) as the project's job after the template job.
- Proof: the probe of AC-3 (a temporary workflow with `echo $x` fails
  `sh scripts/workflow-lint.sh` with SC2086), `git grep -n "actionlint@"` empty,
  `just check` green.
- Fulfils AC-3 and AC-4.

### F-041b — Lint the scripts in just check

- `justfile`, recipe `check`, after `sh scripts/workflow-lint.sh`:
  `shellcheck -e SC1003,SC2016,SC2094 scripts/*.sh`, then
  `shellcheck scripts/check-runtime-base.sh scripts/release-notes.sh scripts/scan-image.sh`.
  The comment lines above the recipe's summary line say why: the three rules report false
  positives in the kit's `features-index.sh`, `notices.sh` and `privacy-lint.sh`; the
  project's own scripts are checked with every rule in the second call, and a new one of
  its own goes on that list; the exception goes once the kit lints its scripts.
- `.claude/convention-overrides.md`, row `justfile`: the reason adds that `check` runs
  shellcheck over `scripts/*.sh`, the kit's scripts without three rules that report false
  positives in them, until the kit lints them itself (F-041).
- Proof: `just check` green with both calls in its output; the probes of AC-2 (a temporary
  `scripts/probe.sh` and, for a moment, a project and a kit script with `echo $x`, and a
  project script with `echo '$x'`), each removed again; `git status` clean in `scripts/`.
- Kit proposal: `propose-to-template` in file mode into
  `private/template-migration/proposals.md` — `just check` lints `scripts/*.sh` with
  shellcheck, with the three false positives by file, line and rule; nothing is sent.
- Fulfils AC-1, AC-2 and AC-5.

## History

### F-041a — done 2026-12-18

**Implemented:** The CI job `workflow-lint` is gone from `.github/workflows/ci.yml`. It
installed actionlint 1.7.12 with `go install`, outside `mise.toml`, and ran it with
shellcheck turned off. The job `check` covers it: `just check` runs
`scripts/workflow-lint.sh`, actionlint with shellcheck over every workflow, both from
`mise.lock`. CI now runs the jobs `check` and `image-build`, and the registry row for
`ci.yml` names `image-build` as the only project job.

**Decisions:** AC-4's search for `actionlint@` cannot come back empty, because F-013's
history and this file's own text name the string. The proof leaves `features/` out, and
the criterion keeps its wording (the operator's decision).

**Deviation from plan:** none.

**Findings:** The independent review found that the `ci.yml` row, rewritten in this step,
missed a deviation that was there before: the template job pins `jdx/mise-action` at
v5.5.0 (Dependabot, F-040), the template at v5.3.0. The row now names it, as the
`codeql.yml` row does for its pins. Its second finding, the AC-4 search, is the decision
above. No new task.

### F-041b — done 2026-12-18

**Implemented:** `just check` runs shellcheck over `scripts/` in two calls after the
workflow lint (`justfile`, recipe `check`). The first takes every `scripts/*.sh` at the
default severity without SC1003, SC2016 and SC2094, the rules that report false positives
in the kit's `features-index.sh`, `notices.sh` and `privacy-lint.sh`; the second checks
the project's own scripts with every rule. Comment lines above the recipe's summary say
why, and that both calls give way once the kit lints its scripts. The registry row for
`justfile` names the calls; no kit script changed and no row was added. The proposal to
the kit also asks it to pin shellcheck on every host, not only for GitHub projects, and
notes mise's warning that actionlint is deprecated in favour of `jactionlint`.

**Decisions:** none beyond the specification.

**Deviation from plan:** none.

**Findings:** none; the independent review had none either.
