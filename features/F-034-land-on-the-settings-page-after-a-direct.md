---
id: F-034
title: Land on the settings page after a direct login
type: feature
status: DONE
size: L
created: 2026-10-13
done: 2026-12-12
depends-on:
superseded-by:
---

# F-034 — Land on the settings page after a direct login

## Intake

**Problem:** An operator who opens `/.auth/login` directly and logs in is redirected to `/` —
which belongs to the protected proxy surface and answers `{"error":"unauthorized"}`. The login
worked; the landing page is wrong, and the operator has to type the settings address by hand.
The post-login target is the page that sent the browser to the login, and it falls back to `/`
when there was none. Inherited behaviour, noticed by the operator on the passkey check after the
v0.5.0 deployment.

**Idea:** Without a stored target, land where an operator has something to do: the settings
page. The fallback is a constant in the code, never taken from the request, so this opens no
redirect an attacker could steer.

**Solution sketch** (brought to the decided state on 2026-12-12):
- Without a stored target, and for a stored target that fails normalisation (SPEC §1.12), the
  operator account lands on the settings page and every other session on a signed-in view of
  `/.auth/login` — today each of those ends at `/`.
- A visit to `/.auth/login` with a session that is already logged in forwards the operator
  account to the settings page and shows any other session the signed-in view, instead of the
  form.
- A navigation bar on the settings page and the signed-in view: the pages the session may open,
  and "Log out".
- State the defaults in SPEC §1.12, which so far only says how a stored target is normalised.
- No new endpoint, config or dependency. A patch release.

**To be analysed:** settled in the specification — an OIDC login lands on the signed-in view
(R2). A gateway without a settings page exists only in tests (the gateway always wires the user
store), and the same rule covers it.

**Dependencies:** none.

## Specification

### Rules and examples

- **R1 — The operator account lands on the settings page.** A password or passkey login of
  the persisted operator account with no stored target ends on `/.auth/settings`.
  Password login → `302 /.auth/settings`; passkey login → `{"redirect":"/.auth/settings"}`.
  Counter-example: a login whose stored target is `/.idp/auth/abc` (the consent flow) ends there,
  as today.
- **R2 — Any other session lands on the signed-in view.** A login that is not the operator
  account — the OIDC callback, or a password login without a user store — with no stored target
  ends on `/.auth/login`, which shows the signed-in view (R4).
  OIDC callback → `302 /.auth/login` → `200`, "signed in", the navigation bar, no form.
  Counter-example: an OIDC callback with the stored target `/.idp/auth/abc` ends there.
- **R3 — An unsafe stored target falls back to the default of R1/R2, not to `/`.**
  Stored `//evil.example`, `/\evil.example` or `https://evil.example` after a password login →
  `/.auth/settings`; after an OIDC login → `/.auth/login`.
  Counter-example: stored `/.idp/auth/abc?x=1` is kept.
- **R4 — `/.auth/login` knows an existing session.** With an authorized session, `GET
  /.auth/login` sends the operator account to `/.auth/settings` (`302`) and shows any other
  session the signed-in view (`200`): a short text that the login worked, the navigation bar
  (R5), no form, no identity, and no automatic redirect to an OIDC provider. Without an
  authorized session the page is unchanged: the form, or the automatic redirect to a sole
  provider.
  Example: sole OIDC provider, no password, automatic selection on → after the OIDC login the
  browser stays on the signed-in view; there is no loop through the provider.
- **R5 — A navigation bar on every page after the login.** The settings page and the signed-in
  view share a bar at the top: the pages this session may open — today only "Settings", and only
  for the operator account — and "Log out" (the existing `GET /.auth/logout`). It replaces the
  log-out link in the settings page's footer, so log-out has one place. A later page adds one
  entry.
  Operator on the settings page → bar "Settings · Log out", "Settings" marked as the current
  page. OIDC session on the signed-in view → bar "Log out" only.
  Counter-example: an OIDC session never sees a "Settings" link — it would answer `403`.
- **R6 — Post-login targets are fixed paths.** A default target is a constant in the code, never
  taken from the request; `/` is no longer a post-login target anywhere.

"Operator account" means what the settings page already checks (SPEC §1.12): the session's user
ID is the ID of the persisted operator account.

### Acceptance criteria

