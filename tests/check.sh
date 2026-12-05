#!/usr/bin/env bash
# Test the aggregate's actual task wiring with cheap disposable child gates.
set -euo pipefail
for tool in dirname mktemp awk task cmp mkdir mv; do
  command -v "$tool" >/dev/null
done
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
scratch=$(mktemp -d)
trap 'mkdir -p "$root/.trash"; mv -- "$scratch" "$root/.trash/"' EXIT
{
  printf 'version: "3"\ntasks:\n'
  awk '/^  check:$/ { copying=1 } copying && /^  [^ ]/ && !/^  check:$/ { exit } copying { print }' "$root/Taskfile.yml"
  for gate in fmt-check lint test build test:integration; do
    printf '  %s:\n    cmds:\n' "$gate"
    # Defer the environment-variable expansion to each fixture gate.
    printf "      - 'printf \"%%s\\\\n\" \"%s\" >> \"\$EVENTS\"; test \"\${FAIL_GATE-}\" != \"%s\"'\n" "$gate" "$gate"
  done
} >"$scratch/Taskfile.yml"
export EVENTS="$scratch/events"
expected=''
for gate in fmt-check lint test build test:integration; do
  expected+="$gate"$'\n'
  : >"$EVENTS"
  if FAIL_GATE="$gate" task --dir "$scratch" check; then
    printf 'FAIL: check swallowed %s failure\n' "$gate" >&2
    exit 1
  fi
  printf '%s' "$expected" >"$scratch/expected"
  cmp -- "$scratch/expected" "$EVENTS"
done
: >"$EVENTS"
task --dir "$scratch" check
cmp -- "$scratch/expected" "$EVENTS"
# Independently verify lint retains every ordinary gate and the architecture gate.
{
  printf 'version: "3"\ntasks:\n'
  awk '/^  lint:$/ { copying=1 } copying && /^  [^ ]/ && !/^  lint:$/ { exit } copying { print }' "$root/Taskfile.yml"
  for gate in lint:vet lint:golangci lint:ai lint:architecture; do
    printf '  %s:\n    cmds:\n' "$gate"
    printf "      - 'printf \"%%s\\\\n\" \"%s\" >> \"\$EVENTS\"; test \"\${FAIL_GATE-}\" != \"%s\"'\n" "$gate" "$gate"
  done
} >"$scratch/Taskfile.yml"
expected=''
for gate in lint:vet lint:golangci lint:ai lint:architecture; do
  expected+="$gate"$'\n'
  : >"$EVENTS"
  if FAIL_GATE="$gate" task --dir "$scratch" lint; then
    printf 'FAIL: lint swallowed %s failure\n' "$gate" >&2
    exit 1
  fi
  printf '%s' "$expected" >"$scratch/expected"
  cmp -- "$scratch/expected" "$EVENTS"
done
: >"$EVENTS"
task --dir "$scratch" lint
cmp -- "$scratch/expected" "$EVENTS"
# Runtime verification must remain a required child of the full test gate.
{
  printf 'version: "3"\ntasks:\n'
  awk '/^  test:$/ { copying=1 } copying && /^  [^ ]/ && !/^  test:$/ { exit } copying { print }' "$root/Taskfile.yml"
  for gate in test:unit test:race test:e2e test:runtime; do
    printf '  %s:\n    cmds:\n' "$gate"
    printf "      - 'printf \"%%s\\\\n\" \"%s\" >> \"\$EVENTS\"; test \"\${FAIL_GATE-}\" != \"%s\"'\n" "$gate" "$gate"
  done
} >"$scratch/Taskfile.yml"
expected=''
for gate in test:unit test:race test:e2e test:runtime; do
  expected+="$gate"$'\n'
  : >"$EVENTS"
  if FAIL_GATE="$gate" task --dir "$scratch" test; then
    printf 'FAIL: test swallowed %s failure\n' "$gate" >&2
    exit 1
  fi
  printf '%s' "$expected" >"$scratch/expected"
  cmp -- "$scratch/expected" "$EVENTS"
done
: >"$EVENTS"
task --dir "$scratch" test
cmp -- "$scratch/expected" "$EVENTS"
printf 'check/lint/test aggregate regression scenarios passed\n'
