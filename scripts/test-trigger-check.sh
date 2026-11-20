#!/bin/sh
# Prove check-triggers.py against copies of the plugin tree: the shipped tree
# passes, a description copied onto an unrelated skill fails as a collision,
# and descriptions emptied of their vocabulary fail the routing floor.
#
# Usage: sh scripts/test-trigger-check.sh
set -u

REPO=$(cd "$(dirname "$0")/.." && pwd)
CHECK="$REPO/scripts/check-triggers.py"
if ! python3 -c 'import yaml' 2>/dev/null; then
  echo "test-trigger-check: no python3 imports yaml, skipped (run make tools)"
  exit 0
fi
WORK=$(mktemp -d) || exit 1
trap 'rm -rf "$WORK"' EXIT

fail=0
pass=0

# expect <label> <want-exit> <want-substring> <root>
expect() {
  out=$(python3 "$CHECK" "$4" 2>&1)
  got=$?
  if [ "$got" = "$2" ] && printf '%s' "$out" | grep -q -- "$3"; then
    pass=$((pass + 1))
  else
    echo "FAIL $1: exit $got, want $2 with '$3'"
    printf '%s\n' "$out" | sed 's/^/  | /' | tail -5
    fail=$((fail + 1))
  fi
}

# tree <name>: a fresh copy of the plugin under $WORK/<name>.
tree() {
  mkdir -p "$WORK/$1/plugins"
  cp -R "$REPO/plugins/10x" "$WORK/$1/plugins/10x"
}

# describe <root> <skill> <description>: replace one skill's description line.
describe() {
  f="$1/plugins/10x/skills/$2/SKILL.md"
  awk -v d="$3" '/^description:/ && !done { print "description: '\''" d "'\''"; done = 1; next } { print }' "$f" > "$f.new" \
    && mv "$f.new" "$f"
}

expect "shipped tree" 0 "triggers:" "$REPO"

tree collide
desc=$(sed -n 's/^description: //p' "$REPO/plugins/10x/skills/lang-sql/SKILL.md" | sed "s/^'//; s/'\$//")
describe "$WORK/collide" makefile "$desc"
expect "a description copied onto another skill" 1 "FAIL collision" "$WORK/collide"

tree vague
for s in testing lang-go lang-sql makefile ci commit push conform; do
  describe "$WORK/vague" "$s" "Helps with things."
done
expect "descriptions without their vocabulary" 1 "FAIL routing" "$WORK/vague"

echo "trigger-check: $pass passed, $fail failed"
[ "$fail" -eq 0 ]
