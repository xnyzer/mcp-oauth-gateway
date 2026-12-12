# mcp-oauth-gateway — Coding Standards

Binding rules for every code change. This document is the working instruction — whoever writes or
reviews code follows these rules.

> **Stack note:** The stack is **Go + Ory Fosite** (decided in F-001/F-002; the project is a hard
> fork of `sigbit/mcp-auth-proxy`). The language-agnostic rules below always apply; the
> **Go-specific rules are in §11**.

---

## 1. Mindset

- **No workarounds.** Always fix the root cause. No `// HACK`, no `// TODO: fix later`.
- **Fix errors immediately.** Don't defer, don't ignore, don't dismiss as "pre-existing". Linter/diagnostic warnings count as errors.
- **Use established patterns.** Don't invent your own when a proven one exists. For anything security-critical (crypto, token handling, PKCE, JWKS), use a vetted library — never hand-roll.
- **Code must be production-ready when first written.** No "good enough for now".
- **Dead code is deleted.** No commented-out blocks, no unused imports, no unreachable paths.

---

## 2. Files & structure

### File names
- Use the casing convention of the chosen language (to be specified in F-002). Until then: descriptive, consistent names.
- **Tests** live next to or mirror the code they test, following the language's test convention.
- **Config/deploy**: descriptive names — `Dockerfile`, `docker-compose.yml`, reverse-proxy config, example env file.

### File length
- **Target: under 300 lines.** At 300, check whether it can be split.
- **Hard limit: 500 lines.** Above that, split. Exception: clearly delimited modules with section comments.

### Section comments
Structure large files with ASCII rules:
```
// -- Discovery / metadata -------------------------------------
// -- Token issuance -------------------------------------------
// -- JWKS / key management ------------------------------------
```
Short, descriptive, visually set apart. No rambling block comments.

---

## 3. Functions & methods

- **Target: under 30 lines** — a function does one thing. **Hard limit: 50 lines.** Exception: sequential orchestration functions up to ~80 lines.
- **Naming:** verb first — `issueToken`, `parsePkceChallenge`, `verifyJwks`. Follow the language's casing convention.
- **Booleans:** `is`/`has`/`can`/`should` — `isExpired`, `hasValidPkce`.
- **Exported functions:** explicit return type where the language supports it.
- **Maximum 3 parameters** — beyond that, an options object/struct.

---

## 4. Naming & imports

- **Descriptive names**, no single letters except trivial loop indices. Names reveal intent.
- **No magic values** — named constants for timeouts, token lifetimes, limits.
- **Imports grouped and ordered**: standard library, third-party, local. No unused imports. No wildcard imports where the language allows specificity.

---

## 5. Control flow

- **Early returns / guard clauses** over deep nesting. Handle the error/edge case first, keep the happy path unindented.
- **No deeply nested conditionals** (target max 2-3 levels).
- **Exhaustive handling** of enums/variants — no silent fall-through on auth decisions.

---

## 6. Error handling & resilience

- **Custom error types** with clear names (e.g. `InvalidTokenError`, `PkceMismatchError`, `UpstreamUnavailableError`). Throw/return in the core, handle centrally.
- **Fail-closed:** any error on an auth path results in denial (401/403), never in an authenticated/authorized default. This is the single most important rule for this project.
- **No empty `catch`/error-swallowing.** Never leak internal error details to clients (no stack traces, no internal paths in responses).
- **Graceful degradation:** if the upstream MCP server is down, fail clearly — never serve a degraded but "open" auth path.
- **No unhandled rejections/panics** on request paths.

---

## 7. Security & secrets

- **No hand-rolled crypto.** Token signing/verification, PKCE (S256), and JWKS are built on a vetted OAuth/crypto library. See `THREAT-MODEL.md`.
- **Never commit secrets** — no tokens, passwords, private keys (PEM/JWK), private emails, or deployment IPs/hostnames/key names. Operational internals belong in `private/` (gitignored).
- **All secrets via config/env**; the example env file contains only placeholders and is always complete.
- **Config validation at startup** — missing/invalid values fail fast with a clear message, never silent misbehaviour.
- **Tokens:** audience-bound, short-lived access tokens; PKCE (S256) enforced.
- **No secrets in logs** (mask keys, tokens, bearers). Structured auth logging without leaking credentials.
- **Pinned versions** instead of `latest` for images, tags, and dependencies. **All dependencies permissive-licensed (no GPL/AGPL).**
- **GitHub Actions are pinned to a full commit SHA**, with the release as a trailing comment (`uses: owner/action@<sha> # v1.2.3`) so Dependabot keeps both current. A tag can be moved to other code; a commit cannot. The repository refuses to run any action referenced otherwise (F-032).

---

## 8. Configuration & observability

