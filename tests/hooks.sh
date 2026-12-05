#!/usr/bin/env bash
# Both supported local hook entry points must invoke the full check aggregate.
set -euo pipefail
for tool in dirname mktemp chmod cmp grep awk mkdir mv bash; do
  command -v "$tool" >/dev/null
done
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
scratch=$(mktemp -d)
trap 'mkdir -p "$root/.trash"; mv -- "$scratch" "$root/.trash/"' EXIT
printf "#!/bin/sh\nprintf \"%%s\\\\n\" \"\$*\" >> \"\$EVENTS\"\nexit \"\${FAIL_TASK:-0}\"\n" >"$scratch/task"
chmod +x "$scratch/task"
export PATH="$scratch:$PATH" EVENTS="$scratch/events"
printf 'check\n' >"$scratch/expected"
for status in 0 1; do
  : >"$EVENTS"
  actual=0
  FAIL_TASK="$status" bash "$root/.githooks/pre-commit" || actual=$?
  test "$actual" -eq "$status"
  cmp -- "$scratch/expected" "$EVENTS"
done
# pre-commit's local system hook is declarative; verify its command and scope.
test "$(grep -c 'entry: task check' "$root/.pre-commit-config.yaml")" -eq 1
grep -q 'pass_filenames: false' "$root/.pre-commit-config.yaml"
grep -q 'always_run: true' "$root/.pre-commit-config.yaml"
test "$(grep -c 'run: task check' "$root/.github/workflows/check.yml")" -eq 1
# Architecture must also run independently when an ordinary gate fails first.
awk '/^  architecture:$/ { copying=1 } copying && /^  [^ ]/ && !/^  architecture:$/ { exit } copying { print }' "$root/.github/workflows/check.yml" >"$scratch/architecture-job"
grep -q 'run: task lint:architecture' "$scratch/architecture-job"
grep -q 'go-version-file: go.mod' "$scratch/architecture-job"
if grep -Eq '^[[:space:]]*(needs:|if:|continue-on-error:)' "$scratch/architecture-job"; then
  printf 'FAIL: independent architecture job is conditional or permits failure\n' >&2
  exit 1
fi
# Keep both CI installations and documentation aligned with go-task in flake.lock.
# When updating the lock, verify its go-task version on all supported systems.
task_version=3.48.0
test "$(grep -Fc "go install github.com/go-task/task/v3/cmd/task@v$task_version" "$root/.github/workflows/check.yml")" -eq 2
grep -Fq "Task v$task_version," "$root/README.md"
# Both configurations must be available without entering the mutating Nix hook.
test -s "$root/.golangci.yml"
test -s "$root/.go-ai-lint.yml"
printf 'hook/CI regression scenarios passed\n'
