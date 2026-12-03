# Family Tree Architecture — Linter Design

**Status:** Implementation specification · Go first  
**Architecture:** [Family Tree Architecture](family-tree-architecture.md)
**Policy decisions:** [Decision register](decision-register.md), accepted human corrections recorded 2026-12-03.

## Purpose

The Family Tree linter checks that Go source code follows the resource hierarchy on disk. It builds the observed source graph first, identifies the files and resources that own each symbol, and compares the observed dependencies with the directory tree.

The linter must do three things well:

1. Reject code that violates Family Tree Architecture (FTA).
2. Explain the exact relationship that failed and how to follow the existing tree instead.
3. Produce a source-derived graph that other tools can inspect or use for refactoring.

It does **not** decide whether a design is elegant, ban `Service` or `Manager` names, or require a graph database or source annotations.

## 1. Model

A **resource** is a directory in the selected resource tree. The `.go` files directly in that directory belong to that resource. Child directories are child resources unless separately classified as independent packages. Go types, functions, fields, and methods belong to the resource containing their definitions.

A **source dependency** is a statically established use of a symbol, type, package, or function from another resource. A **call** is a particular source dependency. An **interface-satisfaction relationship** is checked separately: it can exist without a call or reference.

The filesystem establishes permitted ownership edges. Observed source edges need only be a **subset** of those edges; an unused child does not fail lint.

Multiple top-level governed resource roots may directly call/reference other top-level roots. This permission applies only to the root endpoints: it does not permit a root to skip into another root's descendants, or any descendant to cross into another root or its branch. Entry points such as `cmd/app` use the same root-level rule, not a blanket exemption. The repository-root `pkg/` subtree is classified separately as global packages.

### Example resource tree

```text
internal/platform/
├── platform.go
├── api/
│   └── api.go
├── cli/
│   └── cli.go
└── server/
    ├── server.go
    └── storage/
        ├── storage.go         # Store interface
        ├── postgres/
        │   └── postgres.go
        └── sqlite/
            └── sqlite.go
```

Permitted cross-resource source calls include:

```text
platform.Run       → server.Run
platform.Run       → api.Start
server.Run         → storage.Open
storage.Open       → postgres.Open
```

Prohibited calls include:

```text
platform.Run       → storage.Open       # skips Server
api.Start          → server.Run         # sibling branch
postgres.Open      → storage.Open      # upward
postgres.Open      → sqlite.Open       # sibling branch
```

There is **no required call** from every parent to every child. The call graph and file tree are not required to be identical.

## 2. Rules

Every hard-rule violation fails the linter. **Hard errors have no exceptions or suppression comments.** FTA001–FTA007 and the suppression-validation identifiers FTA008–FTA011 are frozen by accepted decision FTA-20261203-062912.

| ID | Severity | Check |
|---|---|---|
| `FTA001` | Error | Within a governed tree, a resource may reference/import itself and its **immediate children**. A grandchild dependency skips a level. Top-level root-to-root dependencies and imports of global `pkg/` packages are permitted by their explicit classification rules. |
| `FTA002` | Error | No reference or import from a child to an ancestor. |
| `FTA003` | Error | No references/imports across siblings or unrelated resource branches, except directly between top-level governed roots. Descendants receive no cross-root permission. |
| `FTA004` | Error | A concrete type must not satisfy an application-defined interface owned by a **non-immediate ancestor**, even when never assigned to it. |
| `FTA005` | Error | Separately identify an explicit binding to a non-immediate-ancestor interface when it violates Rule 4. It is not an extra ban on parent-owned sibling composition. |
| `FTA006` | Error | An independent package must not import or reference resource-owned concrete types or implementation symbols. |
| `FTA007` | Warning | Duplicate application-defined interface name along an ancestor–descendant path. Sibling branches may reuse names. |
| `FTA008` | Error | Unknown, correctly formatted rule ID in an ignore directive. |
| `FTA009` | Error | Malformed ignore directive, malformed rule ID, or missing required explanation. |
| `FTA010` | Error | Unused valid warning suppression. |
| `FTA011` | Error | Attempt to suppress a known non-warning/error rule. |

### Interface locality

```text
storage/
├── storage.go             # Store interface
└── postgres/              # DB implements Store: allowed
```

```text
storage/
├── storage.go             # Store interface
└── database/
    ├── database.go        # Connection interface
    └── postgres/          # DB implements Connection: allowed
                            # DB also implements Store: FTA004 error
```

