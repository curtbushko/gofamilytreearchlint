# gofamilytreearchlint

A Go family-tree architecture linter **skeleton**, not a working analyzer. Loading,
analysis, rules and reporting remain unimplemented. The executable delegates to
`familytree.Run`, reports unavailable functionality on stderr and exits nonzero;
it does not print a successful analysis or accept a released CLI contract.

## Development

Module: `github.com/curtbushko/gofamilytreearchlint`. Use Go **1.26.8 or newer**
(the locked Nix development toolchain selects Go 1.26), Task, golangci-lint v2,
and go-ai-lint v1.0.0. The skeleton uses only standard-library dependencies.
The Go minimum matches the shared lint configuration's Go 1.26.8 target.

`flake.nix` and `.envrc` provide the development environment. Its current shell
hook can pull on `main` and copy shared lint configuration; do not enter it when
those side effects are inappropriate. Existing installed tools can run the same
Task commands without invoking that hook.

```sh
task build             # bin/<GOOS>-<GOARCH>/gofamilytreearchlint (.exe on Windows)
task install           # $GOBIN/gofamilytreearchlint, or first $GOPATH/bin
task --list            # available targets
```

`task install` uses `go build -o` so that the installed executable has the project
name, not `cmd` (the name that `go install ./cmd` would produce). Build/install do
not require Git metadata, a remote, or a particular checkout directory name.
Paths with spaces are supported. The Task commands require a POSIX shell;
`GOOS`/`GOARCH` select the build target, and cross-built binaries need a matching
host to run.

`task run` runs the built executable. Expect a failure while this is a skeleton:
nonzero is intentional, not a build failure. Exact exit numbers, flags, commands,
classification input and machine-output schemas are still unresolved under
proposal FTA-20261201-124059 reference 1c-f. No sample analyzer syntax is promised.

## Verification

`task check` runs formatting, ordinary lint, unit/race tests, build and integration
gates. Individual targets are `fmt-check`, `lint`, `test`, `build` and
`test:integration`. Integration includes real Task wiring, formatting failure
propagation and remote-free build/install regression scenarios. Command tests
compare the executable's streams and status to the in-process runner.
Architecture lint and analyzer E2E scenarios belong to later work; no placeholder
passing gates are supplied for them. Independent reviews determine acceptance.

## Package map

| Path | Responsibility and dependency direction |
| --- | --- |
| `cmd/` | Composition entry: process arguments/streams → `familytree.Run`; only the entry calls `os.Exit`. |
| `internal/familytree/` | Root resource: concrete analysis DTOs, orchestration, resource/graph/rule/reporting seams. Calls its immediate `source` child. |
| `internal/familytree/source/` | Source facts and loader contract; standard Go tooling only, never imports its parent. |
| `tests/` | Shell regression checks for the repository Task surface; not analyzer implementation. |

Graph, ownership, rules and reporting remain files in the root resource, not
sibling layer packages. There is no shared-contract package or upward child
import. Error-returning stubs expose package-local `ErrNotImplemented` through
`errors.Is`; helpers without errors are documented unsupported seams, not proof
of successful analysis.

`cmd/` is a composition entry, not an approved architecture-policy exemption.
Independent-package classification, entry/root/workspace semantics, test scope,
generated aliases, diagnostic IDs/severity and CLI/output contracts remain open
as recorded in design §8 and the Story's 1c-a–1c-f references. This package map
describes current source organization, not a resolution of those choices.

See [the design](docs/family-tree-linter-design.md) for intended future behavior.
