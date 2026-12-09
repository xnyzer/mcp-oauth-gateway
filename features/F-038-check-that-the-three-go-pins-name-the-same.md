---
id: F-038
title: Check that the three Go pins name the same release
type: change
status: BACKLOG
size:
created: 2026-12-09
done:
depends-on:
superseded-by:
---

# F-038 — Check that the three Go pins name the same release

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
the image carries, and the three pins keep moving together by hand.

**Solution sketch:**
- A small script under `scripts/`, called from the `check` recipe: it reads the `toolchain` line
  of `go.mod`, the `go` pin in `mise.toml` and the release in the builder's `FROM` tag, and fails
  with all three named when they differ.
- Option: mise takes the Go release from `go.mod` instead of a pin of its own, so one pin
  disappears — fewer pins beats checking them.

**Dependencies:** none — it builds on the builder's patch tag from F-032a.

**Still to analyse:** whether mise can read the release from `go.mod`'s `toolchain` line and
still lock checksums for every lockfile platform; a red sample for each pair; whether the change
to the `justfile` needs a row in the convention overrides.
