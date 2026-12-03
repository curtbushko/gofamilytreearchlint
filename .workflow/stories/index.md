# Family Tree linter — Story definitions

**Epic parent:** `FTA`, as supplied by the human owner.
**Proposal:** `FTA-20261201-124059`; delivery is authorized by [the human execution instruction](../execution.md). Unresolved material design choices remain open.
**Design:** [Family Tree linter](../../docs/family-tree-linter-design.md).

Each YAML file is a source Story definition. Published workflow records own current execution state and acceptance evidence; this index is navigation only.

| File | Outcome |
|---|---|
| [FTA-STORY-01.yaml](FTA-STORY-01.yaml) | Navigable FTA skeleton: file tree, concrete Go types, interfaces and honest stubs |
| [FTA-STORY-02.yaml](FTA-STORY-02.yaml) | Stubbed E2E harness with positive/negative fixture scenarios |
| [FTA-STORY-03.yaml](FTA-STORY-03.yaml) | Build-aware loading and resolved source facts |
| [FTA-STORY-04.yaml](FTA-STORY-04.yaml) | Disk ownership and trust classification |
| [FTA-STORY-05.yaml](FTA-STORY-05.yaml) | Observed graph and dependency hard rules |
| [FTA-STORY-06.yaml](FTA-STORY-06.yaml) | Structural interface locality, explicit bindings and duplicate-name warnings |
| [FTA-STORY-07.yaml](FTA-STORY-07.yaml) | Declaration-local warning suppression without hard-rule bypass |
| [FTA-STORY-08.yaml](FTA-STORY-08.yaml) | Actionable diagnostics, graph export and real CLI |
| [FTA-STORY-09.yaml](FTA-STORY-09.yaml) | Self-hosted CI conformance and real-project pilot |

Each Story contains structured acceptance criteria and its own context, requirement/evidence mapping, bounded Sub-task proposals, TDD, reviewers, input/output contracts, ownership constraints, dependency rationale and open questions. The original Sub-task proposals remain in descriptions; their executable definitions are under [../subtasks/](../subtasks/) with stable keys and dependency links.

Presentation order does not imply a serial chain. The actual proposed producer/consumer edges are recorded inside the affected Stories. Loading and fixture infrastructure can proceed independently after their seams exist; diagnostic rendering can use literal domain inputs while analysis develops; duplicate-name warnings need not wait for structural satisfaction checks. Shared-file writers must be serialized.

The human resolved global repository-root `pkg/` scope, root-to-root permissions, strict test boundaries and ordinary generated-code ownership in [the decision register](../../docs/decision-register.md). Those decisions supersede the original allowlist proposal. Suppression IDs/severities and explicit format validation are also accepted under FTA-20261203-062912. Normal repository-root operation and automatic Go layout discovery are accepted under FTA-20261203-162626; mandatory root/repository configuration was rejected. Implement ordinary CLI/output mechanics within the design rather than requesting approval of low-level choices. The missing linked architecture document remains an explicit source limitation, not a source of invented requirements.

Local structural checks parsed all nine files as single YAML objects and checked schema fields, Epic parent `FTA`, unique Story/criterion IDs, preserved criteria, link targets, and proposed Sub-task dependency references/acyclicity. These planning checks are not independent implementation review or engine publication validation. Publication and supervised Rex execution are separately authorized by [execution.md](../execution.md); use the workflow engine, not this index, to inspect current progress and acceptance.