- **Everything configurable, nothing hardcoded:** endpoints, token lifetimes, limits, upstream URL, ports — via config/env.
- **Structured logging** (JSON where sensible) with log level via env; relevant security events (failed auth, DCR registrations, rate-limit hits) explicitly measurable — without leaking secrets.

---

## 9. Testing

- **Business logic** (token issuance, PKCE verification, DCR caps, fail-closed paths) has unit tests, using the chosen language's standard test framework (to be specified in F-002).
- **Negative tests are mandatory** for an auth boundary: missing token, tampered token, replay, expired token, PKCE downgrade — each must be denied.
- **Prove a new assertion can fail.** A green test is evidence only once you have seen it go red:
  break the thing it guards, watch it fail, restore. This has caught three of our own tests that
  passed for the wrong reason, and the pattern repeats — so check these first:
  - **Reading an aggregate where one record was meant.** A helper that sums a client's records will
    happily answer from an *older* record after the newer one lost the value.
  - **A loose `Contains` on a rendered page.** The string usually appears somewhere else too, so the
    assertion survives the removal of the thing it claims to check. Assert the specific rendering.
  - **An HTTP client that follows redirects.** The status you assert may come from the page the
    redirect landed on, not from the handler under test — which is how a deleted authorization gate
    stayed green.
- **Never commit with red tests.** Fix pre-existing red tests anyway, or report them explicitly.

---

## 10. Commits & git

- **Commit messages in English**, **Conventional Commits**, imperative mood; justify trade-offs briefly in the body (`Decision: X over Y because …`).
- **`Co-Authored-By: Claude <noreply@anthropic.com>`** trailer.
- **Commit email = GitHub noreply** (`12890660+xnyzer@users.noreply.github.com`) — never the private address. Verify before each commit (see the `/coding-kit:step-done` skill / `CONTRIBUTING.md`).
- **Never auto-commit** — always wait for the user's explicit "yes".
- **Focused commits** — one concern per commit.

---

## 11. Language-specific: Go

The stack is **Go + Ory Fosite** (fork of `sigbit/mcp-auth-proxy`).

- **Go version:** pinned to **1.27** (`go.mod`: the `go` line names the language version, the `toolchain` line the exact release every CI job and the vulnerability scan use); the image is built on a `golang:<release>-bookworm` builder, pinned by tag and digest, that carries the same release, and the image build fails when it does not. The tag names the release so that Dependabot proposes every Go release as a version change (F-032). mise takes Go from the `toolchain` line and has no pin of its own in `mise.toml` (F-038). The `toolchain` line and the builder's tag and digest therefore move together, followed by `mise lock go`; `go_release_test.go` fails when the builder's tag, `mise.lock` or the Go running the tests names another release than the `toolchain` line. No `latest`.
- **Module path:** `github.com/xnyzer/mcp-oauth-gateway`.
- **Formatting:** `gofmt`/`goimports`/`gci` are mandatory (CI fails on diff). Imports grouped stdlib → third-party → local (§4); `gci` enforces the groups and takes the local module from `go.mod`, and `just format` fixes them.
- **Linting:** `go vet` clean; `golangci-lint` clean (added in CI). Warnings are errors (§1).
- **Naming:** follow Go conventions — `MixedCaps`, exported identifiers documented; the verb-first/`is`/`has` intent rules (§3) still apply. Package names short, lower-case, no underscores.
- **Errors:** return `error`, never panic on a request path (§6). Wrap with `fmt.Errorf("...: %w", err)`; define sentinel/typed errors for auth failures (`ErrInvalidToken`, `ErrPkceMismatch`). Check every returned error — no `_ =` on auth paths.
- **Context:** thread `context.Context` as the first parameter through request/IO paths; honour cancellation.
- **Concurrency:** no shared state without synchronisation; no goroutine leaks (bounded lifetimes, respect `ctx`).
- **Crypto/OAuth:** use **Ory Fosite** + `golang-jwt` + `golang.org/x/crypto` — never hand-roll (§7, SR-1).
- **Tests:** standard `testing` package, table-driven where it helps; tests live in `_test.go` next to the code. Mocks via `go.uber.org/mock` (already in use). Negative auth tests are mandatory (§9).
- **Adding a field to `idp.Session`: copy it in `Clone`, and test the refresh grant.** The two paths
  carry session state differently, and only one of them is obvious. At the authorize→token exchange
  fosite restores the session from its **stored JSON**, so a new field survives on its own. The
  **refresh** grant instead clones the loaded session in memory and persists the clone — a field
  missing from `Clone` is lost there, silently, and nowhere else. A test that only covers the token
  exchange therefore proves nothing about it (measured in F-025a).
- **Dependencies:** `go.mod`/`go.sum` pinned; `go mod tidy` clean; all permissive (no GPL/AGPL) — verified in CI (§7).
