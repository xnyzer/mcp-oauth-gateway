---
id: F-046
title: Group the project's own Go imports separately
type: change
status: DONE
size: M
created: 2026-12-12
done: 2026-12-12
depends-on:
superseded-by:
---

# F-046 — Group the project's own Go imports separately

## Intake

**Problem:** `CODING-STANDARDS.md` §4 and §11 ask for imports in three groups — standard
library, third-party, the project's own packages — but no tool checks it. 58 of the 65 Go files
that import the project's own packages list them among the third-party ones, and the rule
surfaced only when the independent review of F-034b flagged a new test file. A rule that nothing
enforces drifts, and every review spends attention on it.

**Goal:** Every Go file groups the standard library, third-party packages and the project's own
packages apart, and `just format`, the pre-commit hook and `just check` keep it so. What stays the
same: the behaviour of the code, and the rule itself, which the kit's Go standards fragment states
the same way.

**Solution sketch:**
- Let the formatter enforce the groups: gci with the sections `standard`, `default` and
  `localmodule`, next to gofmt and goimports (decided in the specification; goimports with
  `local-prefixes` was the other way).
- Reformat the tree once, in a commit of its own that `.git-blame-ignore-revs` lists, so that
  `git blame` skips it.
- `.golangci.yml` is a managed file: extend its row in `.claude/convention-overrides.md`.
- Afterwards propose the setting to the template (`propose-to-template`): the kit's Go module has
  the same gap — its standards fragment asks for the groups, its `.golangci.yml` does not enforce
  them.
- Rejected: dropping the rule from §4 — the project would contradict the kit's Go standards.

**Dependencies:** none.

**Still to analyse:** answered in the specification: gci and goimports agree; GitHub reads
`.git-blame-ignore-revs` by itself, a local `git blame` needs the flag `--ignore-revs-file`.

## Specification

### Acceptance criteria

- [x] AC-1 — Given the tree after F-046, when `golangci-lint fmt --diff` runs, then it prints
  nothing, and every Go file that imports the project's own packages lists them in a group of
  their own after the third-party group. — proof: a second formatter run prints nothing; a
  separate script that does not use gci finds 0 files with mixed groups (61 before);
  `just check` green
- [x] AC-2 — Given a Go file with an own import inside the third-party or the standard-library
  group, when `just check` runs, then it fails with a gci finding that names the file, and
  `just format` regroups it; a file with correct groups gives no finding. — proof: red probe in
  a scratch copy, one own import in the third-party group and one in the standard-library group →
  `just check` fails and names exactly those two files; `just format` restores both byte for byte
- [x] AC-3 — Given the reformat commit, when it is inspected, then it changes only Go files, and
  only import lines and blank lines inside import blocks; at that commit, with the
  `.golangci.yml` from before F-046, `just check` is green. — proof: `be77bf1` holds 61 Go files,
  a line filter finds only import and blank lines, no import line is lost; `just check` green in
  a scratch clone with the old `.golangci.yml`
- [x] AC-4 — Given `.git-blame-ignore-revs` names the reformat commit, when
  `git blame --ignore-revs-file .git-blame-ignore-revs` runs on a reformatted file, then no
  import line is attributed to that commit — only the blank line it inserted before the own
  group, which no earlier commit has; without the flag the commit still shows (nothing is set
  in the git config). GitHub's blame view of such a file says that revisions are ignored. —
  proof: over the 61 files the flag leaves the reformat commit 61 blank lines and no import line,
  without it 44 import lines show; on GitHub the user saw "Ignoring revisions in
  .git-blame-ignore-revs" on `pkg/auth/csrf.go`, with only the blank line left to the commit
- [x] AC-5 — Given the docs after F-046, then `CODING-STANDARDS.md` §11 names gci as the
  formatter that enforces the groups, `CONTRIBUTING.md` says how to skip the reformat in a
  local `git blame`, and the rows for `.golangci.yml`, `justfile` and `CONTRIBUTING.md` in
  `.claude/convention-overrides.md` name the change. — proof: the changed lines in the three
  files read; `just check` and the privacy lint green

### Edge cases

- EC-1 — A generated file (`// Code generated … DO NOT EDIT`, today `pkg/auth/mock.go`) →
  the formatters skip it, even with an own import in the wrong group (tested); a regenerated
  mock keeps mockgen's grouping and fails nothing.
