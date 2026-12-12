---
id: F-046
title: Group the project's own Go imports separately
type: change
status: BACKLOG
size:
created: 2026-12-12
done:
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
- Let the formatter enforce the groups. Two ways: goimports with `local-prefixes`, which needs the
  module path, or the gci formatter with the sections `standard`, `default` and `localmodule`,
  which finds the module itself. The choice falls in prep-step, against the current golangci-lint
  documentation.
- Reformat the tree once, in a commit of its own that `.git-blame-ignore-revs` lists, so that
  `git blame` skips it.
- `.golangci.yml` is a managed file: extend its row in `.claude/convention-overrides.md`.
- Afterwards propose the setting to the template (`propose-to-template`): the kit's Go module has
  the same gap — its standards fragment asks for the groups, its `.golangci.yml` does not enforce
  them.
- Rejected: dropping the rule from §4 — the project would contradict the kit's Go standards.

**Dependencies:** none.

**Still to analyse:**
- gci or goimports, and whether the two formatters can run together without fighting over the
  groups.
- What GitHub's blame view and a local `git blame` need to honour `.git-blame-ignore-revs`.
