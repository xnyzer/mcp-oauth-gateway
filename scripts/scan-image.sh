#!/bin/sh
# Image scan — fails when the OS packages of a container image have a known vulnerability
# that has a fix, or when the scan finds no OS packages at all.
#
# Usage:
#   sh scripts/scan-image.sh IMAGE [PLATFORM]
#
# IMAGE names its source for Grype: `registry:ghcr.io/…:0.5.1` reads the registry without
# Docker, `docker:mcp-oauth-gateway:ci` a locally loaded image. PLATFORM defaults to
# linux/amd64. The gateway binary is excluded — govulncheck and Dependabot cover Go
# (F-032) — so the scan sees the packages of the runtime base.
#
# The vulnerabilities that have a fix are counted here instead of through Grype's
# --fail-on: its lowest threshold, negligible, still lets through a finding whose severity
# is not assigned yet, which Debian often has while the fix is already out. A scan that
# finds no OS packages fails too — it would prove nothing.
set -eu

if [ "$#" -lt 1 ]; then
  echo "usage: sh scripts/scan-image.sh IMAGE [PLATFORM]" >&2
  exit 2
fi
image=$1
platform=${2:-linux/amd64}

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
# A Go template for Grype's report: the number of matches left after --only-fixed.
printf '%s\n' '{{len .Matches}}' > "$work/count.tmpl"

grype "$image" --platform "$platform" \
  --exclude /usr/local/bin/mcp-oauth-gateway \
  --only-fixed \
  -o table \
  -o "cyclonedx-json=$work/sbom.json" \
  -o "template=$work/count" -t "$work/count.tmpl"

# The OS packages Grype read, by name, from the package URLs in its report.
packages=$(grep -E -o '"purl": *"pkg:(deb|apk|rpm)/[^"@]*' "$work/sbom.json" |
  sed 's|.*/||' | sort -u | tr '\n' ' ')
if [ -z "$packages" ]; then
  echo "scan-image: no OS packages found in $image ($platform) — the scan proves nothing" >&2
  exit 1
fi
echo "OS packages scanned in $image ($platform): $packages"

fixable=$(tr -d '[:space:]' < "$work/count")
case $fixable in
  '' | *[!0-9]*)
    echo "scan-image: Grype wrote no match count for $image ($platform)" >&2
    exit 1
    ;;
  0) ;;
  *)
    echo "scan-image: $fixable known vulnerabilities with a fix in the OS packages of $image ($platform)" >&2
    exit 1
    ;;
esac
