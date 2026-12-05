# FTA decision register

This register records human decisions separately from source implementation and workflow acceptance. IDs below were assigned when recording this exchange, not backdated to the original design. Machine timestamps use UTC.

## Accepted policy decisions

| ID | State | Recorded at (UTC) | Decision and approval source | Relationship |
|---|---|---|---|---|
| FTA-20261203-005049 | Accepted | 2026-12-03T05:50:49Z | The human stated: “anything in /root/pkg is a pkg that can be imported anywhere. Moving code into pkg makes it global.” `/root` is interpreted as the analyzed repository root: its `pkg/` subtree is global without an allowlist. | Supersedes the design §2/§8a requirement that `pkg/` is not automatically independent and the proposed allowlist alternative under FTA-20261201-124059 / 1c-a. |
| FTA-20261203-005050 | Accepted | 2026-12-03T05:50:49Z | The human stated: “top level roots can call other roots but all the other rules apply.” Top-level governed roots may directly reference other top-level roots; descendants do not gain cross-branch access, and callers may not skip into another root's descendants. | Refines FTA-20261201-124059 / 1c-b and the default cross-branch rule at root boundaries. Does not create descendant or entry-point blanket exemptions. |
| FTA-20261203-005051 | Accepted | 2026-12-03T05:50:49Z | The human answered “No” to API tests importing Server. Test source follows the same architectural boundaries as production source. | Resolves FTA-20261201-124059 / 1c-c; the proposed special integration-test exemption is not selected. |
| FTA-20261203-005052 | Accepted | 2026-12-03T05:50:49Z | The human stated generated code “can belong anywhere.. the rules still apply.” Classify it by its actual directory, exactly like ordinary code; repository-root `pkg/` remains global. | Resolves generated-code placement in FTA-20261201-124059 / 1c-d. Does not grant any generated-code bypass or independently approve a new alias policy. |

## Accepted repository-root invocation and discovery

**FTA-20261203-162626 — Accepted**, recorded at `2026-12-03T21:26:26Z`. Approval source: the human explicitly corrected the launch assumptions: “assume that the tool is run at the root of a repo which is typical go practice” and identified `pkg/` and `cmd/` as root-level conventions, directing use of Go package/call-graph and repository knowledge.

Normal invocation uses the working directory as the repository root and automatically discovers the relevant Go packages, command entry points and resource ownership from the ordinary layout. It must not require `--repo` or a manually enumerated `--root` forest for normal use. Repository-root `pkg/` is global; `cmd/` entry points are top-level composition roots subject to the accepted root-to-root rule. Use selected-build Go package facts and physical directory ownership to handle normal layouts, including `cmd/app` plus `internal/platform`, several commands, and a module-root library plus `cmd/app`.

The filesystem remains the ownership source of truth. Observed call/reference edges are checked against it; discovery must not promote arbitrary dependency targets to roots just to make violations legal. Any advanced overrides are optional engineering mechanisms, not a requirement for ordinary use. This records accepted intent, not a claim that automatic discovery is implemented or verified.

## Scope and consequences

- Only the repository-root `pkg/` subtree becomes global by this convention. A directory named `pkg` elsewhere does not gain that classification from its name alone. Canonical disk ownership still applies; a symlink is not a move of the definition.
- Global packages can be imported from any resource and from other global packages. FTA006 remains in force for global-package dependencies on governed implementation code; the human retained the other rules. Global packages are not top-level governed roots for the cross-root permission.
- Root-to-root permission applies to the root resource endpoints themselves. It does not permit root A → root B/child, A/child → B, or A/child → B/child.
- Root selection/discovery, workspace representation and internal DTO changes are implementation details within these constraints, not permission to classify arbitrary local paths as external. Any necessary public CLI/configuration contract remains subject to its existing open choice.
- Type aliases retain ordinary Go source/object identity and are not a mechanism for changing the original definition's ownership. This is the existing definition-based model, not a claim that the human separately approved an alias-specific exception.

## Accepted suppression-validation contract

**FTA-20261203-062912 — Accepted.** Proposed at `2026-12-03T11:29:12Z`; acceptance recorded at `2026-12-03T13:14:26Z`. The human replied: “Agreed. The format of the rule should be checked.” This accepts the error severities and identifier table and adds explicit format validation. It resolves 1c-e / design §8e under FTA-20261201-124059 without changing the proposal ID.

Preserve the implemented FTA001–FTA007 identifiers and freeze the following additional identifiers:

| ID | Condition | Severity |
|---|---|---|
| FTA008 | Unknown rule ID in an ignore directive | Error |
| FTA009 | Malformed ignore directive, including missing required explanation | Error |
| FTA010 | Unused warning suppression | Error |
| FTA011 | Attempt to suppress a non-warning/error rule | Error |

A bad ignore comment fails lint even if the architecture is otherwise valid. Warning severity for validation diagnostics was the alternative and was not selected. Only FTA007 may be suppressed; underlying FTA001–FTA006 errors must remain present and failing independently of directive diagnostics. FTA008–FTA011 are errors and cannot themselves be suppressed.

Validate the complete line-comment directive syntax `//familytree:ignore FTA007 -- <non-empty explanation>` and its rule token. The canonical ID shape is uppercase `FTA` followed by exactly three ASCII decimal digits. `FTA7`/`fta007` are malformed (FTA009); `FTA999` has valid shape but is unknown (FTA008). A valid-shaped known non-warning ID such as FTA001 is unsuppressible (FTA011), not unknown. A missing separator/rule/explanation is malformed (FTA009); a valid warning suppression that suppresses no matching warning is unused (FTA010). Syntax validation precedes registry lookup; do not silently repair malformed IDs or apply any invalid directive. Association remains declaration-local and warning-specific. Whitespace/token parsing may follow normal Go line-comment conventions without treating cosmetic spacing as an architectural exception.

