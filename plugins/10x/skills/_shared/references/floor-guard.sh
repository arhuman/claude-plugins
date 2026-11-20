#!/bin/sh
# floor-guard.sh: fail a change that lowers the quality bar instead of meeting it.
#
# Usage: floor-guard.sh [-r <rev>]
#   jj repo:  checks the changes of revision <rev> (default @).
#   git repo: checks <rev> (default HEAD) against the working tree, untracked
#             files included.
#
# Reports the moves an agent makes when it takes the cheapest road to green:
#   silenced-checker   a suppression comment added (//nolint, @ts-ignore, # noqa...)
#   test-made-easier   a skip added (t.Skip, it.skip, @pytest.mark.skip...)
#   unfinished-work    a stub, an empty catch, a TODO/FIXME added
#   tests-removed      fewer test definitions after the change than before
#   assertions-removed fewer assertion lines in test files than before
#   threshold-loosened a minimum lowered or a maximum raised in a config file
# Counts are net over the whole change, so a test moved between files is not
# a removal. Markdown and text files are not scanned.
#
# Output: one line per finding, `<rule>\t<file>:<line>\t<text>`.
# Exit: 0 clean, 1 at least one finding, 2 the guard could not run. A 2 is
# never a pass.

rev=
while [ $# -gt 0 ]; do
  case $1 in
    -r) [ $# -ge 2 ] || { echo "floor-guard: -r needs a revision" >&2; exit 2; }
        rev=$2; shift 2 ;;
    *) echo "usage: floor-guard.sh [-r <rev>]" >&2; exit 2 ;;
  esac
done

tmp=$(mktemp) || exit 2
trap 'rm -f "$tmp"' EXIT

if jj root >/dev/null 2>&1; then
  jj diff --git --context 0 -r "${rev:-@}" > "$tmp" 2>/dev/null \
    || { echo "floor-guard: jj diff -r ${rev:-@} failed" >&2; exit 2; }
elif top=$(git rev-parse --show-toplevel 2>/dev/null); then
  cd "$top" || exit 2
  git diff --no-color --no-ext-diff --unified=0 "${rev:-HEAD}" -- > "$tmp" 2>/dev/null \
    || { echo "floor-guard: git diff ${rev:-HEAD} failed" >&2; exit 2; }
  git ls-files --others --exclude-standard > "$tmp.u" || { rm -f "$tmp.u"; exit 2; }
  while IFS= read -r f; do
    # --no-index exits 1 whenever the sides differ, the normal case here.
    git diff --no-color --no-index --unified=0 /dev/null "$f" >> "$tmp"
    [ $? -le 1 ] || { rm -f "$tmp.u"; exit 2; }
  done < "$tmp.u"
  rm -f "$tmp.u"
else
  echo "floor-guard: not inside a jj or git repository" >&2
  exit 2
fi

awk '
function report(rule, where, text) {
  sub(/^[ \t]+/, "", text)
  printf "%s\t%s\t%s\n", rule, where, substr(text, 1, 120)
  found = 1
}
function is_test(f) {
  return f ~ /_test\.go$|\.(test|spec)\.[cm]?[jt]sx?$|(^|\/)test_[^\/]*\.py$|_test\.py$/
}
function is_doc(f) { return f ~ /\.(md|txt|rst)$/ }
function is_config(f) {
  return f ~ /(^|\/)(Makefile|\.audit-ui-baseline|\.coveragerc|setup\.cfg)$|\.(ya?ml|toml|json|ini)$/
}
# The first number of a config line, and the line with every number masked,
# which pairs a removed line with its rewritten counterpart.
function first_num(s) { return match(s, /[0-9]+(\.[0-9]+)?/) ? substr(s, RSTART, RLENGTH) + 0 : "" }
function key_of(s) { gsub(/[0-9]+(\.[0-9]+)?/, "#", s); gsub(/[ \t]+/, " ", s); return s }
# Words naming a bound that loosens upward; tested first, so min-complexity
# (a ceiling despite its name) reads as a maximum.
function is_max(k) { return tolower(k) ~ /max|limit|complexity|length|lines|budget|baseline|exceed/ }
function is_min(k) { return tolower(k) ~ /min|coverage|floor|threshold/ }