- [x] AC-1 — Given no stored target, when the operator logs in with the password or a passkey,
  then the password login answers `302` to `/.auth/settings` and the passkey login returns
  `/.auth/settings` as its redirect; given the stored target `/.idp/auth/abc`, then both end
  there instead. — proof: `TestLoginWithoutAStoredTargetLandsOnTheDefault` and
  `TestLoginWithAStoredTargetEndsThere` (password, passkey), `TestPasskeyEnrollmentAndLoginRoundTrip`
- [x] AC-2 — Given no stored target, when an OIDC login completes, then the callback answers
  `302` to `/.auth/login`, and that page answers `200` with the signed-in view — no password
  form, no provider buttons, the navigation bar of AC-5; given the stored target
  `/.idp/auth/abc`, then the callback ends there instead. — proof:
  `TestLoginWithoutAStoredTargetLandsOnTheDefault` and `TestLoginWithAStoredTargetEndsThere`
  (oidc), `TestOIDCLoginLandsOnTheSignedInView`
- [x] AC-3 — Given a stored target that fails normalisation (`//evil.example`,
  `/\evil.example`, `https://evil.example`), when any of the three logins completes, then it ends
  on the default target of its session kind (AC-1, AC-2) and never on `/` or the stored value.
  — proof: `TestLoginWithAnUnsafeStoredTargetLandsOnTheDefault` (four unsafe targets for each of
  the three logins), `TestSafeRedirectTarget`
- [x] AC-4 — Given an authorized operator session, when it opens `/.auth/login`, then the answer
  is `302` to `/.auth/settings`; given an authorized session of another kind, then the answer is
  the signed-in view (`200`); given no authorized session, then the page shows the form as today,
  and with a sole OIDC provider, no password and automatic selection on, it still redirects to
  the provider. — proof: `TestLoginPageSendsTheOperatorToSettings`,
  `TestLoginPageShowsOtherSessionsTheSignedInView`, `TestLoginPageBreaksTheLoopThroughASoleProvider`
  (with and without a session), `TestLoginPageTreatsANonTrueFlagAsLoggedOut`, `TestLoginAutoRedirect`,
  `TestLoginReturnsToRequestedPath`
- [x] AC-5 — Given the settings page or the signed-in view, when it is rendered, then a
  navigation bar at the top lists "Settings" — only for the operator account, marked as current
  on the settings page — and "Log out", and the footer holds no second log-out link; given an
  OIDC session, then its bar has no "Settings" link; following "Log out" ends the session (the
  next visit to `/.auth/settings` goes to the login). — proof:
  `TestSettingsPageCarriesTheNavigationBar`; the bar of other sessions in
  `TestLoginPageShowsOtherSessionsTheSignedInView` and `TestLoginPageTreatsAStaleSessionAsNotTheOperator`
- [x] AC-6 — Given the change, when SPEC §1.12, `CHANGELOG.md` and `docs/VERIFICATION.md` are
  read, then they describe the default targets, the behaviour of `/.auth/login` with a session,
  the signed-in view and the navigation bar. — proof: SPEC §1.12 and `docs/VERIFICATION.md`
  (F-034a, F-034b), the `[0.6.1]` section of `CHANGELOG.md` (release commit `246c2d3`,
  `just release-notes 0.6.1`); the independent reviews of F-034a, F-034b and F-034c
- [x] AC-7 — Given the release, when it is published, then it is an immutable patch release with
  the multi-arch image on GHCR, the operator's instance runs it pinned by digest, and a direct
  login there lands on the settings page. — proof: release workflow green;
  `gh release verify v0.6.1` passes, the release is immutable; GHCR `0.6.1`/`0.6` for
  linux/amd64 and linux/arm64; the operator's instance runs `0.6.1` pinned by digest and healthy;
  the operator logged in directly and landed on the settings page, with the bar, and "Log out"
  ended the session

### Edge cases

- EC-1 — Authorized session whose user is no longer the persisted operator account (the store was
  reset) → signed-in view, not the settings page's `403`.
- EC-2 — The operator lookup on `GET /.auth/login` fails (store error) → the error page; no form,
  no redirect (§6, no silent degradation).
- EC-3 — Session that only holds a pending target from `RequireAuth`, not authorized → the form,
  as today; the target is kept for the login that follows.
- EC-4 — Sole OIDC provider with automatic selection (R4 example) → no redirect loop.
- EC-5 — Upgrade with sessions already open → nothing to migrate; the cookie format is
  unchanged, and an operator who opens `/.auth/login` is sent to the settings page.
