#!/usr/bin/env bash
# Exercise the actual runtime Task command, not just its parent aggregate.
set -euo pipefail
for tool in dirname mktemp cp mkdir chmod task cmp mv; do
  command -v "$tool" >/dev/null
done
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
scratch=$(mktemp -d)
trap 'mkdir -p "$root/.trash"; mv -- "$scratch" "$root/.trash/"' EXIT
cp "$root/Taskfile.yml" "$scratch/Taskfile.yml"
mkdir "$scratch/tools"
# Only the Go invocation is replaced: Task still interprets the real target.
# The shim reads these variables when Task invokes it, not during setup.
# shellcheck disable=SC2016
printf '#!/bin/sh\ncase "$*" in\n  "env GOOS") echo linux ;;\n  "env GOARCH") echo amd64 ;;\n  "env GOBIN") echo /unused ;;\n  *) printf "%%s\\n" "$@" >> "$EVENTS"; exit "${FAIL_GO:-0}" ;;\nesac\n' >"$scratch/tools/go"
chmod +x "$scratch/tools/go"
export PATH="$scratch/tools:$PATH" EVENTS="$scratch/events"
printf '%s\n' test -count=1 -v ./cmd >"$scratch/expected"
for status in 0 1; do
  : >"$EVENTS"
  actual=0
  FAIL_GO="$status" task --dir "$scratch" test:runtime || actual=$?
  if [[ "$status" -eq 0 ]]; then
    test "$actual" -eq 0
  elif [[ "$actual" -eq 0 ]]; then
    printf 'FAIL: runtime gate swallowed a Go test failure\n' >&2
    exit 1
  fi
  # No caching, package broadening, command substitution or omitted execution.
  cmp -- "$scratch/expected" "$EVENTS"
done
printf 'uncached runtime gate regression scenarios passed\n'
