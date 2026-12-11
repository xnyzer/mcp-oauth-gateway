#!/bin/sh
# Release notes — prints the CHANGELOG.md section of one version, the text its GitHub
# release carries, and fails when the changelog has no section for that version.
#
# Usage:
#   sh scripts/release-notes.sh VERSION [CHANGELOG]
#
# VERSION is the release without the leading `v` (0.5.3); CHANGELOG defaults to
# `CHANGELOG.md`. A section starts after its heading `## [VERSION]` and ends before the
# next `## [` heading. release.yml runs this before it builds anything, so a tag without
# its section stops before an image or a release is published — release tags cannot be
# moved (F-039). `just release-notes VERSION` runs it before tagging.
set -eu

if [ $# -lt 1 ] || [ $# -gt 2 ]; then
  echo "usage: sh scripts/release-notes.sh VERSION [CHANGELOG]" >&2
  exit 2
fi
version=$1
changelog=${2:-CHANGELOG.md}

# SemVer as the release tags carry it, so nothing else reaches the awk pattern below.
if ! printf '%s\n' "$version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$'; then
  echo "release-notes: '$version' is not a version like 0.5.3" >&2
  exit 2
fi
if [ ! -r "$changelog" ]; then
  echo "release-notes: cannot read $changelog" >&2
  exit 1
fi

notes=$(awk -v heading="## [$version]" '
  index($0, heading) == 1 { found = 1; next }
  found && /^## \[/ { exit }
  found { print }
' "$changelog")

# A section of blank lines counts as missing: the release would go out without a text.
if [ -z "$(printf '%s' "$notes" | tr -d '[:space:]')" ]; then
  echo "release-notes: $changelog has no section for $version (a heading" \
    "'## [$version]' with text below it)" >&2
  exit 1
fi
printf '%s\n' "$notes"
