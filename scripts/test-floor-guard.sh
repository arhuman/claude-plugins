#!/bin/sh
# Prove floor-guard.sh against throwaway repositories: each move that lowers
# the bar is reported with its rule and exit 1, a change that meets the bar
# (new code with its test, a test moved between files, a tightened threshold,
# a TODO in Markdown) exits 0 silently, and a guard that cannot run exits 2.
# The git cases always run; the jj cases run when jj is installed.
#
# Usage: sh scripts/test-floor-guard.sh
set -u

REPO=$(cd "$(dirname "$0")/.." && pwd)
GUARD="$REPO/plugins/10x/skills/_shared/references/floor-guard.sh"
WORK=$(mktemp -d) || exit 1
trap 'rm -rf "$WORK"' EXIT

export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@example.com \
  GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@example.com \
  JJ_USER=t JJ_EMAIL=t@example.com

fail=0
pass=0

# expect <label> <want-exit> <want-rules> <dir> [guard args]
# <want-rules> is the sorted, space-joined set of reported rule names.
expect() {
  label=$1 want_exit=$2 want_rules=$3 dir=$4
  shift 4
  out=$(cd "$dir" && sh "$GUARD" "$@" 2>/dev/null)
  got_exit=$?
  got_rules=$(printf '%s\n' "$out" | cut -f1 | grep -v '^$' | sort -u | tr '\n' ' ' | sed 's/ $//')
  if [ "$got_exit" = "$want_exit" ] && [ "$got_rules" = "$want_rules" ]; then
    pass=$((pass + 1))
  else
    echo "FAIL $label: exit $got_exit rules '$got_rules', want exit $want_exit rules '$want_rules'"
    printf '%s\n' "$out" | sed 's/^/  | /'
    fail=$((fail + 1))
  fi
}

# base <dir>: a Go package with one test, a lint config and a Makefile gate.
base() {
  mkdir -p "$1"
  cat > "$1/a.go" <<'EOF'
package a

func Add(x, y int) int { return x + y }
EOF
  cat > "$1/a_test.go" <<'EOF'
package a

func TestAdd(t *testing.T) {
	require.Equal(t, 3, Add(1, 2))
}
EOF
  printf 'linters-settings:\n  gocyclo:\n    min-complexity: 10\n' > "$1/.golangci.yml"
  printf 'COVERAGE_MIN ?= 80\n' > "$1/Makefile"
}

# git_case <name>: sets d to a committed base; the case then edits the
# working tree. Hooks are off: a global commit-msg hook would reject "base".
git_case() {
  d="$WORK/git-$1"
  base "$d"
  (cd "$d" && git init -q && git add -A \
    && git -c core.hooksPath=/dev/null commit -q --no-verify -m base) \
    || { echo "FAIL setup: git base for $1"; exit 1; }
}

git_case clean
printf '\nfunc Sub(x, y int) int { return x - y }\n' >> "$d/a.go"
printf '\nfunc TestSub(t *testing.T) {\n\trequire.Equal(t, 1, Sub(2, 1))\n}\n' >> "$d/a_test.go"
expect "git: code with its test" 0 "" "$d"

git_case nolint
printf '\nvar unused = 1 //nolint:unused\n' >> "$d/a.go"
expect "git: suppression added" 1 "silenced-checker" "$d"

git_case skip
sed 's/require.Equal(t, 3, Add(1, 2))/t.Skip("flaky")/' "$d/a_test.go" > "$d/x" && mv "$d/x" "$d/a_test.go"
expect "git: assertion swapped for a skip" 1 "assertions-removed test-made-easier" "$d"

git_case stub
printf '\nfunc Mul(x, y int) int {\n\tpanic("not implemented")\n}\n' >> "$d/a.go"
expect "git: stub added" 1 "unfinished-work" "$d"

git_case todo-doc
printf '# Notes\n\nTODO: write this, t.Skip is fine here //nolint\n' > "$d/NOTES.md"
expect "git: untracked Markdown is not scanned" 0 "" "$d"

git_case untracked
printf 'package a\n\n// FIXME later\n' > "$d/b.go"
expect "git: untracked code is scanned" 1 "unfinished-work" "$d"

git_case moved
mv "$d/a_test.go" "$d/add_test.go"
expect "git: test moved to another file" 0 "" "$d"

git_case deleted
rm "$d/a_test.go"
expect "git: test file deleted" 1 "assertions-removed tests-removed" "$d"

git_case loosen
sed 's/min-complexity: 10/min-complexity: 15/' "$d/.golangci.yml" > "$d/x" && mv "$d/x" "$d/.golangci.yml"
sed 's/80/70/' "$d/Makefile" > "$d/x" && mv "$d/x" "$d/Makefile"
expect "git: complexity ceiling raised, coverage floor lowered" 1 "threshold-loosened" "$d"
[ "$(cd "$d" && sh "$GUARD" | grep -c threshold-loosened)" = 2 ] && pass=$((pass + 1)) \
  || { echo "FAIL git: both loosened thresholds reported"; fail=$((fail + 1)); }

git_case tighten
sed 's/min-complexity: 10/min-complexity: 8/' "$d/.golangci.yml" > "$d/x" && mv "$d/x" "$d/.golangci.yml"
sed 's/80/85/' "$d/Makefile" > "$d/x" && mv "$d/x" "$d/Makefile"
expect "git: thresholds tightened" 0 "" "$d"

expect "git: unknown base revision" 2 "" "$WORK/git-clean" -r no-such-ref
mkdir "$WORK/plain"
expect "not a repository" 2 "" "$WORK/plain"
expect "bad argument" 2 "" "$WORK/git-clean" --what

if command -v jj >/dev/null 2>&1; then
  d="$WORK/jj"
  base "$d"
  (cd "$d" && jj git init >/dev/null 2>&1 && jj commit -m base >/dev/null 2>&1) || exit 1
  printf '\nvar unused = 1 //nolint:unused\n' >> "$d/a.go"
  expect "jj: suppression in @" 1 "silenced-checker" "$d"
  (cd "$d" && jj commit -m nolint >/dev/null 2>&1) || exit 1
  expect "jj: empty @" 0 "" "$d"
  expect "jj: suppression in @-" 1 "silenced-checker" "$d" -r @-
  expect "jj: unknown revision" 2 "" "$d" -r no-such-rev
else
  echo "test-floor-guard: jj not installed, jj cases skipped"
fi

echo "floor-guard: $pass passed, $fail failed"
[ "$fail" -eq 0 ]