/^diff --git / { header = 1; next }
header && /^--- / { old = substr($0, 5); sub(/^a\//, "", old); next }
header && /^\+\+\+ / {
  file = substr($0, 5); sub(/^b\//, "", file)
  if (file == "/dev/null") file = old
  next
}
/^@@/ {
  header = 0
  line = $0; sub(/^@@ -[0-9,]+ \+/, "", line); sub(/[^0-9].*/, "", line)
  newline = line + 0
  next
}
header { next }

/^\+/ {
  text = substr($0, 2)
  where = file ":" newline
  newline++
  if (is_doc(file)) next
  if (text ~ /\/\/[ ]*nolint|\/\/[ ]*lint:ignore|#nosec|@ts-ignore|@ts-nocheck|@ts-expect-error|eslint-disable|biome-ignore|#[ ]*noqa|#[ ]*type:[ ]*ignore|#[ ]*pragma:[ ]*no cover|istanbul ignore|c8 ignore|nosemgrep|gitleaks:allow|Stryker disable/)
    report("silenced-checker", where, text)
  if (text ~ /t\.Skip(f|Now)?\(|(it|describe|test)\.(skip|todo)\(|(^|[^A-Za-z0-9_])x(it|describe)\(|@pytest\.mark\.skip|pytest\.skip\(|@unittest\.skip/)
    report("test-made-easier", where, text)
  if (text ~ /panic\("[^"]*([Nn]ot implemented|[Uu]nimplemented|TODO)|throw new Error\([^)]*[Nn]ot implemented|raise NotImplementedError|catch[ ]*(\([^)]*\))?[ ]*\{[ ]*\}|except[^:]*:[ ]*pass[ ]*$|(^|[^A-Za-z0-9_])(TODO|FIXME|XXX)([^A-Za-z0-9_]|$)/)
    report("unfinished-work", where, text)
  if (is_test(file)) {
    if (text ~ /^[ \t]*func (Test|Fuzz)[A-Z_]|^[ \t]*(it|test)\([ ]*["\047`]|^[ \t]*(async[ ]+)?def test_/) tests_added++
    if (text ~ /assert|require\.|expect\(|t\.(Error|Errorf|Fatal|Fatalf|Fail)[(N]|\.Should|should\./) asserts_added++
  }
  if (is_config(file) && (n = first_num(text)) != "") added_num[file SUBSEP key_of(text)] = n
  next
}
/^-/ {
  text = substr($0, 2)
  if (is_doc(file)) next
  if (is_test(file)) {
    if (text ~ /^[ \t]*func (Test|Fuzz)[A-Z_]|^[ \t]*(it|test)\([ ]*["\047`]|^[ \t]*(async[ ]+)?def test_/) tests_removed++
    if (text ~ /assert|require\.|expect\(|t\.(Error|Errorf|Fatal|Fatalf|Fail)[(N]|\.Should|should\./) asserts_removed++
  }
  if (is_config(file) && (n = first_num(text)) != "") removed_num[file SUBSEP key_of(text)] = n
  next
}

END {
  for (k in removed_num) {
    if (!(k in added_num)) continue
    split(k, parts, SUBSEP)
    before = removed_num[k]; after = added_num[k]
    if ((is_max(parts[2] parts[1]) && after > before) || (!is_max(parts[2] parts[1]) && is_min(parts[2]) && after < before))
      report("threshold-loosened", parts[1], before " -> " after ": " parts[2])
  }
  if (tests_removed > tests_added)
    report("tests-removed", "-", tests_removed - tests_added " test definition(s) net")
  if (asserts_removed > asserts_added)
    report("assertions-removed", "-", asserts_removed - asserts_added " assertion line(s) net")
  exit found ? 1 : 0
}
' "$tmp"
