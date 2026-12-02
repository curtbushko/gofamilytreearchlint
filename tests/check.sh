#!/usr/bin/env bash
# Test the aggregate's actual task wiring with cheap disposable child gates.
set -euo pipefail
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
{
  printf 'version: "3"\ntasks:\n'
  awk '/^  check:$/ { copying=1 } copying && /^  [^ ]/ && !/^  check:$/ { exit } copying { print }' "$root/Taskfile.yml"
  for gate in fmt-check lint test build test:integration; do
    printf '  %s:\n    cmds:\n' "$gate"
    # Defer the environment-variable expansion to each fixture gate.
    printf "      - 'printf \"%%s\\\\n\" \"%s\" >> \"\$EVENTS\"; test \"\${FAIL_GATE-}\" != \"%s\"'\n" "$gate" "$gate"
  done
} > "$scratch/Taskfile.yml"
export EVENTS="$scratch/events"
expected=''
for gate in fmt-check lint test build test:integration; do
  expected+="$gate"$'\n'
  : > "$EVENTS"
  if FAIL_GATE="$gate" task --dir "$scratch" check; then
    printf 'FAIL: check swallowed %s failure\n' "$gate" >&2
    exit 1
  fi
  printf '%s' "$expected" > "$scratch/expected"
  cmp -- "$scratch/expected" "$EVENTS"
done
: > "$EVENTS"
task --dir "$scratch" check
cmp -- "$scratch/expected" "$EVENTS"
printf 'check aggregate regression scenarios passed\n'
