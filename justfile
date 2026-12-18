# mcp-oauth-gateway — standard recipes (go module)
#
# `just --list` shows only the last comment line above a recipe, so that line is its
# summary and the details stand before it.

# The name `just dist` uses for the system it runs on, such as linux-x64.
this_system := os() + "-" + replace(replace(arch(), "aarch64", "arm64"), "x86_64", "x64")

default:
    @just --list

# Download dependencies + install git hooks
setup:
    go mod download
    lefthook install

# Run the project locally
dev:
    go run .

# Run the test suite (race detector on)
test:
    go test -race ./...

# Static analysis: vet + golangci-lint (standard set)
lint:
    go vet ./...
    golangci-lint run

# Auto-format (gofmt + goimports + gci via golangci-lint)
format:
    golangci-lint fmt

# Regenerate the tables in features/INDEX.md and align the H1 of the feature files
features-index:
    sh scripts/features-index.sh write

# Renovate does the same weekly where it runs and may execute mise.
# Raise each tool in mise.lock to the newest version of its major
bump-tools:
    mise lock --bump

# The project names its version only in the tag. Run it before you push the tag: a pushed
# tag stays as it is.
# Check a release: tag vX.Y.Z and CHANGELOG.md must fit
[positional-arguments]
release-check tag:
    sh scripts/release.sh check "$1"

# SYSTEMS: macos-arm64, macos-x64, linux-x64, linux-arm64, windows-x64; every machine builds
# all of them. An archive holds all programs of the project, the license notices, README.md,
# CHANGELOG.md and the license files. It is called like the project and the system, without
# a version: so a link to the newest release keeps working. A library has no program and
# gets no archive. Go builds without C code, so a Linux program runs on every distribution;
# a project that needs C sets CGO_ENABLED=1 and can build only for the system it runs on.
# Build the release archives in dist/, for this system or for the SYSTEMS you name
[positional-arguments]
dist *systems=this_system:
    #!/bin/sh
    set -eu
    builds=
    for system in "$@"; do
      case $system in
        macos-arm64) target=darwin/arm64 ;;
        macos-x64) target=darwin/amd64 ;;
        linux-arm64) target=linux/arm64 ;;
        linux-x64) target=linux/amd64 ;;
        windows-x64) target=windows/amd64 ;;
        *)
          echo "dist: unknown system: $system" >&2
          echo "dist: known are macos-arm64, macos-x64, linux-x64, linux-arm64, windows-x64" >&2
          exit 1 ;;
      esac
      builds="$builds $system:$target"
    done
    rm -f dist/*.tar.gz dist/*.zip dist/*.sha256
    tmp=$(mktemp -d)
    trap 'rm -rf "$tmp"' EXIT
    export CGO_ENABLED="${CGO_ENABLED:-0}"
    # The import path of a program; tests alone, which can be package main, too, are none.
    format='{{{{if eq .Name "main"}}{{{{if or .GoFiles .CgoFiles}}{{{{.ImportPath}}{{{{end}}{{{{end}}'
    for build in $builds; do
      system=${build%%:*}
      target=${build#*:}
      export GOOS="${target%/*}" GOARCH="${target#*/}"
      folder="$tmp/mcp-oauth-gateway-$system"
      mkdir -p "$folder"
      # Without C, Go leaves out a program that consists of it and says nothing.
      programs=$(CGO_ENABLED=1 go list -f "$format" ./...)
      if [ "$(go list -f "$format" ./...)" != "$programs" ]; then
        echo "dist: one of these programs needs C, so set CGO_ENABLED=1:" >&2
        echo "$programs" >&2
        exit 1
      fi
      if [ -z "$programs" ]; then
        echo "dist: the project has no program for $system, so there is nothing to pack"
        continue
      fi
      # -trimpath keeps the paths of this machine, and with them the user name, out.
      go build -trimpath -o "$folder/" ./...
      # Of two programs with the same name, Go keeps one without a word.
      if [ "$(ls "$folder" | wc -l)" -ne "$(echo "$programs" | wc -l)" ]; then
        echo "dist: two programs have the same name; these are the programs:" >&2
        echo "$programs" >&2
        exit 1
      fi
      just notices "$target" "$folder/THIRD-PARTY-LICENSES.txt"
      sh scripts/release.sh pack "$folder"
    done

# TARGET is a system as Go names it, such as windows/amd64. A license that
# license-policy.txt does not allow and a module without a license file are errors.
# Write the license texts of all dependencies to FILE (part of dist)
[positional-arguments]
notices target file:
    sh scripts/notices.sh "$1" "$2"

