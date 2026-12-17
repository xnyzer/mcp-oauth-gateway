#!/bin/sh
# Lints the GitHub Actions workflows of this project with actionlint — part of
# `just check`, so local runs and CI check the same.
#
#   sh scripts/workflow-lint.sh
#
# Without a folder .github/workflows (a project on another host) there is nothing to
# lint: no output, exit 0. Otherwise actionlint must be on the PATH — mise installs it
# together with shellcheck, which actionlint runs on the run: steps. Without actionlint
# the script says so and exits 1; with it, it runs actionlint in the root of the project
# and passes on its findings and its exit code. actionlint finds the workflows through the
# git repository of the project (outside one it stops with exit 3) and reads its own
# settings from .github/actionlint.yaml, if the project has one.

set -u

cd "$(dirname "$0")/.." || exit 1

[ -d .github/workflows ] || exit 0

if ! command -v actionlint > /dev/null 2>&1; then
  printf 'workflow-lint: .github/workflows exists, but actionlint is missing; run: mise install\n' >&2
  exit 1
fi

exec actionlint
