# private/

Operational internals that must never enter the (potentially public) history — secrets,
deployment notes, customer or personal data, local paths, source prompts, scratch material.

Everything in this directory is gitignored **except this README** (see the `private/*` /
`!private/README.md` rules in `.gitignore`). The directory is tracked only so the convention
stays discoverable; its contents are not. Because this README is tracked, it holds nothing
private: notes belong in another file here, such as `private/notes.md`. The privacy lint
checks this README like every other staged file.

## What goes here

- Secrets and credentials not already provided via env / `.env` (which is itself ignored).
- Deployment internals: real hostnames, IPs, server names, infrastructure notes.
- Personal or customer data, real names, private email addresses.
- Working material with private context (e.g. the original project brief) that must stay out
  of the tracked tree.
- Long drafts (about 40 lines and more) of a feature file, the features index or the goals
  in `CLAUDE.md` while they wait for approval — deleted once the approved text is in place.

## blocklist.txt

Optional: `private/blocklist.txt` — one project-private term per line (`#` starts a
comment): real project names, codenames, customer identifiers. The pre-commit privacy lint
(`scripts/privacy-lint.sh`) blocks any commit whose staged files contain a listed term
(case-insensitive). Like everything here it is gitignored; where it is absent (e.g. in CI),
only the lint's generic patterns run. The opposite case — a value the lint blocks that is
legitimate in this project — belongs in the versioned `privacy-allowlist.txt` in the
project root, one exact value with a reason.

## template-migration/

`/update-conventions` keeps a protocol of every run that works on this project here:
`log-<date>-<from>-to-<to>.md`, one file per run, never overwritten. It names what the
run did with each file, zone and fragment, who decided and why — also for a run that was
aborted. Next to them, `proposals.md` collects what the runs found for the coding kit —
gaps in the template, errors in the kit — as generalized issue texts, one section each:
hand them over and delete the sections you handed over. `comparison.md` is the latest
full comparison of this project with the current template, made on request after a run
or when you ask for it: every deviation with its reason and category, also what earlier
runs kept; each comparison replaces it. Like everything here, these files stay on this
machine; what lasts is versioned elsewhere: registry rows with their reason, deferred
hunks, the commit.

## Rules

- **Never** copy anything from here into a tracked file. The living docs (README, features,
  …) stay free of private information so the project is publishable at any time.
- If something private slips into the tree, move it here and scrub the history before any
  publish.