- EC-6 — A session flag that is present but not `true` → treated as not logged in on
  `/.auth/login` (the form); `RequireAuth` keeps answering such a session as today.

### Non-goals

- Settings access for OIDC sessions, or a settings page of their own: they keep the `403`.
- Showing who is signed in on the signed-in view.
- Navigation on the consent page (`/.idp/auth/…`): it is a step in a client's authorization, and
  a link away from it would abandon that authorization.
- Turning `GET /.auth/logout` into a CSRF-checked POST: the bar uses the endpoint as it is; a
  forced log-out by a foreign page exists today and is not changed here.
- Any change to where the consent flow lands: a stored target keeps priority.

### Tests

Unit tests in `pkg/auth` (gin + `httptest`, as the existing login, passkey and OIDC tests);
the two tests that assert `/` today change with it. Every new assertion gets a red probe in a
copy in the scratchpad.

- AC-1 → password and passkey login tests without and with a stored target.
- AC-2 → OIDC callback test (mock provider) without and with a stored target; then
  `GET /.auth/login` with that session: `200`, signed-in text, no form.
- AC-3 → table test over the three unsafe values for each of the three consumers.
- AC-4 → `GET /.auth/login` with an operator session, an OIDC session, no session, and the
  sole-provider configuration.
- AC-5 → the rendered settings page (operator) and signed-in view (operator via a stale session,
  OIDC) contain the bar with exactly the expected entries, asserted on the bar itself, not on a
  loose match of the page; following "Log out", then `GET /.auth/settings` → `302` to the login.
- AC-6 → review in `/step-done`; `just check`.
- AC-7 → manual: release workflow green, `gh release verify`, the instance pinned by digest, a
  direct login on the instance lands on the settings page and "Log out" in the bar works.
- EC-1, EC-2, EC-6 → unit tests: a session for another user ID, a store that fails the lookup,
  a non-`true` flag.

### Embedding

- **Code:** `pkg/auth/login.go` (default target, `/.auth/login` with a session),
  `pkg/auth/routes.go` (OIDC callback), `pkg/auth/webauthn.go` (passkey finish), the login and
  settings templates and a template for the bar they share, the tests in `pkg/auth`.
- **Docs:** SPEC §1.12, `CHANGELOG.md` (at the release), `docs/VERIFICATION.md` (a check for
  the landing page). `THREAT-MODEL.md` unchanged: no new endpoint, no new input, the targets are
  constants.
- **Release:** a patch release (0.6.1) by the "Releases" steps in `CONTRIBUTING.md`; tag, release
  and deployment each on the operator's word.
- **No** new endpoint, configuration, dependency or migration; no ADR.

### Decisions

- 2026-12-12 — OIDC and every other non-operator session land on a signed-in view of
  `/.auth/login` instead of `/` or a new endpoint: it ends the error page for every login, adds
  no surface, and also answers the case without a settings page.
- 2026-12-12 — A navigation bar shared by every page after the login, listing only the pages the
  session may open, instead of a landing page for everyone (one click more for the operator) or
  links in the signed-in view alone (no navigation on the settings page). The operator keeps
  landing on the settings page; the footer's log-out link moves into the bar.
- 2026-12-12 — The operator account is recognised by the check the settings page already uses
  (session user ID = persisted operator ID), so a stale session lands on the signed-in view, not
  on a `403`.

## Plan

**Size:** L — the effort alone is M (about eight files, some 250 lines, no open question left),
but the feature changes where all three login paths end and what `/.auth/login` does with a
session: an authentication path, the reach that makes it L.

**Approach:**
- **The default target comes from the consumer, not from a lookup.** Each of the three login
  paths already knows which kind of session it creates: a passkey login and a password login
  with the user store are the operator account, an OIDC login never is (its user ID comes from
  the provider), a password login without a user store neither. So `takeRedirectTarget` takes
  the fallback as a parameter — `SettingsEndpoint` or `LoginEndpoint` — and returns it for a
  missing or unsafe stored target; `/` disappears as a fallback. Rejected: looking up the
  operator account after every login — a store read on the login path that adds no information.
- **Only `GET /.auth/login` looks the session up**, because it sees a session another request
  created. A small helper reads the persisted operator account and compares its ID with the
  session's user ID — the comparison the settings page makes; a store error renders the error
  page (EC-2). The check runs before the automatic redirect to a sole provider, which removes the
  loop of EC-4 by construction.
