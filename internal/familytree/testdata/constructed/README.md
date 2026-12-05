# Constructed dispatch application (ST-TERN; S09-AC1/4)

This is a deliberately constructed, dependency-free example, **not an external
real-world pilot**. It demonstrates the accepted rules, not additional policy.
Two commands compose repository roots. `internal/platform` supplies a dispatch
message; `internal/contracts` owns the store contract. Both have real children
and grandchildren. `pkg/message` is intentionally global. `pkg/reverse` is an
intentionally misplaced helper in the default build.

The default selection is valid Go, runs, and deliberately violates every rule.
The `corrected` build preserves directories and demonstrates hierarchy-first
repairs. It is also valid Go, runs, and produces no lint diagnostics. Dormant
adapters still count: lint checks selected packages, not just executed calls.
Default `child.Run` is deliberately not called by the default platform, avoiding
an import cycle while still demonstrating an upward dependency.

## Try it

From the **linter repository root**:

```sh
binary="$(mktemp -d)/familytree"
go build -o "$binary" ./cmd
cd internal/familytree/testdata/constructed
go test ./...                       # succeeds: intentional violations compile
go run ./cmd/dispatch               # v1 ready
"$binary" lint --format=json        # exit 1, FTA001–FTA011, tests included
"$binary" graph                     # exit 0; observed edges, NOT a clean verdict
go test -tags=corrected ./...        # succeeds
"$binary" lint --tags=corrected     # exit 0, no diagnostics
go run -tags=corrected ./cmd/dispatch # record dispatch:ready
```

No root flags, root lists or global allowlists are needed. The built command
automatically discovers `cmd/dispatch`, `cmd/report`, `internal/platform` and
`internal/contracts`; descendants remain separate boundaries. Use lint, not
successful graph export, as the hard-rule gate. Remove the temporary binary's
directory when finished. Lint does not rewrite the example.

## Source/scenario map

Paths below are relative to this module. Anchors name representative diagnostics;
imports, calls and references may each report their own evidence. Positions are
asserted in `../../e2e_constructed_evidence_test.go`.

| Rule | Default source/anchor | Corrected/legal control |
|---|---|---|
| FTA001 | `internal/platform/platform.go:8` calls `child/leaf.Open`, skipping `child`; the hard-ignore comment does not remove it | `platform/corrected.go` calls `child.Run`; `child/corrected.go` calls its immediate `leaf` |
| FTA002 | `internal/platform/child/broken.go:10` calls ancestor `platform.Run`; `contracts/middle/deep/broken.go` also imports its ancestor | The child no longer reaches upward; callers provide composition |
| FTA003 | `internal/platform/child/broken.go:10` calls sibling `sibling.Label`; `broken_test.go:11` does the same, with no test exemption | The platform parent composes `sibling.Label` and `child.Run`; corrected tests use their own resource |
| FTA004 | `internal/contracts/middle/deep/broken.go:7`: `DB.Read` satisfies grandparent `contracts.Store`, even without a binding | `deep.DB.Fetch` satisfies immediate-parent `middle.Driver`; `middle.Bridge.Read` satisfies its immediate-parent `contracts.Store` |
| FTA005 | `internal/contracts/middle/deep/broken.go:11`: `Bound` explicitly assigns `DB{}` to grandparent `Store` | `middle.New` binds `deep.DB` locally; `contracts.Read` binds `middle.Bridge` in the parent |
| FTA006 | `pkg/reverse/broken.go:7` calls governed `contracts.Version` | `pkg/reverse/corrected.go` accepts a value instead; `leaf -> pkg/message` is legal in both builds |
| FTA007 | `internal/contracts/middle/broken.go:5` repeats ancestor name `Store` | Corrected local contract is named `Driver`; justified `Muted` warning suppression works in both builds |
| FTA008 | `internal/contracts/middle/broken.go:10`: unknown `FTA999` | Remove the unknown directive, not the hard error |
| FTA009 | Same file, line 13: malformed `FTA7` | Remove malformed directive; valid FTA007 uses uppercase ID, exactly three digits and an explanation |
| FTA010 | Same file, line 16: unused FTA007 directive before `Unused` | Remove unnecessary directive; the valid `Muted` directive actually suppresses a warning |
| FTA011 | `internal/platform/platform.go:7`: attempted FTA001 suppression | Remove forbidden directive and repair the skipped boundary; FTA001 remains independently asserted in the default build |

## Repair in hierarchy order

1. Inspect owners and `treePath`, not just the import spelling. Repair platform
   through `platform -> child -> leaf`. Put sibling coordination in platform,
   not in the child. The commands may compose top-level roots, but receive no
   privilege to reach their descendants.
2. Repair the contract chain locally: keep root `Store.Read`, introduce
   `middle.Driver.Fetch`, wrap it in `middle.Bridge.Read`, then bind in each
   immediate parent. Merely deleting `Bound` is insufficient: FTA004 still sees
   structural satisfaction. Do not move the store implementation into `pkg`.
3. Keep global helpers independent by passing values into them. Reserve root
   `pkg` for genuinely global definitions; moving everything there erases the
   boundaries rather than repairing the hierarchy.
4. Remove invalid/unused directives and rename distinct contracts. Retain only
   the explained, declaration-local FTA007 suppression for `Muted`. Rerun tests
   and lint on the corrected selection; a validation error alone is not proof
   that the underlying hard error survived.

## Executable evidence

From the linter root, `go test -count=1 ./internal/familytree -run
'^TestE2EConstructedApplication$'` checks both selections with genuine `Analyze`
and a freshly built binary. It checks exact diagnostic counts, all eleven IDs,
severities, representative line/column anchors, symbol/owner identity, concrete
interface identity and tree paths. CLI JSON must match every analyzer field;
graph JSON must match the observed graph, including violating edges. Both Go
build/test selections and command output must succeed independently of lint.

Compiler production/test representations retain their dependency evidence;
physical directives must appear only once. For every rule's representative
(including the test-only sibling violation), fault cases damage real diagnostics
(ID, severity, position, owners, symbols, path or omission) and require the same
candidate oracle to reject them. Repeated compiler test representations must all
retain the correct source anchor; one correct copy cannot mask a damaged copy.
These are regression checks, not acceptance or claims of independent review.
Root gates and independent reviews remain required.
