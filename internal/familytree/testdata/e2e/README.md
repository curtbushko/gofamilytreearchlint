# Activated conformance catalogue

Run `task test:e2e` from the repository root (also included by `task test`).
`expectations.json` is an internal scenario registry, not the public output
schema. Story ownership remains pinned by `TestE2EScenarioOwnership`.

## Real execution and assertions

`TestE2ERealAnalysis` runs every registered scenario, with no pending skips:

- Story 05 cases use real loading/extraction, disk ownership, graph construction
  and FTA001/002/003/006 rules. The complete default dependency corpus additionally
  rejects unexpected diagnostics outside registered violation files.
- Story 06 cases exercise real value/pointer satisfaction, explicit binding and
  duplicate interface names (FTA004/005/007), including legal sibling satisfaction
  and immediate-parent contracts.
- Story 07 cases parse real AST comments and filter actual rule results. They
  check FTA008–FTA011 errors, physical directive deduplication and preservation
  of underlying hard diagnostics, not just the existence of any error.
- Remaining loader/graph controls use `Analyze`: same-package calls must cross
  real source files without a boundary violation; the default-tag file must be
  analyzed while alternate source remains excluded. New unhandled registry cases
  fail closed rather than silently skip.

The corpus deliberately combines legal and illegal packages. Per-file assertions
check IDs, severity, endpoint names, owners, positions and relevant tree paths.
Old registry call anchors identify selected names; real extraction additionally
anchors calls at whole expressions. Interface binding assertions anchor the
converted expression rather than the declared variable. These differences are
asserted explicitly, never manufactured by scripted rules.

For the accepted representative application, all eleven rules, corrected controls,
fresh built-binary lint/graph parity and a hierarchy-first repair walkthrough, see
[the constructed dispatch example](../constructed/README.md). It is synthetic,
not an external pilot. `cmd/main_test.go` separately covers ordinary repository-root
invocation, suppression exits, selected builds and process cancellation/recovery.

## Harness and safety

`TestE2ERegistryAnchors` validates source-token anchors. The test-private scripted
transport remains only for isolated harness fault and cancellation checks; it is
not production conformance evidence. The constructed application's fault checks
instead corrupt genuine analyzer diagnostics and require their source oracle to
reject incorrect IDs, omissions, severity, owners, positions, symbols and paths.

Fixtures type-check under every registered tag selection. Invalid-Go load-failure
fixtures remain isolated: a compiler failure is not architectural detection.
Subprocesses have bounded contexts, wait delays and default/closed stdin. Fixture
copies reject symlinks and special files. Workspace discovery, proxies, ambient
GOFLAGS and automatic toolchain downloads are disabled for commands. Temporary
copies are cleaned by testing; tracked fixture source is not rewritten.

Generated protobuf files are dependency-free stand-ins, not protobuf/gRPC
conformance evidence. Focused ownership/graph tests additionally cover generated
source, aliases with original definition identity, external packages, strict test
boundaries, nested non-global `pkg`, multiple roots and cancellation. Generic
structural enumeration limitations remain reported in `Graph.Limitations`;
actual instantiated explicit bindings use Go type identity. The graph records
observed facts, not a complete runtime call graph or permission authority.

Current GREEN checks and independent review are separate gates. Catalogue and
example checks do not by themselves establish Story acceptance.