- EC-2 — An own import with an alias, or a blank (`_`) or dot import → it stays in the own
  group: the sections `alias`, `blank` and `dot` are not enabled, so gci sorts by path. None
  exist today.
- EC-3 — An editor that organises imports on save puts a new own import into the third-party
  group → the pre-commit hook's `just format` regroups and re-stages it; if it slips through,
  `just check` and CI fail.
- EC-4 — The module path changes → `localmodule` reads it from `go.mod`, so the groups follow
  without a config change.
- EC-5 — `git blame` on a checkout from before F-046 (e.g. the tag `v0.6.1`) → works as
  before, because no git setting points at the ignore file.

### Non-goals

- No other formatting rule: no gofumpt, no line-length limit, no order inside a group beyond
  what gci and goimports already do.
- No release and no CHANGELOG entry: import order does not change the binary.
- No change to the kit template here: the setting is proposed afterwards with
  `propose-to-template`.

### Tests

- AC-1 → `golangci-lint fmt --diff` empty; `just check` green.
- AC-2 → red probe in a scratch copy: an own import moved into the third-party group, and in a
  second file into the standard-library group → `just check` fails with gci findings for
  exactly those files; `just format` restores them byte for byte; then green.
- AC-3 → `git show --stat` lists only Go files; a line filter over the commit's diff finds no
  changed line that is neither an import nor blank; `just check` at that commit with the old
  `.golangci.yml` green, the full test suite included.
- AC-4 → `git blame --ignore-revs-file` over the 61 files: only the inserted blank lines stay
  with the reformat commit (61 in the trial), without the flag its import lines show too;
  GitHub: manual, after the push — open one reformatted file's blame view.
- AC-5 → read the changed lines; `just check` (features index, privacy lint in the hook).

### Embedding

- Touches `.golangci.yml` (gci and its sections), the comment of the `format` recipe in
  `justfile`, `CODING-STANDARDS.md` §11 (Formatting), `CONTRIBUTING.md` (local blame), the new
  `.git-blame-ignore-revs`, and the 61 Go files whose groups are mixed today.
- `.golangci.yml`, `justfile` and `CONTRIBUTING.md` are managed files with rows in
  `.claude/convention-overrides.md`: the rows are extended. `.git-blame-ignore-revs` is not a
  template file.
- Unchanged and still effective: the pre-commit hook runs `just format` with `stage_fixed`, CI
  runs `just check` — both read `.golangci.yml`, so both pick up gci.
- F-035 (move `CODING-STANDARDS.md` to the kit layout) must carry the changed §11 line; the
  kit's `go-lang` fragment says "gofmt/goimports" and needs the same change — part of the
  template proposal.
- The kit's Go module has the same gap (`.golangci.yml` with gofmt and goimports, no setting):
  `propose-to-template` once F-046 is done.
- Way back: revert both commits; no data, config or runtime effect. No conflict with the goals,
  non-goals or an ADR.

### Open questions

- none

### Decisions

- 2026-12-12 — gci with the sections `standard`, `default`, `localmodule`, added next to gofmt
  and goimports, over goimports with `local-prefixes` (the module path fixed in the config,
  silently stale after a rename, and a per-project spot in the template) and over gci in place
  of goimports (more text to change in the standards and the template, no gain). Trial in a
  scratch copy: all three give the identical change, gci and goimports agree, a second run
  changes nothing.
- 2026-12-12 — The reformat commit is hidden from blame with `.git-blame-ignore-revs` and a note
  in `CONTRIBUTING.md` on the local flag; no `blame.ignoreRevsFile` in `just setup`, because
  `git blame` then aborts on every checkout without the file (tested with git 2.54).
- 2026-12-12 — Two commits: first a pure reformat (only the Go files), made during the build on
  the user's word like a release commit; then step-done's commit with config, docs and booking.
  So blame hides only the mechanical change, and each commit is green on its own (tested: the
  reformatted tree is clean under the old config).

## Plan

**Size:** M — by hand about six files (`.golangci.yml`, `justfile`, `CODING-STANDARDS.md`,
`CONTRIBUTING.md`, `.claude/convention-overrides.md`, the new `.git-blame-ignore-revs`); the 61
Go files are rewritten by the formatter, not by hand. The trial settled the open questions; the
reach is the tooling, the docs and every package.

