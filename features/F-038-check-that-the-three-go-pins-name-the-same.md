---
id: F-038
title: Read the Go release from go.mod and check every pin against it
type: change
status: DONE
size: M
created: 2026-12-09
done: 2026-12-10
depends-on:
superseded-by:
---

# F-038 — Read the Go release from go.mod and check every pin against it

## Intake

**Problem:** The Go release is pinned in three places that must agree: the `toolchain` line of
`go.mod`, the `go` pin in `mise.toml`, and the tag of the builder image in the `Dockerfile`
(`CODING-STANDARDS.md` §11). Only the image build checks one pair — what the builder image
carries against `go.mod` — and only where Docker runs. Nothing compares `mise.toml` with
`go.mod`: the `toolchain` line is only a minimum and `GOTOOLCHAIN` is `auto`, so a newer
`mise.toml` pin makes `just check` and CI test with another Go than the one that ships — the
failure F-029 found. Nothing compares the builder tag with `go.mod` either; a tag that names
another release than its digest carries misleads Dependabot, which tracks the tag (F-032a).

**Goal:** `just check` fails, without Docker, when the three pins do not name the same release,
and names the ones that differ. What stays the same: the image build's guard keeps checking what
the image carries, and the pins that remain move by hand.

**Solution sketch:**
- mise takes the Go release from the `toolchain` line of `go.mod` instead of a pin of its own,
  so the `go` pin in `mise.toml` disappears — fewer pins beats checking them (decided
  2026-12-10).
- A Go test next to `docs_refs_test.go` compares the release of `go.mod` with the builder's
  `FROM` tag, the Go entry of `mise.lock` and the Go that runs the tests, and fails with every
  difference named.

**Dependencies:** none — it builds on the builder's patch tag from F-032a.

**Still to analyse:** answered in the specification (Decisions).

## Specification

### Acceptance criteria

- [x] AC-1 — Given `mise.toml` without a `go` pin and with `go` in
  `idiomatic_version_file_enable_tools`, when mise resolves Go in the project, then it selects
  the release of `go.mod`'s `toolchain` line, and `mise lock` keeps the Go entry of `mise.lock`
  with a checksum for every lockfile platform. Negative: a `toolchain` line that names a release
  missing from `mise.lock` makes `mise install --locked` fail, as CI runs it. — proof: `mise
  current go` names 1.27.5 with `go.mod` as its source; `mise lock go` leaves `mise.lock`
  unchanged (`git diff` empty), its Go entry with checksums for all seven platforms; red sample
  in a scratch copy: `toolchain go1.27.6` without `mise lock` makes `mise install --locked
  --dry-run` exit 1 with "go@1.27.6 is not in the lockfile"; CI's locked install confirms it on
  the push
- [x] AC-2 — Given the builder's `FROM` tag, the Go entry of `mise.lock` and the Go running the
  tests all name the release of `go.mod`'s `toolchain` line, when `just check` runs, then the new
  test passes. Negative: when any of them names another release, the test fails without Docker,
  and its message names each place that differs with its release next to the one `go.mod`
  names. — proof: `TestGoReleasePinsMatchGoMod` passes on the repository and `just check`
  is green; red samples in a scratch copy each exit 1 and name the differing place: builder tag
  1.27.6, the tests run on go1.27.4 (`GOTOOLCHAIN=local`), the Go entry of `mise.lock` 1.27.4;
  `TestGoReleaseMismatches` covers each place alone and all three at once
- [x] AC-3 — Given a `go.mod` without a `toolchain` line, a `Dockerfile` without a `golang:`
  builder tag, or a `mise.lock` without a Go entry, when the test runs, then it fails and says
  which pin it could not read — a pin the test cannot read never passes. — proof:
  `TestReadGoReleasePins` — `go.mod` without `toolchain` line, `Dockerfile` without `golang:`
  builder tag and `mise.lock` without Go entry each fail with their exact message;
  `TestReadGoReleasePinsNamesEveryMissingFile` names all three missing files