- **Two small templates instead of a mode in the login page:** `signed_in.html` for the
  signed-in view and `nav.html` with the bar both pages include; the bar gets its entries from
  the handler (settings link yes/no, current page), so the template decides nothing about
  access. Rejected: a signed-in mode inside `login.html`, which carries the forms and the passkey
  script and would grow two unrelated jobs.
- New tests go into a new file in `pkg/auth` (`auth_test.go` is at 440 lines, §2); the two
  tests that assert `/` change in place.
- No new endpoint, configuration or dependency; detection (§2a) has nothing to check.

### F-034a — The login page knows the session, the signed-in view and the navigation bar

- `GET /.auth/login` with an authorized session: operator account → `302` to the settings page;
  any other session → the signed-in view; a store error → the error page; without an authorized
  session, the page as today.
- The templates `signed_in.html` and `nav.html`; the settings page includes the bar and drops
  its footer link.
- Tests for every case of AC-4 and AC-5 and for EC-1 to EC-4 and EC-6, each new assertion with a
  red probe; SPEC §1.12 for the login page with a session, the signed-in view and the bar.
- Runs on its own: logins still end on `/` until F-034b, but a visit to `/.auth/login` with a
  session already lands right.
- Fulfils AC-4, AC-5.

### F-034b — The default post-login targets

- `takeRedirectTarget` with the fallback as a parameter; password login (settings page with the
  user store, signed-in view without), passkey login (settings page), OIDC callback (signed-in
  view).
- The two tests that assert `/` change; new tests for AC-1 to AC-3, the unsafe stored targets as
  a table over all three consumers; red probes.
- SPEC §1.12 for the default targets; `docs/VERIFICATION.md` gets a check that a direct login
  lands on the settings page and that the bar's "Log out" ends the session.
- Fulfils AC-1, AC-2, AC-3, and AC-6 except the changelog.

### F-034c — Release 0.6.1 and deployment

- By the "Releases" steps in `CONTRIBUTING.md`: the release commit with the `CHANGELOG.md`
  section, pushed before `/step-done`; then the tag, the release workflow, `gh release verify`
  and the GHCR tags for both architectures — tag, release and deployment each on the operator's
  word.
- The operator's instance pinned to `0.6.1` by digest, with a way back to `0.6.0`; the live
  check of `docs/VERIFICATION.md`: a direct login lands on the settings page, the bar is there,
  "Log out" ends the session.
- Fulfils AC-6 (changelog), AC-7; EC-5 is seen live.

## History

### F-034a — done 2026-12-12

**Implemented:** `GET /.auth/login` looks at the session before anything else (`handleLogin` in
`pkg/auth/login.go`). A session whose flag is exactly `true` gets no form: `isOperatorSession`
compares the session's user with the persisted operator account — the settings page's
comparison — and sends the operator to `/.auth/settings`; any other session gets the signed-in
view (`templates/signed_in.html`); a store error renders the error page. The check runs before
the automatic redirect to a sole OIDC provider. The settings page and the signed-in view include
the navigation bar of `templates/nav.html`, whose entries the handlers fill (`navData` in
`render.go`): "Settings", marked current, only on the settings page, and "Log out"; the settings
page's footer link is gone. SPEC §1.12 describes the login page with a session, the signed-in
view and the bar. The tests are in `pkg/auth/login_session_test.go`; ten red probes in a copy of
the tree each turned the guarding test red.

**Decisions:**
- The bar is labelled "MCP OAuth Gateway", like the page titles; the build version keeps the
  space the footer link gave it.
- `isOperatorSession` makes exactly the settings page's comparison: a guard against an empty
  user ID was dropped again, because no real session reaches it and it would make the two checks
  differ.
- The OIDC identity in the tests is `someone@idp.example` (the reserved `.example` domain):
  privacy-lint allows `example.com` itself but not a subdomain of it, and blocked the commit of a
  test file this step touches. Changed in all three tests that used it.

**Deviation from plan:**
- `TestPasskeyEnrollmentAndLoginRoundTrip` read the login page twice with a logged-in browser;
  it now reads the passkey button with a fresh browser and takes the session's CSRF token from
  the settings page — a consequence of AC-4.
- EC-6 kept `RequireAuth` as it was; for a flag of another type than `bool` it now answers `401`
  instead of panicking (first finding).

