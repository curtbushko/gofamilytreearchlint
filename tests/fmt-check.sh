#!/usr/bin/env bash
# Exercise the real Task shell in a disposable repository, never the source tree.
set -euo pipefail
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
real_git=$(command -v git)
real_task=$(command -v task)
cp -- "$root/Taskfile.yml" "$scratch/Taskfile.yml"
cd -- "$scratch"
"$real_git" init -q
"$real_git" remote add origin https://example.invalid/fmt-check.git
mkdir files tools
file=$'files/space quote\' and\nnewline.go'
printf 'package example\n' > "$file"
"$real_git" add -- "$file"
printf 'package example\n' > files/untracked.go

check_pass() {
  if ! "$real_task" fmt-check; then
    printf 'FAIL: %s should pass\n' "$1" >&2
    exit 1
  fi
}
check_fail() {
  if "$real_task" fmt-check; then
    printf 'FAIL: %s should fail\n' "$1" >&2
    exit 1
  fi
}

check_pass 'formatted tracked and untracked files with unusual filenames'
printf 'package example;var X=1\n' > "$file"
cp -- "$file" before
check_fail 'unformatted file'
cmp -- before "$file"
printf 'package example\n' > "$file"

# Simulate both no output and partial output before an enumeration error.
# Other Git invocations (including Task variables) still use real Git.
export REAL_GIT="$real_git"
# Quoted heredoc defers variable expansion to the injected Git process.
cat > tools/git <<'GIT'
#!/usr/bin/env bash
if [[ ${1-} == ls-files ]]; then
  if [[ ${PARTIAL-} == yes ]]; then printf 'files/untracked.go\0'; fi
  printf 'simulated enumeration failure\n' >&2
  exit 42
fi
exec "$REAL_GIT" "$@"
GIT
chmod +x tools/git
export PATH="$scratch/tools:$PATH"
check_fail 'empty enumeration failure (BASH-001/BASH-TEST-1)'
export PARTIAL=yes
check_fail 'partial enumeration failure'
rm -- tools/git

printf '%s\n' '#!/usr/bin/env bash' \
  'printf "simulated gofmt failure\n" >&2' 'exit 43' > tools/gofmt
chmod +x tools/gofmt
check_fail 'gofmt failure'
rm -- tools/gofmt

# Empty repositories must succeed without invoking gofmt on stdin.
rm -- "$file" files/untracked.go
"$real_git" rm -q --cached -- "$file"
printf '%s\n' '#!/usr/bin/env bash' 'exit 44' > tools/gofmt
chmod +x tools/gofmt
check_pass 'empty repository'
printf 'fmt-check regression scenarios passed\n'
