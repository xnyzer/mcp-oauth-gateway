#!/bin/sh
# Release helper — says whether a version is ready to be released, prints the text of its
# release and packs the archives for it.
#
#   sh scripts/release.sh check TAG [VERSIONS]
#   sh scripts/release.sh notes TAG
#   sh scripts/release.sh pack FOLDER
#
# TAG has the form vX.Y.Z: three numbers without leading zeros and without a suffix such
# as -rc.1.
#
#   check  CHANGELOG.md must have a section for the version, and every version in VERSIONS
#          must be that of the tag. `just release-check` fills VERSIONS: one line
#          "<place> <version>" for each place of the project that names its version. A
#          project that has none in a file (go, docs-only) leaves VERSIONS out; an empty
#          one is a finding. All findings are reported, not only the first.
#   notes  prints the section without its heading and without blank lines around it.
#   pack   makes an archive from FOLDER, where `just dist` has put what the project ships
#          for one system: the programs and the license notices of what is inside them. It
#          adds README.md, CHANGELOG.md and the license files of the project. The archive
#          and its SHA-256 file land in dist/ and have the name of the folder: a .zip when
#          its name ends in windows-x64, else a .tar.gz.
#
# check and notes only read. pack writes to FOLDER and to dist/.
#
# The section of a version starts with the heading "## [X.Y.Z] - YYYY-MM-DD" and ends at
# the next heading of that level; a line inside a code block or an HTML comment is no
# heading. It needs content: headings, HTML comments and link definitions such as
# "[1.2.0]: https://…" alone are none. Other sections, "## [Unreleased]" included, do not
# matter.
#
# Exit code: 0 when all is well, 1 on a finding, 2 for wrong arguments. Messages about
# findings go to standard error.
set -eu

case ${1:-}:$# in
  check:2 | check:3 | notes:2 | pack:2) ;;
  *)
    echo "usage: sh scripts/release.sh check TAG [VERSIONS] | notes TAG | pack FOLDER" >&2
    exit 2 ;;
esac
command=$1

# --- pack -----------------------------------------------------------------------

# Puts the files every archive contains into FOLDER.
add_project_files() {  # FOLDER
  for file in README.md CHANGELOG.md; do
    if [ ! -f "$file" ]; then
      echo "release: $file is missing; every archive contains it" >&2
      return 1
    fi
    cp "$file" "$1/"
  done
  has_license=no
  for file in LICENSE* LICENCE* COPYING* NOTICE*; do
    [ -e "$file" ] || continue
    cp -R "$file" "$1/" # -R: LICENSES/ is a folder
    has_license=yes
  done
  if [ "$has_license" = no ]; then
    echo "release: the project has no license file, so the archive has none either" >&2
  fi
}

# Nothing about this machine goes into an archive: no name of a user, no extended
# attributes of macOS, neither as such nor in a second file "._NAME" beside each file
# (COPYFILE_DISABLE). The files belong to root, not to whoever has the same user id where
# somebody unpacks them.
write_tar_gz() {  # ARCHIVE PARENT NAME
  case $(tar --version) in
    bsdtar*)
      COPYFILE_DISABLE=1 tar -c -z -f "$1" --uid 0 --gid 0 --numeric-owner --no-xattrs \
        -C "$2" "$3" ;;
    *) tar -c -z -f "$1" --owner=0 --group=0 --numeric-owner -C "$2" "$3" ;;
  esac
}

# bsdtar writes ZIP files, too. It is the tar of macOS and the one Windows itself has; in
# Git Bash, tar alone is GNU tar, which cannot.
write_zip() {  # ARCHIVE PARENT NAME
  for tar in "${SYSTEMROOT:-}/System32/tar.exe" tar; do
    case $("$tar" --version 2> /dev/null) in
      bsdtar*)
        "$tar" -a -c -f "$1" --uid 0 --gid 0 --numeric-owner -C "$2" "$3"
        return ;;
    esac
  done
  archive_path=$PWD/$1
  (cd "$2" && zip -q -r -X "$archive_path" "$3")
}

# The form sha256sum -c and shasum -c read: hash and name of the file, without a folder.
write_checksum() {  # ARCHIVE
  if command -v sha256sum > /dev/null; then
    (cd dist && sha256sum "$1" > "$1.sha256")
  else
    (cd dist && shasum -a 256 "$1" > "$1.sha256")
  fi
}

