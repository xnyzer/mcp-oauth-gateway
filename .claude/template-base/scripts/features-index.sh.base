#!/bin/sh
# Features index — keeps features/INDEX.md in step with the feature files.
#
# Usage:
#   sh scripts/features-index.sh check [DIR]   report every finding; exit 1 when there is one
#   sh scripts/features-index.sh write [DIR]   regenerate the tables, align the H1s, then check
#
# DIR defaults to `features`. `just check` runs `check`, `just features-index` runs
# `write`. The pre-commit hook only checks: a hook that rewrites files would put changes
# into the commit that nobody has seen.
#
# A feature is one file DIR/F-NNN-short-name.md (after the number: lowercase ASCII
# letters, digits and hyphens) that starts with a header block between two `---` lines.
# Only plain `key: value` lines are allowed there — no quotes, no multi-line values;
# lists are comma-separated. F-000-template.md is the template and is skipped.
#
#   id             F-NNN, the number of the file name                       required
#   title          at most 70 characters; no colon, no `#`, no YAML          required
#                  indicator (`-?,[]{}&*!|>%@` and backtick) at the start, no
#                  status token (DONE …) as its last word, alone or in brackets
#   type           feature | fix | change                                   required
#   status         BACKLOG | PLANNED | IN-PROGRESS | DONE | DROPPED | SUPERSEDED  required
#   size           S | M | L; empty until /prep-step sets it
#   created        YYYY-MM-DD                                               required
#   done           YYYY-MM-DD, not before `created`; required for DONE, allowed for
#                  DROPPED and SUPERSEDED, empty while the feature is open
#   depends-on     F-numbers
#   superseded-by  F-numbers; required for SUPERSEDED, empty otherwise
#
# `write` replaces the lines between the marker lines `<!-- features-index -->` and
# `<!-- /features-index -->` in INDEX.md with two tables, one row per feature: first the
# open features (BACKLOG, PLANNED, IN-PROGRESS) by number, then the closed ones (DONE,
# DROPPED, SUPERSEDED) with the latest `done` first, those without a date last. Each
# table stands under a heading; the first two headings and the first table head found
# between the markers are kept, so a project can translate them. In the text between the
# index-head zone and the markers `write` links every F-number to its file
# (`[F-001](F-001-short-name.md)`); a number glued to a word, a path or a code span stays
# as it is. Everything else in INDEX.md is left as it is, but the file always ends with a
# newline. While a header block is broken, `write` writes nothing and lists the findings.
#
# The H1 of a feature file follows its title like the table: the first line after the
# header block that is not blank reads `# F-001 — Title`. `write` replaces an H1 that
# differs and puts a missing one right after the header block; it rewrites only those
# files and leaves every other line as it is, adding only a missing newline at the end.
#
# The recommended order is the start of that text, up to the next `##` heading after its
# own; a project may keep sections of its own after it. In an item of the order, the
# F-numbers right at its start are its entries — one feature or a strand like
# `F-001 → F-002` — and must be open; any other F-number there is a mention, in a reason
# for instance, and may name any feature that has a file.
#
# `check` reports broken header blocks, duplicate numbers, tables or links that
# differ from what `write` would produce, a missing or too low `next-feature: F-NNN`
# line, F-numbers in the recommended order that have no file, entries that are not open
# and an H1 that differs from the title or is missing.
#
# POSIX sh + awk only, no other toolchain. awk runs with LC_ALL=C and counts title
# characters itself, so every awk counts the same.

set -u

usage() {
  echo 'usage: sh scripts/features-index.sh check|write [DIR]' >&2
  exit 2
}

[ $# -ge 1 ] && [ $# -le 2 ] || usage
mode=$1
case $mode in
  check | write) ;;
  *) usage ;;
esac
dir=${2:-features}
index=$dir/INDEX.md

if [ ! -f "$index" ]; then
  printf '%s: missing — a project from before coding-kit 2.0.0 migrates with /update-conventions\n' "$index"
  exit 1
fi

# The feature files as arguments, the template left out.
set --
for f in "$dir"/F-*.md; do
  [ -f "$f" ] || continue
  [ "${f##*/}" = F-000-template.md ] && continue
  set -- "$@" "$f"
done

# Arguments: the feature files, then INDEX.md (always last). Variables: mode (check or
# write) and out (write only: the file the new INDEX.md goes to).
program='
function trim(s) {
  sub(/^[ \t]+/, "", s)
  sub(/[ \t]+$/, "", s)
  return s
}