- [x] AC-4 — Given the documents that describe the Go pins — `CODING-STANDARDS.md` §11,
  `CONTRIBUTING.md` ("Dependency updates") and the `mise.toml` row of the convention overrides —
  when F-038 is done, then they name the pins that move by hand (`go.mod`'s `toolchain` line, the
  builder's tag and digest) and the test, and none of them still asks to move a `go` pin in
  `mise.toml`. — proof: `CODING-STANDARDS.md` §11, `CONTRIBUTING.md` ("Dependency updates") and
  the `mise.toml` row of the convention overrides name `go.mod` and the builder as the pins moved
  by hand, `mise lock go` and `go_release_test.go`; no living document still asks to move a `go`
  pin in `mise.toml` (search, F-038a)

### Edge cases

- EC-1 — `go mod tidy` drops the `toolchain` line because the `go` line names the same release →
  the test fails and says so (AC-3), as the image build's guard does; the `go` line keeps the
  language version (`CODING-STANDARDS.md` §11).
- EC-2 — `go test` runs outside mise on another installed Go → the test fails and names both
  releases. With an older local Go, Go itself switches to the `toolchain` release
  (`GOTOOLCHAIN=auto`) and the test passes.
- EC-3 — A mise without support for reading `go.mod` selects no Go or another one → the check on
  the running Go fails with both releases named; CI installs the current mise.
- EC-4 — A Dependabot go-modules PR raises the `toolchain` line → CI's locked install fails,
  because `mise.lock` lacks the release; such an update needs the builder anyway and lands by
  hand (`CONTRIBUTING.md`).
- EC-5 — A Dependabot PR for the builder image → stays red as before; besides the image build,
  the `check` job now fails too, naming tag and `go.mod`.

### Non-goals

- Moving the pins automatically — they stay manual (F-032: Dependabot, no Renovate).
- Checking the builder's digest against its tag — the image build's guard checks what the image
  carries.
- Proposing the `go.mod` source to the template — offered after the build
  (`propose-to-template`), not part of F-038.

### Tests

- AC-1 → `mise current go` names the release from `go.mod`; `mise lock` leaves `mise.lock`
  unchanged (`git diff` empty); red sample in a scratch copy: a moved `toolchain` line makes
  `mise install --locked --dry-run` fail; CI's locked install on the push.
- AC-2 → a table test of the comparison: agreeing pins pass; each place differing alone, and all
  three at once, fail with the expected message; the test over the repository's files passes;
  red sample: that test run in a scratch copy with another builder tag fails.
- AC-3 → table cases for each unreadable pin, each failing with its message.
- AC-4 → no living document outside the feature records still asks to move a `go` pin in
  `mise.toml` (search); the three passages read against the new state.

### Embedding

- Touches `mise.toml` (managed; its row in `.claude/convention-overrides.md` changes its
  reason), `mise.lock` (its Go entry stays the same — verified with mise 2026.12.2 for all seven
  platforms), a new test file in the root package, `CODING-STANDARDS.md` §11 and
  `CONTRIBUTING.md`. The `justfile`, the `Dockerfile` and `SPEC.md` §3.3 stay as they are.
- CI: the `check` job installs Go through mise-action's `mise install --locked`, now from
  `go.mod`; vulncheck (`go-version-file: go.mod`), CodeQL (autobuild) and the release build in
  Docker already follow `go.mod`.
- Dependabot: EC-4 and EC-5. `CONTRIBUTING.md` already says the builder lands by hand with
  `go.mod`.
- Template: the go module pins `go = "1.27"` in `mise.toml`; the project already deviates (an
  exact pin, registered). The next template sync (F-041) sees the line removed; the row says why.
- Locally the `go` of the project comes from `go.mod`; after a change of the `toolchain` line,
  `mise install` fetches the release.
- No follow-up F-number.

### Open questions

None.

### Decisions

- 2026-12-10 — mise reads the Go release from `go.mod`'s `toolchain` line, and the `go` pin in
  `mise.toml` goes (operator, as recommended): removing a pin beats checking it. With mise
  2026.12.2 the Go entry of `mise.lock` stays the same, with checksums for all seven platforms.
- 2026-12-10 — The check is a Go test in the root package next to `docs_refs_test.go`, not a
  shell script (operator, as recommended): it runs under `go test` in `just check` and CI
  without a change to the managed `justfile`, its failing cases stay as test cases, and it adds
  no shell script that nothing lints (F-041).
- 2026-12-10 — The test also compares the Go that runs it (operator, as recommended): that is
  the failure of F-029 itself.
- 2026-12-10 — The test includes `mise.lock` (operator, as recommended): a forgotten `mise lock`
  fails locally, not only after the push.

## Plan

**Size:** M — six files, among them a new test of about 150 lines; the mise trial settled the
only uncertain point; the reach is the Go toolchain of `just check` and CI.

**Approach:** mise reads Go from `go.mod` (setting `idiomatic_version_file_enable_tools`), and a
Go test in the root package reads four releases — `go.mod`'s `toolchain` line, the builder's
`FROM` tag, the Go entry of `mise.lock` and the Go running the test (`runtime.Version()`) —
compares the last three with the first, and reports every difference in one failure. The
readers are plain line matches with the standard library, so no parser and no new dependency.
Rejected: a shell script in the `check` recipe (Decisions).

### F-038a — mise takes Go from go.mod

- `mise.toml`: the `go` pin goes; `[settings]` gets `idiomatic_version_file_enable_tools =
  ["go"]` with a comment naming `go.mod` as the source. `mise lock` leaves the Go entry of
  `mise.lock` unchanged (`git diff`); `mise current go` names the release from `go.mod`.
- `CODING-STANDARDS.md` §11, `CONTRIBUTING.md` ("Dependency updates") and the `mise.toml` row of
  the convention overrides name `go.mod` as the source and `mise lock` after a change.
- Red sample in a scratch copy: a moved `toolchain` line makes `mise install --locked --dry-run`
  fail.
- Fulfils AC-1 and the part of AC-4 about the `mise.toml` pin.

### F-038b — The test compares every pin with go.mod

- A new test file next to `docs_refs_test.go`: a reader per release that fails with the file and
  what it looked for; a comparison that lists every difference; a test over the repository's
  files and the running Go; table tests for agreement, each difference alone, all at once, and
  each unreadable pin.
- `CODING-STANDARDS.md` §11 and `CONTRIBUTING.md` name the test.
- Red samples in a scratch copy: another builder tag fails the repository test; the same test
  under `GOTOOLCHAIN=go1.27.4` fails on the running Go (that download into Go's module cache is
  asked for first).
- Fulfils AC-2, AC-3 and the rest of AC-4.

No new framework, dependency or tool; detection skipped.

## History

### F-038a — done 2026-12-10

**Implemented:** `mise.toml` has no `go` pin any more; `[settings]` sets
`idiomatic_version_file_enable_tools = ["go"]`, so mise takes Go from the `toolchain` line of
`go.mod`. `CODING-STANDARDS.md` §11, `CONTRIBUTING.md` ("Dependency updates") and the convention
overrides name `go.mod` and the builder as the places that move by hand, followed by
`mise lock go`; the error message of the image build's guard no longer asks to move
`mise.toml`.

**Decisions:** none beyond the specification.

**Deviation from plan:** two texts more, because both still asked to move the `go` pin in
`mise.toml`: the error message of the image build's guard in the `Dockerfile` (only the message
changed, not the check) and the `renovate.json` row of the convention overrides.

