# gofamilytreearchlint

Checks Go source dependencies against resource ownership on disk. It reports
skipped generations, upward/cross-branch dependencies, global-to-implementation
dependencies, non-parent interface satisfaction/bindings and duplicate interface
names. It never rewrites source.

## Usage

Run from the Go repository root; no repository/root flags or root enumeration are
required. After `task install`:

```sh
gofamilytreearchlint                       # lint, human-readable diagnostics
gofamilytreearchlint lint --format=json    # machine-readable diagnostic array
gofamilytreearchlint graph                 # observed graph as JSON
gofamilytreearchlint lint --tags=production --goos=linux --goarch=amd64
gofamilytreearchlint --help
```

The selected Go build supplies packages and command entry points. A module-root
library owns its descendants except conventional `cmd` or `cmd/app` entry points.
Without a root library, top-level resource directories and immediate resources
under `internal/` establish roots. Multiple `cmd/app` commands are independent
roots. Dependencies do not promote packages into roots. Only repository-root
`pkg/**` is global; nested directories named `pkg` remain governed descendants.
Canonical paths determine ownership, not import spelling or symlink placement.

Top-level roots may depend on each other, but never skip into another root's
descendants. Descendants have no cross-root privilege. Within each tree only
self/immediate-child dependencies are permitted. Tests are included by default
(`--tests=false` excludes them); generated files follow ordinary ownership rules.
Go module/workspace loading, platform selection and build tags use Go tooling.
Run each supported build configuration separately.

Lint writes diagnostics to stdout and exits 1 for any error-severity diagnostic.
Warnings alone exit 0. Operational failures (loading, cancellation, output errors)
exit 1 and report to stderr; usage errors exit 2. Empty successful text lint emits
nothing; JSON lint emits `[]`. Graph export exits 0 when export succeeds, even
when the observed graph violates policy: **use lint as the hard-rule CI gate**.
Graph output retains unresolved dependencies and limitations; it is not a complete
runtime call graph. SIGINT/SIGTERM cancel loading and analysis.

Only the immediately following declaration's FTA007 warning can be suppressed:

```go
//familytree:ignore FTA007 -- Separate contracts intentionally share this name.
type Connection interface { /* ... */ }
```

Unknown IDs, malformed directives/IDs, unused valid suppressions and attempts to
suppress errors are themselves errors (FTA008–FTA011). Underlying hard errors
remain. See [the design](docs/family-tree-linter-design.md) and
[decision register](docs/decision-register.md) for policy and remaining proposals;
the CLI mechanics above describe implementation, not new human approvals.

## Development

Module: `github.com/curtbushko/gofamilytreearchlint`. Use Go **1.26.8 or newer**,
Task v3.48.0, golangci-lint v2.14.0 and go-ai-lint v1.0.0 (the CI tool versions).
CI pins Task to the locked Nix `go-task` version (3.48.0 on all four supported
Linux/macOS systems); keep both CI installations and this requirement aligned
when updating `flake.lock`. The locked Nix toolchain selects Go 1.26; `go.mod`
and `.golangci.yml` share the 1.26.8 minimum/target. The analyzer uses `golang.org/x/tools/go/packages` and the
standard library. Lint configurations are tracked unchanged from the shared
configuration so a clean CI checkout receives the same checks.

`flake.nix` and `.envrc` provide the development environment. Its shell hook can
pull on `main` and copy shared lint configuration; avoid entering it when those
side effects are inappropriate. Installed tools can run the Task commands directly.

```sh
task build             # bin/<GOOS>-<GOARCH>/gofamilytreearchlint (.exe on Windows)
task install           # $GOBIN/gofamilytreearchlint, or first $GOPATH/bin
task --list
```

Build/install do not require Git metadata or a remote. Paths with spaces are
supported. Task commands require a POSIX shell; cross-built binaries need a
matching host to run. `task run` rebuilds before analyzing this checkout.

## Verification

`task check` runs formatting, ordinary lint, independent architecture lint,
unit/race/E2E/runtime tests, build and integration gates. Individual targets are
`fmt-check`, `lint`, `lint:architecture`, `test`, `test:e2e`, `test:runtime`, `build`
and `test:integration`. `test:runtime` runs the real-binary CLI tests in `./cmd`
without Go test caching, including failure/recovery and cancellation scenarios.
`lint` retains vet, golangci-lint and go-ai-lint and also requires
`lint:architecture`. The latter uses `go run ./cmd lint` on current source
from the repository root, includes tests and generated code, and propagates hard
errors without filters, allowlists or suppressions. It never trusts an installed
or previously built executable; graph export is not substituted for lint.

CI (`.github/workflows/check.yml`) runs `task check` on pushes and pull requests
with Go selected from `go.mod` and pinned verification tools. A separate
`architecture` job runs `task lint:architecture` even if ordinary lint/tests fail;
architecture remains required inside `task check` too. Both optional local
hook mechanisms run the same aggregate: enable the native hook with
`git config core.hooksPath .githooks`, or use `pre-commit install` with
`.pre-commit-config.yaml` (choose one). The pre-commit hook runs even for non-Go
changes. Hooks are convenience checks, not a substitute for required CI; configure
the `check` and `architecture` jobs as required branch checks in your hosting settings.

Integration includes real Task wiring, ordinary/architecture failure propagation,
clean → invalid → repaired trees despite a stale success executable on PATH,
test/generated boundary failures, hook/independent-CI wiring, uncached runtime
command execution and failure propagation, formatting failures and remote-free
build/install scenarios. CLI tests build and
execute the actual binary against temporary Go modules, including failure,
suppression, build selection and cancellation cases. Every registered E2E scenario
is activated against production analysis. The deliberately
[constructed dispatch example](internal/familytree/testdata/constructed/README.md)
exercises FTA001–FTA011 and corrected hierarchy-preserving controls with analyzer
and built-binary assertions; it is not an external pilot. Independent reviews
determine acceptance.

## Package map

| Path | Responsibility and dependency direction |
| --- | --- |
| `cmd/` | Signals, arguments and streams → `familytree.Run`; only the entry calls `os.Exit`. |
| `internal/familytree/` | Discovery, orchestration, ownership, graph, rules, suppression and reporting. Calls its immediate `source` child. |
| `internal/familytree/source/` | Go loading and source facts; never imports its parent. |
| `tests/` | Shell regressions for the Task surface. |

Graph, ownership, rules and reporting remain files in one resource rather than
sibling layer packages. Entry points receive root-level permissions, not a blanket
architecture exemption.
