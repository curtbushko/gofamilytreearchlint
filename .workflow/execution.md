# FTA authorized delivery

The human owner supplied Epic key `FTA` and instructed: “Use the go-team skill to work on stories. Launch a director per story as you work through them as dependencies allow.” This authorizes delivery of the nine existing Stories and routine Sub-task preparation/publication, source commits, local Story worktrees, independent reviews and integration. It does not approve unresolved material public/security contracts, pushes, deployment or host activation.

Use the installed workflow engine with `--rex` on `gamingrig`, model `openai-codex/gpt-6.1-sol`. Runtime owns Director placement; each Director owns only its Story. Each Story has one working checkout shared serially by its builders/reviewers. Keep canonical engine state under this project's `.workflow/`, outside committed source. No headless fallback, automatic uncertain-writer takeover or duplicate launch.

Story YAML keys and criterion IDs remain stable. Their earlier draft/pending-scope prose records the planning state before this authorization; this record supplies execution authority without treating unresolved choices as accepted. Independent review and scenario acceptance still determine completion.

## Accepted policy corrections

The human explicitly resolved the Story 4 policy blocker: repository-root `pkg/` is global without an allowlist; top-level governed roots may call other top-level roots with all descendant restrictions retained; tests follow production boundaries; generated code can live anywhere and follows ordinary ownership rules. See `docs/decision-register.md` (FTA-20261203-005049 through FTA-20261203-005052) and the updated design. These replace conflicting older proposal text, not the remaining diagnostic/CLI public-contract questions. Alias source identity follows the existing definition-based model; no separate alias exception was approved.

## Accepted warning-suppression validation

The human accepted FTA-20261203-062912 and explicitly requires rule-format checking. FTA008 unknown ID, FTA009 malformed directive/ID or missing explanation, FTA010 unused warning suppression, and FTA011 attempted suppression of a known error rule all have Error severity and are unsuppressible. Validate uppercase `FTA` plus exactly three ASCII digits and the full declaration-local `//familytree:ignore FTA007 -- <non-empty explanation>` structure. Preserve FTA001–FTA007 and every underlying hard-rule failure. This resolves 1c-e; public CLI/output contracts remain separate. See the decision register for approval evidence and precedence.

## Accepted repository-root operation

The human corrected the CLI assumptions in FTA-20261203-162626: run from the repository root, with root `pkg/` and `cmd/` conventions and automatic Go package/layout/resource discovery. No mandatory root/repository flags or architecture manifest for normal use. Cover conventional cmd/app plus internal/platform, multiple commands and a module-root library with cmd/app; do not redefine arbitrary callees as roots to legalize bad edges. This supersedes the earlier mandatory-directory-configuration proposal. Other command/output mechanics remain routine implementation choices under the existing design, not claimed human agreements; only material departures require escalation.

## Stage verification boundaries

Story 04 delivers ownership/classification and exact resource relations. Its initial policy-corrected wording accidentally demanded rule verdicts from the later dependency/interface stages; independent scenario acceptance correctly left those claims unverified. The refined S04 criteria require actual ownership evidence (including relocation into pkg, unused children and generated service interfaces), while S05-AC2/4 and S06-AC4 retain the full real-checker enforcement scenarios. Stable criterion IDs and prior engine snapshots are preserved. This is delivery decomposition, not a policy change, test waiver or assertion that unavailable rule engines pass.

## Execution preparation

- Publish the Epic, nine Stories and fourteen embedded Sub-task proposals as work items, including actual producer/consumer Sub-task links. These records use the supplied `FTA` parent and existing keys.
- Bind real root Task gates. The first builder may add the missing `fmt-check` and `test:integration` targets needed by all Go builders; this small prerequisite is serialized before ST-BIRCH's broader Taskfile work. These targets must perform actual format/integration verification, not placeholders. Preserve ordinary lint checks.
- ST-ALDER may maintain module declarations/import identity only as required to compile its skeleton; ST-BIRCH owns the final module identity and associated mechanical import updates. No speculative package classification or CLI policy is accepted by this allowance.
- Use existing project Go tooling without entering a shell hook that pulls or overwrites lint configuration. Ignored lint configuration may be copied unchanged into clean Story checkouts when required by existing Task commands.
- Give concurrent Runtime processes separate short, owner-only temporary roots (for example `/tmp/fta02.XXXXXX`). Rex uses Unix socket paths beneath TMPDIR; long project-worktree temporary paths can exceed the OS socket-path limit. Verify a failed execution has stopped before an explicit `--rex` resume; do not retry an uncertain writer.
- Use a clean Story branch/worktree. Do not change another Story's checkout while its actors own it. Advance subsequent Story checkouts only from reviewed delivered prerequisite source; final shared-source integration remains source-bound and preserves reviewed commits.
- Ask only for genuine material blockers. Keep approved work moving where existing authority permits. Open policy and public contract choices remain those recorded in the Story descriptions and design §8.