# shellcheck over scripts/ (F-041). The first call takes every script but leaves out
# SC1003, SC2016 and SC2094: they report false positives in the kit's features-index.sh,
# notices.sh and privacy-lint.sh, which stay as the kit ships them. The second call checks
# the project's own scripts with every rule; a new script of the project goes on its list.
# Both give way once the kit lints its scripts itself.
# Full gate — must be green before every commit
check:
    sh scripts/features-index.sh check
    sh scripts/workflow-lint.sh
    shellcheck -e SC1003,SC2016,SC2094 scripts/*.sh
    shellcheck scripts/check-runtime-base.sh scripts/release-notes.sh scripts/scan-image.sh
    @unformatted="$(gofmt -l .)"; if [ -n "$unformatted" ]; then echo "not gofmt-clean:"; echo "$unformatted"; echo "Run: just format"; exit 1; fi
    go vet ./...
    golangci-lint run
    go build -o /dev/null ./...
    go test -race ./...
    just license-check

# Build all packages; programs land in bin/ (ignored by git), libraries only compile
build:
    GOBIN="$PWD/bin" go install ./...

# go-licenses (via mise) lists the libraries the code imports, tests left out. It looks at
# the folder of every module of the project — several when go.work joins them. The modules
# of the project themselves, and what lies below their paths, are not checked. go list
# names the imported modules, too: if go-licenses lists nothing despite them, the gate
# fails.
# License gate (part of check): license-policy.txt must allow every runtime dependency
license-check:
    #!/bin/sh
    set -eu
    tmp=$(mktemp -d)
    trap 'rm -rf "$tmp"' EXIT
    tab=$(printf '\t')
    go list -m > "$tmp/own"
    go list -m -f '{{{{.Dir}}' > "$tmp/folders"
    set --
    while IFS= read -r folder; do
      set -- "$@" "$folder/..."
    done < "$tmp/folders"
    go list -deps -f '{{{{with .Module}}{{{{if not .Main}}{{{{.Path}}{{{{end}}{{{{end}}' "$@" \
      > "$tmp/modules"
    if ! go-licenses report "$@" > "$tmp/report" 2> "$tmp/errors"; then
      cat "$tmp/errors" >&2
      exit 1
    fi
    # The lines of FILE that do not start with a path of the project.
    foreign() {  # FILE
      awk -F , '
        FILENAME == ARGV[1] { own[$0] = 1; next }
        {
          for (module in own) if ($1 == module || index($1, module "/") == 1) next
          print
        }' "$tmp/own" "$1"
    }
    foreign "$tmp/modules" > "$tmp/imported"
    foreign "$tmp/report" > "$tmp/libraries"
    if [ -s "$tmp/imported" ] && [ ! -s "$tmp/libraries" ]; then
      echo "license-check: the code imports modules, but go-licenses listed none" >&2
      exit 1
    fi
    # library,URL,license becomes library<TAB>license.
    sed "s/^\([^,]*\),[^,]*,/\1$tab/" "$tmp/libraries" > "$tmp/list"
    sh scripts/license-check.sh "$tmp/list"

# IMAGE names its source: `registry:ghcr.io/…:0.5.1` reads the registry without Docker,
# `docker:mcp-oauth-gateway:ci` a locally loaded image (details: scripts/scan-image.sh).
# Scan an image's OS packages for known vulnerabilities that have a fix (Grype)
scan-image $image $platform="linux/amd64":
    sh scripts/scan-image.sh "$image" "$platform"

# Run before tagging a release; release.yml runs it too (F-032).
# Fail when the runtime base image is not the registry's current digest for its tag
check-runtime-base:
    sh scripts/check-runtime-base.sh

# Run before tagging a release; release.yml runs it too (F-039).
# Print the CHANGELOG.md section a release of VERSION publishes; fail when there is none
release-notes $version:
    sh scripts/release-notes.sh "$version"

# The vulncheck workflow's govulncheck job, locally (F-043): govulncheck, built with the
# Go release go.mod names, then the check of its findings against the reviewed list.
# Needs the network, so it is not part of `check`. Not a mise tool: mise builds a go:
# tool once, with the Go present at install, and a govulncheck built with an older Go
# cannot load the tree. The workflow's action installs the latest govulncheck; raise
# the pin here when a new release comes out.
# Scan the Go code for known vulnerabilities; fail on any that is not fixed or reviewed
vulncheck:
    #!/bin/sh
    set -eu
    out=$(mktemp)
    trap 'rm -f "$out"' EXIT
    go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 -format json ./... > "$out"
    go run ./tools/vulncheck "$out" .github/vulncheck-accepted.json
