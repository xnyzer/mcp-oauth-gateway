#!/bin/sh
# License notices — writes the license texts of everything a Go program for one system
# contains, for `just dist`.
#
#   sh scripts/notices.sh TARGET FILE
#
# TARGET is a system as Go names it, GOOS/GOARCH, such as windows/amd64. FILE gets the
# license of Go itself, then every license and notice file of the modules: those in the
# folder of a package and in the folders above it, up to the root of its module.
#
# license-policy.txt decides first (`just license-check`). It has to for each system: a
# program can contain modules that only its system needs, which the gate on this machine
# has not seen. go-licenses, which that check uses, knows one file for each package; here
# it would lose a second license and every NOTICE, so the files are collected directly.
#
# CGO_ENABLED is 0 unless it is set, as in `just dist`: it decides which packages are part
# of the program.
#
# Exit code: 0 when FILE is complete, 1 when a license is not allowed, a module has no
# license file or a tool fails, 2 for wrong arguments.
set -eu

if [ $# -ne 2 ]; then
  echo "usage: sh scripts/notices.sh GOOS/GOARCH FILE" >&2
  exit 2
fi
export GOOS="${1%/*}" GOARCH="${1#*/}" CGO_ENABLED="${CGO_ENABLED:-0}"
notices=$2

just license-check

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
tab=$(printf '\t')
line=$(printf '%080d' 0 | tr 0 =)

# A line for each package that is not from the project or Go itself: its module with the
# version, the folder of the module (empty when the project has a vendor folder) and its own.
format='{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}{{"\t"}}{{.Dir}}{{"\t"}}{{$.Dir}}{{end}}{{end}}'
go list -deps -f "$format" ./... > "$tmp/packages"

# A line for each folder to look into: module, folder, its path inside of the module.
# Windows writes paths with backslashes, a shell needs slashes.
tr '\\' / < "$tmp/packages" > "$tmp/with-slashes"
awk -F '\t' '
  {
    root = $2
    if (root == "") {
      split($1, module, " ")
      vendored = "/vendor/" module[1]
      root = substr($3, 1, index($3, vendored) + length(vendored) - 1)
    }
    for (dir = $3; index(dir "/", root "/") == 1; sub(/\/[^\/]*$/, "", dir))
      if (!seen[$1, dir]++) print $1 "\t" dir "\t" substr(dir "/", length(root) + 2)
  }' "$tmp/with-slashes" > "$tmp/folders"
LC_ALL=C sort "$tmp/folders" > "$tmp/sorted"

# A line for each license or notice file: module, its path inside of the module, its path.
while IFS=$tab read -r module dir inside; do
  for file in "$dir"/*; do
    [ ! -f "$file" ] || printf '%s\t%s\t%s\n' "$module" "$inside${file##*/}" "$file"
  done
done < "$tmp/sorted" > "$tmp/files"
awk -F '\t' '
  { name = tolower($2); sub(/.*\//, "", name) }
  name ~ /^((un)?licen[cs]e|copying|copyright|notice|patents)/ && name !~ /\.go$/
' "$tmp/files" > "$tmp/texts"

add_text() {  # HEADING FILE
  printf '\n%s\n%s\n%s\n\n' "$line" "$1" "$line"
  cat "$2"
}

cat > "$notices" <<'TEXT'
LICENSES OF THIRD-PARTY SOFTWARE

The programs in this archive are built with Go and the modules named below. Each section
names a module and one of its files with a license or a notice.
TEXT
add_text "Standard library and runtime of Go, $(go env GOVERSION) - LICENSE" \
  "$(go env GOROOT)/LICENSE" >> "$notices"

while IFS=$tab read -r module inside file; do
  add_text "$module - $inside" "$file" >> "$notices"
done < "$tmp/texts"

# Every module needs at least one text.
cut -f 1 "$tmp/packages" | LC_ALL=C sort -u > "$tmp/modules"
cut -f 1 "$tmp/texts" | LC_ALL=C sort -u > "$tmp/with-text"
LC_ALL=C comm -23 "$tmp/modules" "$tmp/with-text" > "$tmp/missing"
if [ -s "$tmp/missing" ]; then
  sed 's/^/notices: no license file in /' "$tmp/missing" >&2
  exit 1
fi
