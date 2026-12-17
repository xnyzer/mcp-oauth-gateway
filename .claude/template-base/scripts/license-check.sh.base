#!/bin/sh
# License check — judges the licenses of the runtime dependencies against the policy.
#
# Usage:
#   sh scripts/license-check.sh LIST [POLICY]
#
# LIST holds one line per dependency, `package<TAB>license`, as the module's
# `just license-check` writes it (`-` reads standard input). POLICY defaults to
# `license-policy.txt`; its header explains the lines `allow` and `except`.
#
# A package passes when an `except` line names it, or when its license is allowed
# (repeated spaces count as one):
#   - the whole text is an `allow` line, also inside one pair of brackets, or
#   - a list separated by "; " (how Python packages name several licenses): every name
#     is an `allow` line — names may contain brackets, like "Mozilla Public License 2.0
#     (MPL 2.0)";
#   - an SPDX expression: with OR one alternative is allowed, with AND every part; AND
#     binds tighter, brackets may nest up to 20 levels. A name is all text between
#     operators and brackets ("MIT License"); "<license> WITH <exception>" is one name,
#     too, and needs its own `allow` line. Operators are all upper or all lower case: if
#     an expression has AND or OR in upper case, "and" and "or" belong to the names.
#     A missing name, unbalanced brackets or a misplaced WITH fail the whole expression.
# Anything else fails (fail closed).
#
# Every finding is reported, then a summary. Exit 0 when all packages pass, 1 on a
# finding (a license that is not allowed, an `except` without a reason, an unknown
# policy line, a list line without a tab), 2 when LIST or POLICY cannot be read.
set -eu

if [ $# -lt 1 ] || [ $# -gt 2 ]; then
  echo "usage: sh scripts/license-check.sh LIST [POLICY]" >&2
  exit 2
fi
list=$1
policy=${2:-license-policy.txt}
if [ ! -r "$policy" ]; then
  echo "license-check: policy $policy not found" >&2
  exit 2
fi
if [ "$list" != - ] && [ ! -r "$list" ]; then
  echo "license-check: list $list not found" >&2
  exit 2
fi

awk -v policy="$policy" '
# Trims S and turns every run of spaces inside it into one space.
function normalize(s) {
  gsub(/[ \t\r]+/, " ", s)
  sub(/^ /, "", s)
  sub(/ $/, "", s)
  return s
}

# Every name of a list separated by "; " must be allowed.
function all_allowed(text,    n, names, i) {
  n = split(text, names, "; ")
  for (i = 1; i <= n; i++) if (!(normalize(names[i]) in allowed)) return 0
  return 1
}

# Reads LIC as an SPDX expression. The functions below read it word by word: each starts
# at tok[pos], moves pos behind what it has read and returns 1 when that part is allowed.
# A syntax error sets malformed, and the whole expression fails.
function expression(lic,    ok) {
  lower = (lic !~ /(^|[ ()])(AND|OR)([ ()]|$)/)
  gsub(/[()]/, " & ", lic)
  ntok = split(lic, tok, " ")
  pos = 1
  depth = 0
  malformed = 0
  ok = any_of()
  return ok && !malformed && pos > ntok
}

# The next word is SYMBOL: a bracket, or an operator in the case this expression uses.
function at(symbol) {
  return pos <= ntok && tok[pos] == (lower ? tolower(symbol) : symbol)
}

function any_of(    ok) {
  ok = all_of()
  while (at("OR")) {
    pos++
    if (all_of()) ok = 1
  }
  return ok
}

function all_of(    ok) {
  ok = operand()
  while (at("AND")) {
    pos++
    if (!operand()) ok = 0
  }
  return ok
}

# A bracketed expression or a name. The limit keeps absurd nesting from crashing awk.
function operand(    ok) {
  if (!at("(")) return license_name()
  depth++
  if (depth > MAX_DEPTH) { malformed = 1; return 0 }
  pos++
  ok = any_of()
  if (!at(")")) { malformed = 1; return 0 }
  pos++
  depth--
  return ok
}

# WITH joins one license and one exception: it stands only once and never at an end.
function misplaced_with(text,    n, words, i, seen) {
  n = split(text, words, " ")
  for (i = 1; i <= n; i++) {
    if (words[i] != "WITH" && words[i] != "with") continue
    seen++
    if (i == 1 || i == n || seen > 1) return 1
  }
  return 0
}

function license_name(    text) {
  text = ""
  while (pos <= ntok && !at("AND") && !at("OR") && !at("(") && !at(")")) {
    text = (text == "" ? "" : text " ") tok[pos]
    pos++
  }
  if (text in allowed) return 1
  if (text == "" || misplaced_with(text)) malformed = 1
  sub(/ with /, " WITH ", text)
  return (text in allowed)
}

function passes(lic) {
  if (lic in allowed) return 1
  if (index(lic, "; ")) return all_allowed(lic)
  # One allowed name in brackets, also when the name itself contains brackets.
  if (lic ~ /^\(.*\)$/ && (substr(lic, 2, length(lic) - 2) in allowed)) return 1
  return expression(lic)
}

BEGIN { MAX_DEPTH = 20 }

FILENAME == policy {
  line = normalize($0)
  if (line == "" || line ~ /^#/) next
  if ($1 == "allow" && NF >= 2) {
    sub(/^allow[ \t]+/, "", line)
    allowed[line] = 1
    next
  }
  if ($1 == "except" && NF >= 3) { excepted[$2] = 1; next }
  if ($1 == "except") {
    printf "%s:%d: exception without a reason: %s\n", policy, FNR, line
  } else {
    printf "%s:%d: unknown line: %s\n", policy, FNR, line
  }
  bad++
  next
}

{
  if (normalize($0) == "") next
  tab = index($0, "\t")
  if (tab == 0) {
    printf "list line %d has no tab: %s\n", FNR, $0
    bad++
    next
  }
  pkg = normalize(substr($0, 1, tab - 1))
  lic = normalize(substr($0, tab + 1))
  checked++
  if (pkg in excepted) next
  if (!passes(lic)) {
    printf "not allowed: %s (%s)\n", pkg, (lic == "" ? "no license" : lic)
    denied++
  }
}

END {
  printf "license-check: %d package(s) checked, %d not allowed\n", checked, denied
  if (denied > 0) {
    printf "Allow the license in %s or add `except <package> <reason>` there.\n", policy
  }
  exit (bad + denied > 0)
}
' "$policy" "$list"