For `FTA004`, the analyzer checks both value and pointer method sets. Structural satisfaction counts **even if no code uses the interface**. This is an intentionally strict FTA rule. It must not be weakened into a check for explicit assignments alone.

A parent may construct its children and wire siblings together through concrete values, interfaces, or functions. This is legitimate composition *in the parent*. The linter must not invent a sibling-import violation merely because the parent passes a value from one child into another child's callback. Likewise, accidental satisfaction of a **sibling-owned** interface is not itself a Rule 4 violation; sibling source imports remain prohibited.

Interfaces defined by the Go standard library or genuinely external packages are not subject to the non-immediate-ancestor rule. Interface names can match across unrelated sibling branches.

### Global packages and shared types

Every package physically under the analyzed repository's root `pkg/` directory is global and may be imported from anywhere, including other global packages. No allowlist is required. Moving code into that subtree intentionally changes it to global scope. Global packages still must not depend on governed implementation symbols (FTA006).

Generated code, including Protobuf messages and generated service interfaces, may be placed anywhere. Its actual directory determines its ownership and permissions; there is no generated-code exemption. Test files likewise obey the production boundaries: an API test may not import its Server sibling.

```text
src/
├── pkg/protocol/task/v1/
│   ├── task.proto
│   └── task.pb.go
└── internal/platform/
    ├── api/
    └── server/
        └── storage/
            └── postgres/
                ├── postgres.go
                └── walpb/
                    ├── record.proto
                    └── record.pb.go
```

- API and Server may both import global `pkg/protocol/task/v1`. They still may not import one another when they are sibling descendants of Platform.
- Postgres may import its immediate `walpb` child. A sibling such as SQLite may not import Postgres's `walpb` package.
- The repository-root `pkg/` subtree is automatically global. A nested resource directory merely named `pkg` does not gain that classification. `internal/` remains a Go visibility mechanism, not by itself an FTA classification.
- An in-repository package outside a selected resource root is **not automatically external**. It must be recognized as another governed root, a global package under repository-root `pkg/`, or remain explicitly unclassified. Canonical paths and definition positions determine ownership; a symlink into governed code is not a move into global scope.

## 3. Analysis pipeline

The scanner operates on the selected build configuration and module/workspace:

1. **Load packages.** Use `go/packages` with syntax, type information, resolved imports, file positions, and package/module identities. Respect build tags and generated files included in the build.
2. **Collect source facts first.** Record function and method calls, type and value references, selector uses, package imports, and their exact source/target objects. Resolve method calls using type information where possible. Label uncertain dynamic targets; do not invent call edges.
3. **Assign owners from disk.** Resolve real file paths, identify the selected resource root, and assign each definition to its containing resource directory. Preserve a separate category for external and independent packages.
4. **Construct the observed graph.** Keep calls, references, imports, and interface relationships as distinct edge types. Aggregate symbol edges into resource-to-resource edges without discarding their source locations.
5. **Compare with the file tree.** Within a governed tree, each cross-resource edge must point to an immediate child. Separately permit direct top-level root-to-root dependencies and imports of global packages. Classify remaining violations as skipped generation, upward, or cross-branch; retain FTA006 for global-to-governed implementation dependencies.
6. **Check interfaces independently.** Collect named application-defined interfaces and concrete named types. Use `go/types` to test value and pointer method sets against interfaces declared in ancestor resources. Reject satisfaction of any non-immediate ancestor interface, even without a call. Report explicit invalid bindings separately.
7. **Emit diagnostics and graph.** Diagnostics explain the violation and preferred repair path. An optional machine-readable graph can support visualizers and refactoring tools.

The first implementation should not require whole-program SSA to enforce **resolved** cross-resource references. SSA and more complete call-graph techniques may be added later for richer graphs; they do not replace import and type checking.

### Build and analysis limits

- Different Go build tags or platforms may produce different graphs. CI should analyze each supported build configuration rather than assuming one run covers them all.
- Interfaces, callbacks, reflection, `unsafe`, and dynamic dispatch may obscure runtime targets. The linter enforces relationships it can establish statically and reports unsupported analysis explicitly; it must not claim a complete runtime call graph.
- Test files, generated code, multiple Go modules, and external package classification need explicit treatment in the first implementation (see §8).
- Paths alone are insufficient for symbol relationships within one Go package. Use the definitions' source file positions and resolved Go objects, not just imports.

## 4. Diagnostic contract

Each error must include:

- Stable rule ID, severity, source file/line/column.
- Calling or referencing symbol and its resource owner.
- Target symbol or interface and its resource owner.
- The observed dependency type and the relevant path in the resource tree.
- A one-sentence reason and an actionable fix that **follows the existing call hierarchy first**.

### Skipped-generation example

```text
internal/platform/platform.go:42: FTA001: dependency skips Server

  Call:    platform.Run → storage.Open
  Source:  platform
  Target:  platform/server/storage

  Why: Platform may directly call Server, not Server's child Storage.

  Fix: Call a Server operation from Platform. Have Server call
       storage.Open. Keep the existing resource ownership.

  Expected path: platform → server → storage
```

### Sibling example

```text
internal/platform/api/api.go:18: FTA003: sibling dependency

  Call:   api.Start → server.Run
  Owners: platform/api → platform/server

  Why: API and Server are siblings.

  Fix: Let Platform coordinate the two resources. Do not make
       API import Server or introduce a shared service wrapper.
```

### Interface example

```text
internal/platform/server/storage/database/postgres/postgres.go:11:
FTA004: implementation satisfies a non-parent ancestor interface

  Type:      postgres.DB
  Interface: storage.Store
  Owners:    storage/database/postgres → storage

  Why: Only immediate-parent interfaces may be implemented.

  Fix: Expose the implementation through Database's contract,
       or reconsider the resource hierarchy if Database adds no
       real responsibility. Renaming Store will not remove
       structural method-set satisfaction.
```

**Resolution order:** (1) follow the current parent-child call path; (2) add the missing operation at an intermediate resource if needed; (3) recheck all affected edges; (4) move or merge resources **only as a last resort** when their ownership is actually wrong. A linter must not casually suggest moving files: that can create cascading new violations.

A diagnostic proposes a fix; it does not silently change source files. Machine-readable diagnostics should retain rule code, source and target identifiers, and the suggested path, so humans and coding agents receive the same facts.

## 5. Warning suppression

Only warnings can be suppressed. For the duplicate-interface-name warning:

```go
//familytree:ignore FTA007 -- Separate contracts intentionally share this name.
type Connection interface { /* ... */ }
```

- Applies to the immediately following declaration and the named warning only.
- The explanation after `--` is required.
- Validate the complete directive token structure and require a non-empty explanation after `--`.
- Validate rule-ID shape before registry lookup: uppercase `FTA` followed by exactly three ASCII digits. For example, `FTA7` and `fta007` produce FTA009; `FTA999` is correctly formatted but unknown and produces FTA008. Do not silently correct an invalid token.
- Unknown IDs (FTA008), malformed directives/IDs or missing explanations (FTA009), unused valid warning suppressions (FTA010), and attempts to suppress known error rules (FTA011) are errors and fail lint, even if the architecture is otherwise valid.
- Only FTA007 may be suppressed. FTA008–FTA011 are unsuppressible validation errors, and underlying FTA001–FTA006 errors must independently remain present and failing regardless of any directive diagnostic.
- Hard architectural rules have **no** suppression mechanism, regardless of comments or external linter configuration.

Run the hard-rule checker as an independent CI gate; a wrapper such as golangci-lint must not silently filter away architectural failures.

## 6. Proposed implementation shape

Keep the analyzer small and based on Go tooling:

```text
cmd/familytree/           # CLI entry point
internal/familytree/
    load.go              # Go packages and source paths
    graph.go             # Symbols and observed relationships
    resources.go         # Ownership tree and package classification
    rules.go             # Rule checks and interface satisfaction
    diagnostics.go       # Stable, actionable errors
    suppressions.go      # Warning-only declaration comments
```

These are implementation file responsibilities, **not** a requirement to introduce service, repository, manager, adapter, or graph-database layers.

### Repository-root operation

The human explicitly requires normal execution from the repository root (FTA-20261203-162626). Discover packages, command entry points and resource ownership using normal Go layout/build facts and the directory tree. Root `pkg/` is global, root `cmd/` supplies command entry points, and conventional layouts such as `cmd/app` with `internal/platform`, several commands, or a module-root library with `cmd/app` must work without a manually enumerated forest.

Normal workflow examples:

```text
gofamilytreearchlint lint
gofamilytreearchlint graph
```

Do not require `--repo` or `--root` for ordinary use or an architecture manifest merely to describe conventional Go structure. Optional advanced overrides, if useful, are not the normal setup path. Directory ownership remains authoritative: the observed graph must not be used to promote arbitrary callees to roots and make violations disappear. Entry-point boundaries may be logically separate roots even when a repository-root library also has Go files; preserve descendant restrictions rather than applying a blanket `cmd/` exemption.