**Findings:**
- Fixed in this step: `RequireAuth` asserted the session flag to `bool` without checking, so a
  flag of another type panicked on the request path — a `500` through the recovery middleware
  instead of the `401` a `false` flag gets. It now reads the flag like the login page does —
  `TestRequireAuthRefusesANonTrueFlag`. Found by the independent review; reachable only through a
  value the gateway never writes into its signed cookie.

### F-034b — done 2026-12-12

**Implemented:** A login without a usable stored target ends on the default target of the session
kind it creates instead of `/`. `takeRedirectTarget` and `safeRedirectTarget` in
`pkg/auth/login.go` take that fallback from the caller: the password login passes
`passwordLoginTarget()` — the settings page with the user store, the signed-in view of
`/.auth/login` without —, the passkey login the settings page, the OIDC callback the signed-in
view. A stored target keeps priority. SPEC §1.12 states the default targets; `docs/VERIFICATION.md`
gets a browser check for the landing page, the bar and "Log out". The tests in
`pkg/auth/login_target_test.go` run all three logins without a stored target, with a valid one
and with four unsafe ones; ten red probes in a copy of the tree each turned the guarding test red.

**Decisions:**
- A stored `/` stays a valid stored target: R6 is about the defaults, and no route behind
  `RequireAuth` is `/`.
- The passkey script of the login page no longer has a fallback of its own: it fell back to `/`
  when the server's answer named no target, which never happens — unreachable code (§1), found
  by the independent review.
- The two new test files of F-034 group the project's own imports separately (§4); the rest of
  the code base does not (last finding).

**Deviation from plan:**
- Of the two tests the plan expected to assert `/`, only the passkey test changed:
  `TestAuthenticationFlow` asserts a stored `/` from its protected test route, which keeps
  priority. `TestSafeRedirectTarget` changed instead, for the fallback parameter, with a fallback
  of its own so that a hard-coded answer cannot pass.
- A test for the password login without a user store (R2), which the plan did not name.

**Findings:**
- Fixed in this step, both found by the independent review, neither reachable through a value
  the gateway writes:
  - `safeRedirectTarget` let a control character through: browsers drop tabs and newlines from a
    URL, so a stored `/<tab>/host` would have redirected to `//host`. Such a target now falls
    back like any unsafe one, and SPEC §1.12 names the rule — `TestSafeRedirectTarget`, the
    fourth unsafe target of `TestLoginWithAnUnsafeStoredTargetLandsOnTheDefault`.
  - The OIDC callback asserted the session's state to a string without checking, so a value of
    another type panicked on the request path, and an empty state would have matched a callback
    without one. Both now render the error page — `TestOIDCCallbackRefusesAnUnusableState`.
- 58 of the 65 Go files that import the project's own packages put them into the third-party
  group; `CODING-STANDARDS.md` §4 asks for a group of their own, and goimports enforces it only
  with `local-prefixes` → a feature of its own, on the operator's word.

### F-034c — done 2026-12-12

**Implemented:** Release 0.6.1: the changes of F-034 became a `[0.6.1]` section of the changelog,
with the note that nothing is to be done besides upgrading, and `CLAUDE.md` named v0.6.1 as
public (release commit `246c2d3`, pushed with the four commits before it; CI, CodeQL and
vulncheck ran green on it). The annotated tag `v0.6.1` started the release workflow, which
published the immutable release — `gh release verify` passes — and the multi-arch image
`0.6.1`/`0.6`. The operator's instance moved from 0.6.0 to 0.6.1, pinned by version and digest
after a backup of the compose file and the data, and came up healthy. Through the public URL
without a session: `/healthz` `200`, `/mcp` `401`, a path outside the allowlist `404`, a dot
segment `400`, `/.auth/settings` redirects to the login, `/.auth/login` shows the form. In the
browser the operator checked the rest: the session from before the upgrade was sent from
`/.auth/login` straight to the settings page (EC-5), the bar showed "Settings" and "Log out",
"Log out" ended the session, and a fresh direct login landed on the settings page. `CLAUDE.md`
names 0.6.1 as deployed.

**Decisions:** Version 0.6.1, a patch release: it fixes the landing page and changes the
operator's pages a little, without any setting or data change.

**Deviation from plan:** none.

**Findings:** The bare domain of the operator's instance answers `{"error":"not_found"}`. That is
the allowlist of F-045 (`/` lies outside `/mcp`), unchanged since 0.6.0. A redirect of `/` to the
login was advised against — without an allowlist `/` belongs to the upstream, and a browser-only
rule would sit in the path check that F-045 hardened — and the operator did not take it up.