# Characters, not bytes: drop the UTF-8 continuation bytes before counting.
function chars(s) {
  gsub(/[\200-\277]/, "", s)
  return length(s)
}

function number(id) {
  return substr(id, 3) + 0
}

function is_id(s) {
  return s ~ /^F-[0-9][0-9][0-9][0-9]*$/
}

function is_date(s) {
  return s ~ /^[0-9][0-9][0-9][0-9]-[0-1][0-9]-[0-3][0-9]$/
}

# A comma-separated list of F-numbers as "F-001, F-002"; "!" when an item is none.
function id_list(s,    n, parts, i, item, result) {
  result = ""
  if (s == "") return result
  n = split(s, parts, ",")
  for (i = 1; i <= n; i++) {
    item = trim(parts[i])
    if (!is_id(item)) return "!"
    result = result (result == "" ? "" : ", ") item
  }
  return result
}

function report(where, msg) {
  print where ": " msg
}

# A finding in feature file I; any such finding keeps `write` from writing.
function bad(i, msg) {
  report(path[i], msg)
  feature_findings++
}

# One line of feature file I. state: 0 nothing read, 1 inside the header block,
# 2 after it, 3 the file does not start with one, 4 the first line after it read.
function header_line(i,    key, val, cr) {
  cr = sub(/\r$/, "")
  if (state[i] == 0) {
    state[i] = ($0 == "---") ? 1 : 3
    return
  }
  # After the header block: the first line that is not blank, where the H1 belongs
  # (state 4 once it is read). Lines ending in CR are remembered, so a new H1 gets the
  # same line ending.
  if (state[i] == 2) {
    if ($0 ~ /^[ \t]*$/) return
    first_line[i] = FNR
    first_text[i] = $0
    first_cr[i] = cr
    state[i] = 4
    return
  }
  if (state[i] != 1) return
  if ($0 == "---") {
    state[i] = 2
    header_end[i] = FNR
    header_cr[i] = cr
    return
  }
  if ($0 ~ /^[ \t]*$/) return
  if (!match($0, /^[a-z][a-z-]*:/) || (length($0) > RLENGTH && substr($0, RLENGTH + 1, 1) != " ")) {
    bad(i, "header line " FNR " is not a plain `key: value` line")
    return
  }
  key = substr($0, 1, RLENGTH - 1)
  val = trim(substr($0, RLENGTH + 1))
  if (!(key in known)) {
    bad(i, "unknown header field `" key "`")
    return
  }
  if ((i, key) in field) {
    bad(i, "header field `" key "` appears twice")
    return
  }
  if (val ~ /^["\047]/) bad(i, "the value of `" key "` is quoted — write it plain")
  field[i, key] = val
}

function check_feature(i,    base, prefix, id, st, d, k, n, t, last) {
  base = path[i]
  sub(/.*\//, "", base)
  file_base[i] = base
  if (base !~ /^F-[0-9][0-9][0-9][0-9]*-[a-z0-9]+(-[a-z0-9]+)*\.md$/)
    bad(i, "the file name is not F-NNN-short-name.md (lowercase letters, digits, hyphens)")
  if (state[i] == 0 || state[i] == 3) {
    bad(i, "no header block — the file must start with a `---` line")
    return
  }
  if (state[i] == 1) {
    bad(i, "the header block has no closing `---` line")
    return
  }
  for (k = 1; k <= nrequired; k++)
    if (field[i, required[k]] == "") bad(i, "the header field `" required[k] "` is missing or empty")

  id = field[i, "id"]
  prefix = ""
  if (match(base, /^F-[0-9]+/)) prefix = substr(base, 1, RLENGTH)
  if (id != "" && !is_id(id)) bad(i, "id `" id "` is not F-NNN")
  else if (id != "" && prefix != "" && id != prefix) bad(i, "id " id " does not match the file name")

  n = chars(field[i, "title"])
  if (n > 70) bad(i, "the title has " n " characters — at most 70")
  # Markdown previews read the header block as YAML front matter; a colon or `#` in the
  # title, or a YAML indicator at its start, breaks it there.
  t = field[i, "title"]
  if (index(t, ":")) bad(i, "the title contains a colon — the header block must stay valid YAML; use a dash")
  if (index(t, "#")) bad(i, "the title contains `#` — the header block must stay valid YAML")
  if (t ~ /^[][?,{}&*!|>%@`-]/)
    bad(i, "the title starts with `" substr(t, 1, 1) "` — the header block must stay valid YAML")
  # The status has its own field. A status token as the last word of the title, alone or
  # in brackets, is reported. Only the whole last word counts, so "in step-done" passes,
  # and only the tokens in capitals, so "mark as done" passes.
  last = t
  sub(/.*[ \t]/, "", last)
  sub(/^[[(]+/, "", last)
  sub(/[])]+$/, "", last)
  if (last in valid_status) bad(i, "the title ends with the status " last " — the status has its own field")

  if (field[i, "type"] != "" && !(field[i, "type"] in valid_type))
    bad(i, "type `" field[i, "type"] "` is not one of feature, fix, change")
  if (!(field[i, "size"] in valid_size))
    bad(i, "size `" field[i, "size"] "` is not one of S, M, L")
  if (field[i, "created"] != "" && !is_date(field[i, "created"]))
    bad(i, "created `" field[i, "created"] "` is not YYYY-MM-DD")

  st = field[i, "status"]
  d = field[i, "done"]
  if (st != "" && !(st in valid_status))
    bad(i, "status `" st "` is not one of BACKLOG, PLANNED, IN-PROGRESS, DONE, DROPPED, SUPERSEDED")
  if (d != "" && !is_date(d)) bad(i, "done `" d "` is not YYYY-MM-DD")
  # Dates of the form YYYY-MM-DD compare as text.
  if (is_date(d) && is_date(field[i, "created"]) && d < field[i, "created"])
    bad(i, "done " d " lies before created " field[i, "created"])
  if (st == "DONE" && d == "") bad(i, "status DONE needs a `done` date")
  if ((st in is_open) && d != "") bad(i, "`done` is set, but the status " st " is open")

  if (id_list(field[i, "depends-on"]) == "!") bad(i, "depends-on is not a comma-separated list of F-numbers")
  superseded[i] = id_list(field[i, "superseded-by"])
  if (superseded[i] == "!") bad(i, "superseded-by is not a comma-separated list of F-numbers")
  if (st == "SUPERSEDED" && superseded[i] == "") bad(i, "status SUPERSEDED needs `superseded-by`")
  if (st != "" && st != "SUPERSEDED" && superseded[i] != "")
    bad(i, "`superseded-by` is set, but the status is " st)

  if (is_id(id)) {
    usable[i] = 1
    count[id]++
    file_of[id] = file_base[i]
    if (st in valid_status) status_of[id] = st
    if (number(id) > highest) {
      highest = number(id)
      highest_id = id
    }
  }
}

# The H1 of feature file I as its header block says it should read.
function wanted_h1(i) {
  return "# " field[i, "id"] " — " field[i, "title"]
}

# Whether feature file I, with a valid id and a title, has an H1 other than wanted_h1 — or
# none: the first line after the header block that is not blank does not start with "# ".
function h1_differs(i) {
  return (i in usable) && field[i, "title"] != "" && first_text[i] != wanted_h1(i)
}

# Feature file I with its H1 as wanted_h1, written to the file TMP: a differing H1 is
# replaced, a missing one goes right after the header block, with a blank line before
# it and, where text follows at once, after it. Every other line is copied as it is.
# Returns 0 when the file cannot be read to its end or TMP cannot be written in full.
function write_h1(i, tmp,    r, l, n, replace, cr) {
  replace = (first_text[i] ~ /^# /)
  n = 0
  while ((r = (getline l < path[i])) > 0) {
    n++
    if (replace && n == first_line[i]) {
      print wanted_h1(i) (first_cr[i] ? "\r" : "") > tmp
      continue
    }
    print l > tmp
    if (!replace && n == header_end[i]) {
      cr = header_cr[i] ? "\r" : ""
      print cr > tmp
      print wanted_h1(i) cr > tmp
      if (first_line[i] == header_end[i] + 1) print cr > tmp
    }
  }
  close(path[i])
  # close() reports a write that failed on the way, a full disk for instance.
  if (close(tmp) != 0) return 0
  return r == 0
}

# Whether feature file A comes before B: open ones by number; closed ones with the latest
# `done` first, those without a date last; ties by number, then file name.
function before(a, b, open,    da, db) {
  if (!open) {
    da = field[a, "done"]
    db = field[b, "done"]
    if (da != db) {
      if (da == "") return 0
      if (db == "") return 1
      return da > db
    }
  }
  if (number(field[a, "id"]) != number(field[b, "id"])) return number(field[a, "id"]) < number(field[b, "id"])
  return file_base[a] <= file_base[b]
}

# The table row of feature file I.
function row(i,    parts, k, t, title, cell) {
  # A pipe in a title would end its cell.
  k = split(field[i, "title"], parts, "|")
  title = parts[1]
  for (t = 2; t <= k; t++) title = title "\\|" parts[t]
  cell = field[i, "status"]
  if (cell == "SUPERSEDED") cell = cell " → " superseded[i]
  return "| [" field[i, "id"] "](" file_base[i] ") | " title " | " cell " | " field[i, "done"] " |"
}

# The rows of the open (OPEN = 1) or closed (0) usable feature files, sorted, as
# rows[1..n]; returns n.
function build_rows(open,    i, j, n, order, a) {
  n = 0
  for (i = 1; i <= nfiles; i++) {
    if (!(i in usable) || ((field[i, "status"] in is_open) ? 1 : 0) != open) continue
    n++
    order[n] = i
    for (j = n; j > 1 && !before(order[j - 1], order[j], open); j--) {
      a = order[j - 1]
      order[j - 1] = order[j]
      order[j] = a
    }
  }
  for (j = 1; j <= n; j++) rows[j] = row(order[j])
  return n
}

# The generated block between the markers as gen[1..ngen]: the open table, then the
# closed one, each under its heading. Headings and table head come from the block as it
# is (so a project can translate them), else the English defaults.
function build_block(    n, k, h, heads, head1, head2) {
  heads = 0
  head1 = ""
  for (n = table_start + 1; n < table_end; n++) {
    if (line[n] ~ /^#+ / && heads < 2) heading[++heads] = line[n]
    if (head1 == "" && line[n] ~ /^\|/ && n + 1 < table_end && line[n + 1] ~ /^\|/) {
      head1 = line[n]
      head2 = line[n + 1]
    }
  }
  if (heads < 1) heading[1] = "### Open"
  if (heads < 2) heading[2] = "### Closed"
  if (head1 == "") {
    head1 = "| ID | Title | Status | Done |"
    head2 = "|----|-------|--------|------|"
  }
  ngen = 0
  for (h = 1; h <= 2; h++) {
    if (h == 2) gen[++ngen] = ""
    gen[++ngen] = heading[h]
    gen[++ngen] = ""
    gen[++ngen] = head1
    gen[++ngen] = head2
    k = build_rows(h == 1)
    for (n = 1; n <= k; n++) gen[++ngen] = rows[n]
  }
}

# The line where the recommended order ends: the second `##` heading after the
# index-head zone — the first heads the order itself — or else the start marker.
# Sections a project keeps after the order are linked, but their F-numbers not checked.
function order_end_line(    n, headings) {
  headings = 0
  for (n = head_end + 1; n < table_start; n++)
    if (line[n] ~ /^## / && ++headings == 2) return n
  return table_start
}

# The position of the last character of the entries in line S of the order, or 0 when S
# starts no item or no F-number stands at its start. An item starts with "1." or "1)" or
# with "-", "*" or "+", then a blank. Its entries are the F-numbers right after that, bare
# or linked, joined only by blanks, "→", "->", "," or "/" and the markup "*" and "_".
# A bare number glued to a word (a substep F-001a) ends them, unless "/" or "->" joins
# it to the next one; any other text ends them too.
function entries_end(s,    pos, end, rest, next_char, after) {
  if (!match(s, /^[ \t]*([0-9]+[.)]|[-*+])[ \t]/)) return 0
  pos = RLENGTH
  end = 0
  rest = substr(s, pos + 1)
  for (;;) {
    if (match(rest, /^([ \t*_,\/]|→|->)+/)) {
      pos += RLENGTH
      rest = substr(rest, RLENGTH + 1)
    }
    if (!match(rest, /^\[F-[0-9][0-9][0-9][0-9]*\]\([^)]*\)|^F-[0-9][0-9][0-9][0-9]*/)) break
    after = substr(rest, RLENGTH + 1)
    next_char = substr(after, 1, 1)
    if (substr(rest, 1, 1) != "[" && next_char != "" && index(word_chars, next_char) > 0 &&
      next_char != "/" && substr(after, 1, 2) != "->") break
    pos += RLENGTH
    end = pos
    rest = substr(rest, RLENGTH + 1)
  }
  return end
}

# Line N between the index-head zone and the markers with every F-number linked to its
# file; a link with a stale target is renewed. A bare number glued to a word, a path or a
# code span stays as it is (e.g. a substep F-001a). In the order (IN_ORDER), every number
# found goes to refs for the order check — as an entry when it starts at or before
# ENTRY_END, the end of the entries of an item.
function link_line(s, n, in_order, entry_end,    out, pre, tok, id, prev, next_char, glued, at, used) {
  out = ""
  used = 0
  while (match(s, /\[F-[0-9][0-9][0-9][0-9]*\]\([^)]*\)|F-[0-9][0-9][0-9][0-9]*/)) {
    pre = substr(s, 1, RSTART - 1)
    tok = substr(s, RSTART, RLENGTH)
    # Position of the token in the line as written: used characters are already behind.
    at = used + RSTART
    used += RSTART + RLENGTH - 1
    s = substr(s, RSTART + RLENGTH)
    out = out pre
    prev = (out == "") ? "" : substr(out, length(out), 1)
    next_char = substr(s, 1, 1)
    if (substr(tok, 1, 1) == "[") {
      id = substr(tok, 2, index(tok, "]") - 2)
      glued = 0
    } else {
      id = tok
      glued = (prev != "" && index(word_chars, prev) > 0) || (next_char != "" && index(word_chars, next_char) > 0)
    }
    if (in_order) {
      nrefs++
      ref_id[nrefs] = id
      ref_line[nrefs] = n
      ref_entry[nrefs] = (at <= entry_end)
    }
    if (!glued && (id in count) && count[id] == 1) tok = "[" id "](" file_of[id] ")"
    out = out tok
  }
  return out s
}

BEGIN {
  nknown = split("id title type status size created done depends-on superseded-by", list, " ")
  for (k = 1; k <= nknown; k++) known[list[k]] = 1
  nrequired = split("id title type status created", required, " ")
  nst = split("BACKLOG PLANNED IN-PROGRESS DONE DROPPED SUPERSEDED", list, " ")
  for (k = 1; k <= nst; k++) valid_status[list[k]] = 1
  is_open["BACKLOG"] = 1
  is_open["PLANNED"] = 1
  is_open["IN-PROGRESS"] = 1
  valid_type["feature"] = 1
  valid_type["fix"] = 1
  valid_type["change"] = 1
  valid_size[""] = 1
  valid_size["S"] = 1
  valid_size["M"] = 1
  valid_size["L"] = 1
  word_chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789/`-"
  # Registered up front, so an empty file — awk reads no line of it — still counts.
  index_path = ARGV[ARGC - 1]
  nfiles = 0
  for (k = 1; k < ARGC - 1; k++) {
    nfiles++
    path[nfiles] = ARGV[k]
    slot[ARGV[k]] = nfiles
  }
}

FILENAME != index_path {
  header_line(slot[FILENAME])
  next
}

{
  sub(/\r$/, "")
  nlines++
  line[nlines] = $0
}

END {
  for (i = 1; i <= nfiles; i++) check_feature(i)
  for (i = 1; i <= nfiles; i++)
    if ((i in usable) && count[field[i, "id"]] > 1)
      bad(i, "the number " field[i, "id"] " is used by more than one file")

  head_end = 0
  starts = 0
  ends = 0
  next_lines = 0
  for (n = 1; n <= nlines; n++) {
    t = trim(line[n])
    if (t == "<!-- /section:index-head -->" && head_end == 0) head_end = n
    if (t == "<!-- features-index -->") {
      starts++
      table_start = n
    }
    if (t == "<!-- /features-index -->") {
      ends++
      table_end = n
    }
    if (t ~ /^next-feature:/) {
      if (t ~ /^next-feature: F-[0-9][0-9][0-9][0-9]*$/) {
        next_lines++
        next_id = substr(t, 15)
      } else if (mode == "check") report(index_path ":" n, "not a `next-feature: F-NNN` line")
    }
  }
  markers_ok = (starts == 1 && ends == 1 && table_start < table_end)
  if (!markers_ok)
    report(index_path, "needs one `<!-- features-index -->` line and one `<!-- /features-index -->` line after it")

  if (markers_ok) {
    build_block()
    order_end = order_end_line()
    for (n = head_end + 1; n < table_start; n++)
      linked[n] = link_line(line[n], n, n < order_end, entries_end(line[n]))
  }

  if (mode == "write") {
    if (feature_findings > 0 || !markers_ok) exit 1
    for (n = 1; n <= table_start; n++) print ((n in linked) ? linked[n] : line[n]) > out
    for (j = 1; j <= ngen; j++) print gen[j] > out
    for (n = table_end; n <= nlines; n++) print line[n] > out
    # close() reports a write that failed on the way, a full disk for instance.
    if (close(out) != 0) {
      report(index_path, "could not be written in full — nothing written")
      exit 1
    }
    # Each feature file with a differing H1 goes, rewritten, to a file next to OUT; the
    # list OUT.h1 pairs it with its target for the shell, which puts it in place.
    listed = 0
    for (i = 1; i <= nfiles; i++) {
      if (!h1_differs(i)) continue
      if (!write_h1(i, out "." i)) {
        report(path[i], "could not be read or written in full — nothing written")
        exit 1
      }
      print out "." i "\t" path[i] > (out ".h1")
      listed++
    }
    if (listed > 0 && close(out ".h1") != 0) {
      report(index_path, "the list of H1 changes could not be written — nothing written")
      exit 1
    }
    exit 0
  }

  # check: the tables, the links before them, next-feature and the order
  if (markers_ok && feature_findings == 0) {
    stale = (table_end - table_start - 1 != ngen)
    for (j = 1; !stale && j <= ngen; j++) stale = (line[table_start + j] != gen[j])
    if (stale) report(index_path, "the tables of all features are out of date — run `just features-index`")
    for (n = head_end + 1; n < table_start; n++)
      if (linked[n] != line[n]) {
        where = (n < order_end) ? "the recommended order" : "a section after the recommended order"
        report(index_path ":" n, "an F-number in " where " has no link to its file — run `just features-index`")
        break
      }
  }

  if (next_lines == 0) report(index_path, "no `next-feature: F-NNN` line")
  else if (next_lines > 1) report(index_path, "more than one `next-feature` line")
  else if (number(next_id) <= highest)
    report(index_path, "next-feature " next_id " is not above the highest number " highest_id)

  # Every number in the order needs a file; an entry must also be open, a mention in a
  # reason may name any feature.
  for (k = 1; k <= nrefs; k++) {
    id = ref_id[k]
    n = ref_line[k]
    if (!(id in count))
      report(index_path ":" n, "the recommended order " (ref_entry[k] ? "names " : "mentions ") id ", which has no feature file")
    else if (ref_entry[k] && (id in status_of) && !(status_of[id] in is_open))
      report(index_path ":" n, "the recommended order names " id ", which is " status_of[id] " — only open features belong there")
  }

  # The H1 follows the title; write aligns it.
  for (i = 1; i <= nfiles; i++) {
    if (!h1_differs(i)) continue
    if (first_text[i] ~ /^# /)
      report(path[i], "the H1 is not `" wanted_h1(i) "` — run `just features-index`")
    else
      report(path[i], "no H1 after the header block, `" wanted_h1(i) "` — run `just features-index`")
  }
}'

if [ "$mode" = write ]; then
  tmp=$(mktemp "${TMPDIR:-/tmp}/features-index.XXXXXX") || exit 1
  if ! LC_ALL=C awk -v mode=write -v out="$tmp" "$program" "$@" "$index"; then
    rm -f "$tmp" "$tmp".*
    echo 'features-index: table not written — fix the findings above' >&2
    exit 1
  fi
  if cmp -s "$tmp" "$index"; then
    echo "features-index: $index is up to date"
  else
    # cat keeps the file and its permissions; mv would take over the temp file mode.
    cat "$tmp" > "$index"
    echo "features-index: table written to $index"
  fi
  # Feature files with a new H1, as awk listed them: new file, tab, target. Each goes
  # into a copy of its target first (cp -p keeps the mode) and then replaces the target
  # in one step, so a failed write never leaves half a file. The check below reports any
  # H1 that could not be written.
  if [ -f "$tmp.h1" ]; then
    tab=$(printf '\t')
    while IFS=$tab read -r new target; do
      side=${target%/*}/.${target##*/}.features-index
      if cp -p "$target" "$side" && cat "$new" > "$side" && mv -f "$side" "$target"; then
        echo "features-index: H1 aligned in $target"
      else
        rm -f "$side"
        echo "features-index: could not write $target" >&2
      fi
    done < "$tmp.h1"
  fi
  rm -f "$tmp" "$tmp".*
fi

findings=$(LC_ALL=C awk -v mode=check -v out= "$program" "$@" "$index")
if [ -n "$findings" ]; then
  printf '%s\n' "$findings"
  printf 'features-index: %s finding(s)\n' "$(printf '%s\n' "$findings" | wc -l | tr -d ' ')" >&2
  exit 1
fi
exit 0
