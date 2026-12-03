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

## Proposal history and remaining open choices

`FTA-20261201-124059` remains the immutable Story decomposition proposal identity. Its shared open-choice references are refined by the accepted IDs above; the historical proposed fail-closed allowlist is **Superseded**, not accepted. The earlier one-root-only recommendation was not selected: multiple top-level roots may communicate as described above. Preserve earlier engine snapshots as historical input; use these decisions and the updated design for subsequent work.

Diagnostic identifier/severity freezing (1c-e / design §8e), public CLI/output contracts (1c-f), and the missing linked architecture document remain distinct unresolved items. Do not infer their acceptance from these four policy decisions.

These records document accepted intent. They do not establish that Story 4 or later enforcement has been implemented, independently reviewed or accepted.
