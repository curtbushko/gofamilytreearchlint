# Real dependency/interface fixtures and remaining scaffold

Run `task test:e2e` from the repository root (also included by `task test`).
`expectations.json` remains a provisional scenario registry, not a public output
schema. Each case names its enforcing Story; `TestE2EScenarioOwnership` pins these
assignments. Public CLI/output contracts remain unresolved; FTA001–FTA011 IDs and suppression validation are accepted in FTA-20261203-062912.

## Active production stages

`TestE2ERealAnalysisPending` now runs every Story-05 case, plus hard-suppression,
through real source loading/extraction, ownership, graph construction and
FTA001/002/003/006 checking. Story-06 incidental-value, incidental-pointer,
binding, immediate-parent-interface and sibling-incidental-satisfaction cases
also run the real FTA004/005 checks. Duplicate-name cases exercise real FTA007.
Story-07 cases exercise the directive parser/filter on real rule results, checking
FTA008–FTA011 Error diagnostics and preservation of every underlying hard diagnostic.
Tests intentionally compose stages in-process: default `Analyze` still requires
source-extraction integration. Renderers and the released CLI remain unavailable;
these results do not establish CLI exit behavior.

The shared corpus contains coexisting legal and illegal examples. Per-scenario
assertions check every diagnostic in the relevant file; shared-protobuf checks
both API and Server. `TestE2EDependencyCorpus` additionally checks the complete
default corpus against the registry's violation files, so unrelated unexpected
violations cannot disappear behind per-file selection. Alternate-tag enforcement
is checked separately. `pkg/protocol` and `pkg/independent` physically exercise the
accepted repository-root global convention without an allowlist.

The old scripted anchors identify selected names. Real extraction correctly
positions a call at its whole expression and a reference at its selected name.
The active assertions retain both: the exact selected-name anchor, endpoint
identity, rule, severity, owners and tree path, plus the corresponding call.
These tests do not substitute scripted diagnostics for actual checker results.

Additional focused tests (`dependency_test.go`, `graph_test.go`) cover multiple
roots including cmd/app, descendant restrictions, ordinary generated violations,
API-test-to-Server rejection, nested pkg restrictions, blank imports, references
without calls, compiler-cache package-qualified ownership, lossless aggregation,
resolution status, malformed inputs and cancellation. Parent callback composition
and unused-child legality are active real-fixture scenarios. Source tests retain
application test variants but exclude the Go tool's synthetic test executable;
ordinary generated application mains, even with .test import paths, remain loaded.

## Interface checks

`interfaces_test.go` checks independent value/pointer method sets, six positioned
binding forms (declaration, assignment, argument, conversion, composite literal,
return), and cancellation/recovery. It reruns the dependency rules on the enriched
graph and verifies legal sibling satisfaction plus parent callback wiring.
`interfaces_identity_test.go` uses real loaded fixtures for generated service
interfaces, immediate-parent allowance, global interfaces, aliases preserving
original definition ownership, embedding, external bindings and generic limits.

FTA004 emits one error per forbidden concrete/interface pair; graph edges retain
both satisfying method sets. FTA005 retains each explicit binding's caller/site,
concrete origin and interface definition separately. Binding positions identify
the converted expression, not the declaration's identifier used by the old script.
Structural enumeration of uninstantiated generic types/interfaces is explicitly
limited and recorded in `Graph.Limitations`; actual instantiated explicit bindings
are checked with their Go types. This is not complete generic structural analysis.

## Reporting policy (internal and provisional)

Graph edges preserve every source fact, including same-owner facts, imports,
selectors, calls, bindings and unresolved dynamic calls. Satisfaction edges are
separate from source dependencies and retain concrete identity and method-set
kind. Binding edges retain caller identity and concrete origin independently. Resource aggregation is
sorted by source owner, target owner and kind and retains each contributing edge.
Symbols and edges are deterministically sorted independently of input ordering.
No dynamic target is inferred; positioned source limitations remain inspectable.

Dependency diagnostics report every violating import, call and reference.
Selector/reference duplicates at the same position and exact endpoints collapse
to one reference diagnostic. Distinct positions, imports and calls remain distinct;
all underlying facts remain in the graph. Binding facts are for FTA005, not a
fabricated sibling runtime dependency. Unclassified endpoints and unsupported
fact kinds fail explicitly rather than returning a clean verdict. No comment or
checker option disables a dependency hard rule.

## Remaining scaffold and safety

`TestE2EScaffold` still exercises test-private transport for not-yet-activated
Stories; its fake rules are test-only. Deliberate fault tests reject wrong IDs,
positions, owners, severity, repair paths, missing/extra diagnostics and false-clean
transport. They do not establish production rule correctness.

Fixture build tests type-check the corpus across all registered build tags.
The invalid-Go fixture is isolated. Process smoke tests still require the skeleton
to fail explicitly, not falsely succeed. Subprocesses have bounded contexts and
closed/default stdin; workspace discovery, proxies, ambient GOFLAGS and automatic
toolchain downloads are disabled. Copies reject symlinks/special files and are
cleaned by testing. Generated protobuf fixtures are dependency-free stand-ins,
not protobuf or gRPC conformance evidence.

Ownership-stage tests remain active independently of dependency checking.
Suppression tests cover canonical ID syntax, required explanation, declaration-local
filtering, unused requests, test-variant deduplication and unsuppressible errors.
A comment before a grouped declaration covers its direct names; a comment before
an individual spec covers only that spec, never nested declarations in a body.
CLI and final release/pilot conformance remain their owners' work. No scaffold
result is release acceptance.
