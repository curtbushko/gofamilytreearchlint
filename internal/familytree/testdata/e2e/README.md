# E2E scaffold (not analyzer conformance)

Run `task test:e2e` from the repository root. This target is also required by
`task test` and therefore `task check`. Unit and race runs include these tests.

`expectations.json` is the scenario registry and expected diagnostic data. It
covers every design §7 row, splitting receiver, suppression and build-tag
variants into named cases. IDs and the test-private JSON transport are provisional,
not a public machine-output/exit-status contract. Policy-dependent entries name
the open `1c-*` question and deliberately have no guessed diagnostic expectation.
Each entry names its real-analysis enforcing Story, not merely a prerequisite:
source facts are Story 03, ownership/classification 04, dependency rules 05,
interface rules 06, suppressions 07, CLI/output 08, and final conformance 09.
`TestE2EScenarioOwnership` pins these assignments against the Story acceptance
contracts. Shared-contract legality and independent-to-governed rejection need
Story 04 classification, but their enforcing rules belong to Story 05. Likewise,
`alternate-tags` includes FTA001 enforcement (05), while `default-tags` covers
source selection (03); `same-package-files` covers resource ownership (04).
These labels do not activate any pending real-analysis assertions.

## What is executable now

- `TestE2ESamePackageDiskOwners` runs real source loading and disk ownership on
  `same/one.go` and `same/two.go`. `TestE2EDiskOwnership` loads the separate
  `testdata/ownership` module with test variants and extracts actual definitions.
  It checks global root `pkg/`, nested governed `pkg`, sibling test ownership,
  generated files, and ordinary alias identity. These are ownership-stage checks,
  not dependency-rule or CLI conformance.
- `TestE2EScaffold` copies the fixture module into a fresh `t.TempDir` for each
  case, validates diagnostic position anchors against Go tokens, sends an
  independent deterministic test-only rule script through production `check`,
  encodes a test-private observation, and compares every diagnostic field plus
  hard-failure state. Warning-only output is not a hard failure. Legal scripts
  must produce no diagnostics. Expectations are not the fake's input.
- `TestE2EDeliberateFaults` rejects wrong IDs, missing diagnostics, wrong positions,
  false-clean status, wrong owners, repair paths and severity, extra diagnostics
  on legal expectations, and malformed output. Setup damage and unknown scripts
  are tested separately, including recovery without modifying tracked fixtures.
- `TestE2EFixtureBuilds` type-checks the whole corpus in isolated temporary copies
  for every tag selection recorded in the registry. Architectural negatives are
  valid Go; the upward case has no reverse parent import and therefore no cycle.
  Incidental implementations have no assignment in the default configuration;
  explicit binding lives behind the `binding` tag. `alternate` switches a legal
  child dependency to a grandchild dependency.
- `TestE2ELoadFailure` keeps deliberately invalid Go in a separate fixture module,
  not among architectural negatives.
- `TestE2EProcessSmoke` builds the real skeleton into temporary storage, executes
  it from a fixture working directory, captures both streams, and requires
  non-success, no stdout and an explicit unavailable report. It does not freeze
  the exact nonzero status or any proposed CLI flags.

All subprocesses have a one-minute context, a one-second pipe wait bound and
closed/default stdin. Go workspace discovery, proxies, checksum lookups, ambient
GOFLAGS, user Go config and automatic toolchain downloads are disabled. Modules
use only the standard library. Fixture copying rejects symlinks and special
files; all disposable files are owned and cleaned by `testing` even on failures.
Generated `.pb.go` files are dependency-free stand-ins, not protobuf compiler or
gRPC conformance evidence. No production fake selector or build exists.

## Activation work (not completed here)

`TestE2ERealAnalysisPending/<name>` visibly skips **every** case. A green scaffold
cannot satisfy real-analysis or release acceptance. Later serialized owners must
replace each corresponding skip with real `Analyze` assertions, then CLI tests
once the public contract is approved, adding their own RED/GREEN regressions.

The module is a shared source corpus with intentionally coexisting violations.
An entry's `File` identifies the relevant source example, not a promise that
analyzing the entire corpus produces only that entry's diagnostics. Activation
must select/split fixture inputs for the analyzer's accepted loading/root contract
and add all resulting diagnostics; do not filter unexpected errors to pass a case.
The scaffold's generic scripted reasons/fixes must also become rule-specific
hierarchy-first repair assertions when those rules land.

The shared-contract and independent-to-governed examples still need Story 05
fixture adaptation to the accepted global repository-root `pkg/` convention and
real dependency enforcement; they no longer await an allowlist decision.
Tests and generated files follow ordinary disk ownership under the accepted
policy in `docs/decision-register.md`. Unknown/malformed/unused suppression
output awaits `1c-e`. Public CLI/output and diagnostic contracts remain unresolved.
A real-project pilot and no-stub release gates remain FTA-STORY-09 work.