This records accepted intent and format requirements, not a claim of implemented or verified parser/filter behavior.

## Open CLI and output contract proposal

**FTA-20261203-092716 — Refined**, originally proposed at `2026-12-03T14:27:16Z`, refined by accepted FTA-20261203-162626. The original mandatory root-selection/automatic repository-search recommendation was rejected by the human's correction. The remaining output/exit/schema details below remain recommendations, not claimed human agreements.

- Keep the existing binary name `gofamilytreearchlint`; provide `lint` and `graph` subcommands. No rewrite/move commands or hard-rule filtering flags.
- **Superseded recommendation:** mandatory `--root` selection and a `--repo` discovery/search mechanism. **Accepted replacement:** normal execution at the repository root, with automatic Go-layout/resource/entry-point discovery; no manual forest or repository flags required. Preserve the global `pkg/` boundary at that working-directory root.
- Support build tags and test selection; include tests by default so their production boundaries are checked. Preserve the selected-build/platform analysis limits.
- `lint` defaults to actionable text with `--format json` for automation. `graph` emits JSON. Diagnostic output retains rule/severity, exact position, source/target IDs and owners, dependency kind, tree path, reason, fix and the existing interface/binding evidence.
- Use a documented `schemaVersion: 1` envelope with lower-camel-case keys. Lint JSON contains `diagnostics` and `limitations`; graph JSON contains `graph` (resources, symbols, typed edges, resource-edge evidence and limitations) plus `diagnostics`. Never serialize AST/go/types handles. Additional optional evidence fields may be additive; required fields and meanings remain stable.
- Exit 0 for successful analysis with no errors (warnings alone succeed), 1 for architectural or suppression-validation errors, and 2 for usage/load/analysis/write failures. For successfully analyzed but architecturally invalid source, graph still writes the observed graph and diagnostics, returning 1; an operationally failed analysis must not emit a falsely complete success graph. Data goes to stdout and usage/operational failures to stderr.

Repository-root invocation and automatic layout discovery are now accepted, replacing the mandatory-configuration proposal. The other entries document recommendations; do not mark them Agreed merely because discovery was corrected. Use the existing execution authority for routine Go CLI implementation choices within accepted scope, and escalate only an actual material unresolved contract change—not ordinary flag/library choices.

## Accepted constructed-example alternative

**FTA-20261204-225544 — Accepted**, recorded at `2026-12-05T03:55:44Z`. Approval source: after requesting representative `cmd/`, `internal/` and `pkg/` complexity, the human explicitly authorized creating an example codebase or using an Internet program that breaks all the rules.

A deliberately constructed, clearly labelled example is now an accepted alternative to the previously required agreed real-project pilot in S09-AC4. Implement the constructed option: a realistic Go application layout with command composition, nested internal resource trees, sibling boundaries and global pkg usage; demonstrate each FTA001–FTA007 rule and the accepted FTA008–FTA011 suppression validations with real analyzer/binary evidence. Include legal controls/corrected structure to show that fixes preserve the hierarchy instead of merely relocating everything. Keep Go source valid and avoid import cycles or compiler errors being mistaken for architecture findings. Assert exact diagnostics and relevant positions/ownership/path evidence, not just nonzero exits. Label the example synthetic; do not claim a real-world pilot was performed.

This refines S09-AC4 under the same immutable criterion/Story/Sub-task IDs. It supersedes the requirement to obtain a separate real-project selection before that criterion can complete. It does not approve timber-git, hey, unrelated application refactors, new rule exceptions or changes to the other conformance/CI outcomes. Existing ongoing CI work remains in scope; update frozen workflow scope only through a safe explicit replan.

## Real-project pilot selection (historical)

For S09-AC4, the human explicitly **rejected `timber-git`**: its architecture is incompatible and would require too many changes. Do not use it, propose it again without new evidence, or refactor it merely to manufacture a passing pilot. Find a small functional Go program whose existing architecture is compatible and validate its suitability before requesting agreement. A synthetic fixture or mostly stubbed application is not an adequate substitute. At the time, pilot selection remained unresolved. FTA-20261204-225544 now permits the constructed-example alternative; unrelated CI/conformance delivery continues.

Initial read-only screening also found that local `go-zoom-downloader` is largely stubbed and has mismatched module/import paths, while `tailscale-wake-on-lan` routes other-root calls through a command descendant. Neither is selected or claimed verified by this source inspection.

## Proposal history and remaining open choices

`FTA-20261201-124059` remains the immutable Story decomposition proposal identity. Its shared open-choice references are refined by the accepted IDs above; the historical proposed fail-closed allowlist is **Superseded**, not accepted. The earlier one-root-only recommendation was not selected: multiple top-level roots may communicate as described above. Preserve earlier engine snapshots as historical input; use these decisions and the updated design for subsequent work.

Suppression identifier/severity freezing (1c-e / design §8e) is resolved by FTA-20261203-062912 above. Public CLI/output contracts (1c-f) and the missing linked architecture document remain distinct unresolved items; no acceptance of them is inferred.

These records document accepted intent. They do not establish that Story 4 or later enforcement has been implemented, independently reviewed or accepted.