pack() {  # FOLDER
  if [ ! -d "$1" ]; then
    echo "release: there is no folder $1" >&2
    return 1
  fi
  name=$(basename "$1")
  parent=$(dirname "$1")
  add_project_files "$1"
  mkdir -p dist
  case $name in
    *-windows-x64)
      archive=$name.zip
      rm -f "dist/$archive" # zip adds to a file that exists
      write_zip "dist/$archive" "$parent" "$name" ;;
    *)
      archive=$name.tar.gz
      write_tar_gz "dist/$archive" "$parent" "$name" ;;
  esac
  write_checksum "$archive"
  echo "release: dist/$archive"
}

if [ "$command" = pack ]; then
  cd "$(dirname "$0")/.."
  pack "$2"
  exit
fi

# --- check and notes ------------------------------------------------------------

tag=$2

# One line of exactly this form; a second line in the argument is refused, too.
if ! printf '%s\n' "$tag" | awk '
  !/^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$/ { bad = 1 }
  END { exit bad || NR != 1 }'; then
  printf 'release: the tag must have the form vX.Y.Z, such as v1.2.0, not: %s\n' "$tag" >&2
  exit 1
fi
version=${tag#v}

cd "$(dirname "$0")/.."

# Prints the text of the section; without a sound section it says why and fails.
print_section() {
  if [ ! -r CHANGELOG.md ]; then
    printf 'release: CHANGELOG.md is missing; it needs a section "## [%s] - YYYY-MM-DD"\n' \
      "$version" >&2
    return 1
  fi
  awk -v version="$version" '
    function fail(message) {
      print "release: CHANGELOG.md " message | "cat 1>&2"
      failed = 1
      exit 1
    }

    # What LINE is: "text", "code" or "comment". BLOCK remembers what is still open: the
    # fence of a code block, which ends with a line of the same characters, at least as
    # many, or "<!--", which ends with the line that holds "-->".
    function kind_of(line,    fence, rest) {
      if (block == "<!--" || (block == "" && line ~ /^ ? ? ?<!--/)) {
        block = index(line, "-->") ? "" : "<!--"
        return "comment"
      }
      if (match(line, /^ ? ? ?(```+|~~~+)/)) {
        fence = substr(line, 1, RLENGTH)
        sub(/^ +/, "", fence)
        rest = substr(line, RLENGTH + 1)
        if (block == "") {
          # ```code``` within one line of text opens no block.
          if (fence ~ /^`/ && index(rest, "`")) return "text"
          block = fence
        } else if (index(fence, block) == 1 && rest ~ /^[ \t]*$/) {
          block = ""
        }
        return "code"
      }
      return block == "" ? "text" : "code"
    }

    BEGIN {
      start = "## [" version "]"
      date = "[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]"
    }

    {
      sub(/\r$/, "")
      kind = kind_of($0)
    }

    kind == "text" && /^## / {
      if (found) exit
      if (index($0, start) != 1) next
      if (substr($0, length(start) + 1) !~ ("^ - " date "[ \t]*$"))
        fail("has no date for the version, the heading must be \"" start " - YYYY-MM-DD\": " $0)
      found = 1
      next
    }

    found {
      lines[++count] = $0
      if (kind == "code") has_content = 1
      if (kind == "text" && $0 !~ /^[ \t]*$/ && $0 !~ /^#+[ \t]/ && $0 !~ /^\[[^]]*\]:/)
        has_content = 1
    }

    END {
      if (failed) exit 1
      if (!found) fail("has no section \"" start " - YYYY-MM-DD\"")
      if (block != "") fail("has a code block or a comment without an end in \"" start "\"")
      if (!has_content) fail("says nothing about the version: the section \"" start "\" is empty")
      first = 1
      while (lines[first] ~ /^[ \t]*$/) first++
      while (lines[count] ~ /^[ \t]*$/) count--
      for (i = first; i <= count; i++) print lines[i]
    }' CHANGELOG.md
}

# Every line of VERSIONS must end with the version of the tag.
check_versions() {  # VERSIONS
  printf '%s\n' "$1" | awk -v version="$version" '
    function report(message) {
      print "release: " message | "cat 1>&2"
      failed = 1
    }

    NF == 1 { report("no version found in " $1) }
    NF > 1 && $NF != version {
      place = $0
      sub(/[ \t]+[^ \t]+[ \t]*$/, "", place)
      report(place " has version " $NF ", but the tag says " version)
    }
    NF { count++ }

    END {
      if (!count) report("the project names no version")
      exit failed
    }'
}

if [ "$command" = notes ]; then
  print_section
  exit
fi

failed=no
print_section > /dev/null || failed=yes
if [ $# -eq 3 ]; then check_versions "$3" || failed=yes; fi
[ "$failed" = no ] || exit 1
printf 'release: %s passed the release check\n' "$tag"
