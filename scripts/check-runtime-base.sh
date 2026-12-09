#!/bin/sh
# Runtime base check — fails when the runtime base image pinned in the Dockerfile is not
# the registry's current digest for its tag.
#
# Usage:
#   sh scripts/check-runtime-base.sh [DOCKERFILE]
#
# DOCKERFILE defaults to `Dockerfile`. The runtime base is the last `FROM` line, pinned as
# `host/repository:tag@sha256:digest`. Dependabot does not track it: the tag never changes,
# and a closed Dependabot pull request blocks it for good (F-032, CONTRIBUTING.md). The
# digest only matters where a release is built, so `just check-runtime-base` runs before
# tagging and release.yml runs this script before it builds. An unreachable registry fails
# the check — a release waits rather than ship a base nobody compared.
set -eu

dockerfile=${1:-Dockerfile}

# The image reference of the last FROM line: the one word that carries a digest.
ref=$(awk 'toupper($1) == "FROM" {
  ref = ""
  for (i = 2; i <= NF; i++) if ($i ~ /@sha256:/) ref = $i
} END { print ref }' "$dockerfile")
if [ -z "$ref" ]; then
  echo "check-runtime-base: the last FROM in $dockerfile is not pinned as" \
    "image:tag@sha256:digest" >&2
  exit 1
fi

pinned=${ref##*@}
image=${ref%@*}
tag=${image##*:}
name=${image%:*}
host=${name%%/*}
repository=${name#*/}
if [ "$tag" = "$image" ] || [ "$host" = "$name" ]; then
  echo "check-runtime-base: $ref needs a registry host and a tag to compare against" >&2
  exit 1
fi

# HEAD on the tag with the index media types answers with the digest of the multi-arch
# index — the digest the Dockerfile pins. Public registries such as gcr.io answer without
# a token; one that demands a token fails here, loudly.
if ! headers=$(curl -fsSI \
  -H "Accept: application/vnd.oci.image.index.v1+json" \
  -H "Accept: application/vnd.docker.distribution.manifest.list.v2+json" \
  "https://$host/v2/$repository/manifests/$tag"); then
  echo "check-runtime-base: could not read the current digest of $image from $host" >&2
  exit 1
fi
current=$(printf '%s\n' "$headers" | tr -d '\r' |
  awk 'tolower($1) == "docker-content-digest:" { print $2 }')
if [ -z "$current" ]; then
  echo "check-runtime-base: $host sent no digest for $image" >&2
  exit 1
fi

if [ "$current" != "$pinned" ]; then
  echo "check-runtime-base: $image is pinned to $pinned, but the registry serves $current." >&2
  echo "Move the runtime digest in $dockerfile before the release." >&2
  exit 1
fi
echo "check-runtime-base: $image is current ($pinned)"