**Approach:** gci joins gofmt and goimports in `.golangci.yml` with the sections `standard`,
`default`, `localmodule`; `just format` regroups the tree once; the reformat is committed on its
own, and `.git-blame-ignore-revs` names it afterwards. Hook and CI need no change: both read
`.golangci.yml`. Rejected: goimports with `local-prefixes` and gci in place of goimports (see
Decisions); one commit for everything, because blame would then hide the config and doc lines
too.

### F-046a — Enforce the groups and reformat once

- `.golangci.yml`: enable gci with the three sections.
- `just format` once: 61 Go files regrouped. Before the commit: a line filter over the diff
  finds nothing but import and blank lines; the check steps of `just check` run green in a
  scratch clone with the old `.golangci.yml` (AC-3).
- **Reformat commit**, made on the user's word before step-done, only the Go files:
  `style: group the project's own Go imports separately`.
- `justfile`: the comment of `format` names the formatters of `.golangci.yml`.
- `CODING-STANDARDS.md` §11, Formatting: gci enforces the groups (`localmodule` from `go.mod`).
- `.claude/convention-overrides.md`: the rows for `.golangci.yml` and `justfile` name gci.
- Red probe in a scratch copy (AC-2): an own import moved into the third-party group, in a
  second file into the standard-library group → gci findings for exactly those files;
  `just format` restores them byte for byte.
- step-done commits config, docs and booking.
- Fulfils AC-1, AC-2, AC-3; AC-5 for the standards and the two rows.

### F-046b — Hide the reformat from git blame

- `.git-blame-ignore-revs`: a comment line and the full hash of the reformat commit.
- `CONTRIBUTING.md`, Setup: skip the reformat in a local blame with
  `git blame --ignore-revs-file .git-blame-ignore-revs`; no `blame.ignoreRevsFile` setting,
  because blame then aborts on every checkout without the file.
- `.claude/convention-overrides.md`: the `CONTRIBUTING.md` row names the note.
- Local check over the 61 files (AC-4); after the push the user opens one reformatted file's
  blame view on GitHub.
- Fulfils AC-4 and the rest of AC-5.
- Afterwards, not a substep: `propose-to-template` for the kit's Go module — gci in its
  `.golangci.yml`, the Formatting line of the `go-lang` fragment; text only, nothing is sent.

No new tool, endpoint, config value or dependency: gci ships with the pinned golangci-lint.

## History

### F-046a — done 2026-12-12

**Implemented:** `.golangci.yml` enables gci with the sections `standard`, `default` and
`localmodule`, next to gofmt and goimports. `just format`, the pre-commit hook, `just check` and
CI all read that file, so the import groups are enforced without a change to the hook or the
workflow. One formatter run regrouped 61 Go files. That reformat is a commit of its own,
`be77bf1b97bc65d67e15be15731526ee8710c386`; it must not be rewritten, because F-046b names its
hash. `CODING-STANDARDS.md` §11 lists gci as mandatory, and the rows for `.golangci.yml` and
`justfile` in `.claude/convention-overrides.md` give the reason.

**Decisions:** none beyond the specification.

**Deviation from plan:** none.

**Findings:** none; the independent review had none either.

### F-046b — done 2026-12-12

**Implemented:** `.git-blame-ignore-revs` names the reformat commit by its full hash.
`CONTRIBUTING.md`, Setup, gives the flag for a local blame and says why the file does not belong
in the git config; the `CONTRIBUTING.md` row in `.claude/convention-overrides.md` names the note.

**Verified locally (AC-4):** over the 61 files, `git blame` with the flag attributes no import
line to the reformat commit, only the 61 blank lines it inserted; without the flag it shows 44
import lines as well. With a wrong hash in the file the result is the same as without the flag,
and git reports no error, so a typo there goes unnoticed. At the tag `v0.6.1` a plain blame
works, and with `blame.ignoreRevsFile` set it aborts, as the note says.

**Decisions:** none beyond the specification.

**Deviation from plan:** none.

**Findings:** none; the independent review had none either. GitHub's blame view was checked after
the push (AC-4).
