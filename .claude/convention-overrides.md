# Convention Overrides

<!-- section:overrides-head -->
Registry of deliberate, project-local deviations from the template conventions.
`/update-conventions` merges template updates into managed files three-way, so a project
addition survives without a row here. A row records **why** a file deviates and how
updates treat it — the Kind column:

- `skip` — the file is never created, changed or offered (e.g. no CI in a local-only
  project).
- `keep` — template changes still merge in; on a conflict the project side wins.
- `adapt` — the file carries spots concretised for this project (`template:adapt`).
- empty — merged normally; the row only documents the reason.

`/step-done` reports changes to managed files that have no row. Paths may be globs
(`.github/**`); several paths can share a row. Deviations that are not about one file go
to the Rules table. Inside a seed zone or a standards fragment, a line that holds nothing
but an HTML comment starting with `override:` and the reason protects just that part.

A Rules row with the Rule `module:NAME` or `fragment:NAME` declines a detection proposal
for good: the skills stop offering that stack module or standards fragment. The Deviation
column says what the project does instead — e.g. Python as a tool language with a
hand-built toolchain instead of the python module. `tool:NAME` does the same for a tool
the template has no convention for: the skills stop proposing it to the template.
`setting:repo-protection` declines the repository protection on GitHub (rulesets and
immutable releases) for good: `/update-conventions` stops offering it.

Since is the date a row was added (`YYYY-MM-DD`).

A deviation needs a reason — "we never got around to it" is drift, not a deviation.
<!-- /section:overrides-head -->

## Files

| Path | Kind | Reason | Since |
|------|------|--------|-------|
| `.github/dependabot.yml` |  | Dependabot keeps dependencies current and stays (F-032): it is part of GitHub, so no third-party app gets write access to an auth boundary; the Go release moves by hand in `go.mod` and the builder (`CODING-STANDARDS.md` §11) | 2026-12-17 |
| `CONTRIBUTING.md` |  | a "Dependency updates" section: how updates land, why a closed Dependabot PR silences a tag that never changes, and that the runtime base moves before a release (F-032; SR-11 asks for a documented update path); how a Go vulnerability without a fix is reviewed and accepted (F-043); a "Releases" section: how a release is cut, what is particular to its protection (releases immutable after 0.5.2, `gh release verify`, unprotected image tags), what to do when a release goes wrong or history must be rewritten, and the API way to switch a ruleset (F-039, F-047); a note in "Setup" on how to skip reformat commits in a local `git blame` (F-046) | 2026-12-09 |
| `.github/workflows/codeql.yml` |  | the codeql-action pins follow Dependabot and run ahead of the template's (F-032) | 2026-12-09 |
| `.github/workflows/ci.yml` |  | a project job after the template job: image-build (image runs and turns healthy, F-018; its OS packages are scanned with Grype, F-032); the mise-action pin follows Dependabot and runs ahead of the template's (F-040) | 2026-11-22 |
| `mise.toml` |  | no `go` pin (the template pins `go = "1.27"`): mise takes the exact release from the go.mod toolchain line (`idiomatic_version_file_enable_tools`), so CI tests the Go that ships; go.mod and the Dockerfile builder move by hand, then `mise lock go` refreshes mise.lock (F-038; `go_release_test.go` fails `just check` while the builder's tag, mise.lock or the Go running the tests names another release, and the image build refuses a builder that does not match, F-036). `grype` for the image scan (F-032) | 2026-11-22 |
| `justfile` |  | `scan-image` (Grype over the image's OS packages) and `check-runtime-base` (the release's runtime base digest is current), F-032; `vulncheck` (govulncheck at a pinned release and the check of reviewed findings, the steps of CI's govulncheck job), F-043; `release-notes` (the changelog section a release publishes, checked before tagging and by release.yml before it builds), F-039; `check` runs shellcheck over `scripts/*.sh`, the kit's scripts without SC1003, SC2016 and SC2094, which report false positives in them, until the kit lints them itself, F-041 | 2026-12-09 |
| `.golangci.yml` |  | gosec and misspell on top of the standard set — a public auth boundary; errcheck/gosec exclusions for tests | 2026-11-22 |
| `.gitignore` |  | project block: key material (`*.pem`, `*.key`, `*.jwks`), runtime data (`data/`: signing keys, token store), Go build and test output | 2026-11-22 |
| `license-policy.txt` |  | `except` for the Thrift sources vendored by the frozen Jaeger exporter (FSF all-permissive, F-033) | 2026-11-22 |
| `SECURITY.md` | adapt | intro and scope concretised for an auth gateway; threat scenarios, fix priority, safe harbor and how dependencies are monitored and fixes announced, specific to it | 2026-11-22 |
| `CODE_OF_CONDUCT.md` | adapt | reporting channel confirmed: the Security tab, as the template proposes | 2026-11-22 |
| `.github/ISSUE_TEMPLATE/bug_report.yml` |  | gateway fields (MCP client, upstream MCP server) and a redaction hint for logs | 2026-11-22 |
| `AI-DISCLOSURE.md` |  | an added section on why this matters for a security tool | 2026-11-22 |

## Rules

| Rule | Deviation | Reason | Since |
|------|-----------|--------|-------|
| _(none)_ | | | |