**Findings:**
- `mise lock` warns that `mise.lock` uses lockfile format 4, as it did before this step;
  `mise lock --upgrade` changes one line to format 5, which older mise releases cannot read
  → a candidate for F-041.
- The independent review found the `mise.toml` row of the convention overrides without
  `mise lock go`; fixed.

### F-038b — done 2026-12-10

**Implemented:** `go_release_test.go` in the root package reads the release from `go.mod`'s
`toolchain` line, the `Dockerfile`'s `golang:` builder tag and the Go entry of `mise.lock`, one
pattern each, adds the Go running the tests (`runtime.Version()`), and fails `go test` with
every place that names another release than `go.mod` — place, release and what to move. A pin
it cannot read fails it with the file and the form it looked for. Table tests cover agreement,
each difference alone and all at once, each unreadable pin and missing files.
`CODING-STANDARDS.md` §11, `CONTRIBUTING.md` and the `mise.toml` row of the convention
overrides name the test.

**Decisions:** none beyond the specification.

**Deviation from plan:** the red sample for the running Go used the go1.27.4 that mise had
installed, run with `GOTOOLCHAIN=local`, instead of downloading it through
`GOTOOLCHAIN=go1.27.4`; the `mise.toml` row of the convention overrides names the test too,
which AC-4 asks for and the plan had left out.

**Findings:**
- The independent review found the `mise.toml` row without the test and an unreachable branch
  in the test's fixture helper; both fixed.
- Taking the Go release from `go.mod` could suit the template's go module, which pins
  `go = "1.27"` → `propose-to-template` offered.
