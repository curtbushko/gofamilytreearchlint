# FTA decision register

This register records human decisions separately from source implementation and workflow acceptance. IDs below were assigned when recording this exchange, not backdated to the original design. Machine timestamps use UTC.

## Accepted policy decisions

| ID | State | Recorded at (UTC) | Decision and approval source | Relationship |
|---|---|---|---|---|
| FTA-20261203-005049 | Accepted | 2026-12-03T05:50:49Z | The human stated: “anything in /root/pkg is a pkg that can be imported anywhere. Moving code into pkg makes it global.” `/root` is interpreted as the analyzed repository root: its `pkg/` subtree is global without an allowlist. | Supersedes the design §2/§8a requirement that `pkg/` is not automatically independent and the proposed allowlist alternative under FTA-20261201-124059 / 1c-a. |
| FTA-20261203-005050 | Accepted | 2026-12-03T05:50:49Z | The human stated: “top level roots can call other roots but all the other rules apply.” Top-level governed roots may directly reference other top-level roots; descendants do not gain cross-branch access, and callers may not skip into another root's descendants. | Refines FTA-20261201-124059 / 1c-b and the default cross-branch rule at root boundaries. Does not create descendant or entry-point blanket exemptions. |
| FTA-20261203-005051 | Accepted | 2026-12-03T05:50:49Z | The human answered “No” to API tests importing Server. Test source follows the same architectural boundaries as production source. | Resolves FTA-20261201-124059 / 1c-c; the proposed special integration-test exemption is not selected. |
| FTA-20261203-005052 | Accepted | 2026-12-03T05:50:49Z | The human stated generated code “can belong anywhere.. the rules still apply.” Classify it by its actual directory, exactly like ordinary code; repository-root `pkg/` remains global. | Resolves generated-code placement in FTA-20261201-124059 / 1c-d. Does not grant any generated-code bypass or independently approve a new alias policy. |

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

## Proposal history and remaining open choices

`FTA-20261201-124059` remains the immutable Story decomposition proposal identity. Its shared open-choice references are refined by the accepted IDs above; the historical proposed fail-closed allowlist is **Superseded**, not accepted. The earlier one-root-only recommendation was not selected: multiple top-level roots may communicate as described above. Preserve earlier engine snapshots as historical input; use these decisions and the updated design for subsequent work.

Suppression identifier/severity freezing (1c-e / design §8e) is resolved by FTA-20261203-062912 above. Public CLI/output contracts (1c-f) and the missing linked architecture document remain distinct unresolved items; no acceptance of them is inferred.

These records document accepted intent. They do not establish that Story 4 or later enforcement has been implemented, independently reviewed or accepted.
