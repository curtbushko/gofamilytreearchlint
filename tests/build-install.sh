#!/usr/bin/env bash
# Verify the real Task targets in a source copy without Git remote metadata.
set -euo pipefail
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
cp -R "$root/cmd" "$root/internal" "$root/go.mod" "$root/go.sum" "$root/Taskfile.yml" "$scratch/"
export GOBIN="$scratch/installed tools"
# Keep dependency downloads outside the disposable GOPATH used below. Module
# cache directories are read-only and would prevent the scratch cleanup.
GOMODCACHE=$(go env GOMODCACHE)
export GOMODCACHE
unset GOOS GOARCH
os=$(go env GOOS)
arch=$(go env GOARCH)
binary=gofamilytreearchlint
if [[ "$os" == windows ]]; then binary+=.exe; fi

task --dir "$scratch" build
built="$scratch/bin/$os-$arch/$binary"
test -x "$built"
task --dir "$scratch" install
test -x "$GOBIN/$binary"
GOBIN='' GOPATH="$scratch/workspace" task --dir "$scratch" install
test -x "$scratch/workspace/bin/$binary"
mkdir "$scratch/fixture"
printf 'module example.test/install\n\ngo 1.26\n' > "$scratch/fixture/go.mod"
printf 'package install\nfunc Run() {}\n' > "$scratch/fixture/install.go"
for executable in "$built" "$GOBIN/$binary" "$scratch/workspace/bin/$binary"; do
  (cd "$scratch/fixture" && GOWORK=off "$executable") > "$scratch/stdout" 2> "$scratch/stderr"
  test ! -s "$scratch/stdout"
  test ! -s "$scratch/stderr"
  if (cd "$scratch/fixture" && "$executable" unsupported) > "$scratch/stdout" 2> "$scratch/stderr"; then
    printf 'FAIL: command accepted invalid arguments: %s\n' "$executable" >&2
    exit 1
  fi
  test ! -s "$scratch/stdout"
  grep -F 'use --help' "$scratch/stderr"
done
printf 'build/install regression scenarios passed\n'