Command/option spelling, output encoding details and conventional failure handling are implementation choices within the accepted lint/graph/diagnostic outcomes, not new architectural agreements. Document and test the concrete interface; seek approval only for a material departure from accepted scope or an established public contract.

The initial tool should **not** rewrite code, auto-move resources, or require custom FTA source metadata. Refactoring support can consume the same graph later.

## 7. Acceptance tests

Use fixture Go modules and execute the real analyzer. Assert diagnostic IDs and positions, not only exit status.

| Fixture | Expected |
|---|---|
| Parent calls immediate child | Pass |
| Parent calls grandchild directly | `FTA001` error; diagnostic shows intermediate child |
| Child imports parent | `FTA002` error |
| Sibling imports sibling | `FTA003` error |
| Child imports unrelated branch | `FTA003` error |
| Parent composes independent siblings through callbacks | Pass |
| Child type satisfies immediate-parent interface | Pass |
| Grandchild type *incidentally* satisfies grandparent interface | `FTA004` error with no assignment required |
| Value-receiver and pointer-receiver variants | Both checked |
| Explicit forbidden ancestor-interface binding | Separate binding diagnostic plus structural rule when applicable |
| Duplicate interface name along ancestry | `FTA007` warning; build does not fail on that warning alone |
| Same name in sibling branches | Pass |
| Valid `//familytree:ignore FTA007 -- reason` | Warning suppressed |
| Unknown, malformed, or unused suppression | Diagnostic |
| Attempt to suppress a hard rule | Hard rule still fails |
| API and Server import a repository-root `pkg/` Protobuf contract without an allowlist | Pass |
| Move an ordinary implementation package into repository-root `pkg/`, then import it from multiple branches | Pass for those imports; the package is now global |
| One top-level governed root calls another root | Pass |
| One top-level root calls another root's child | Hard error; root-to-root permission does not include the other root's descendants |
| A descendant calls another root or its descendant | `FTA003` error |
| An API test imports its Server sibling | `FTA003` error |
| Generated source violates an ordinary ownership boundary | The same hard-rule error as handwritten code |
| Independent contract imports governed Task resource | `FTA006` error |
| Postgres imports its local `walpb` child | Pass |
| SQLite imports Postgres's `walpb` child | `FTA003` error |
| Unused child resource | Pass |
| Standard-library import | Pass |
| Same-package, different-file symbol ownership | Correct resource classification |
| Alternate build tags | Each selected configuration produces accurate results |

A pilot on a small real Go project should verify that diagnostics lead developers through the existing tree instead of recommending broad relocations.

## 8. Policy decisions and remaining implementation choices

The human resolved 8a–8d as recorded in the [decision register](decision-register.md). Earlier allowlist and test-exemption alternatives are historical proposals, not requirements.

**8a · ✓ Agreed — Global in-repository packages.** Everything under repository-root `pkg/` is global and importable anywhere, with no allowlist. Moving a definition there intentionally changes its scope. Packages elsewhere do not become external merely by being outside the selected tree. FTA006 continues to prohibit global-package dependencies on governed implementation code.

**8b · ✓ Agreed — Entry points and multiple roots.** Top-level governed roots may call other top-level roots. All other locality rules still apply: no cross-root access from descendants and no direct access into another root's descendants. Source selection/root representation is an implementation detail; public CLI syntax remains separate.

**8c · ✓ Agreed — Test code.** Tests follow production boundaries. API tests may not import their Server sibling; there is no special integration-test exemption.

**8d · ✓ Agreed — Generated code.** Generated code can belong anywhere and follows the same rules as handwritten code. Its actual directory supplies ownership. Preserve ordinary definition/object identity for aliases; no alias or generated-code bypass is introduced. The human did not separately select an alias-specific exception.

**8e · ✓ Agreed — Suppression validation and stable IDs.** Decision FTA-20261203-062912 freezes FTA001–FTA011 and makes all four suppression-validation diagnostics errors. The human also explicitly requires rule format checking. Enforce the full directive grammar, canonical `FTA` plus three ASCII digits, known-ID registry, declaration locality, non-empty explanation, warning-only filtering and unused-directive detection. Unknown/malformed/unused/non-warning directives fail lint and cannot hide an underlying architectural error.

Do not add metadata, architectural exceptions, an additional source-of-truth graph, or automated reorganization to work around these questions. Resolve them as narrowly as possible when the implementation reaches them.
