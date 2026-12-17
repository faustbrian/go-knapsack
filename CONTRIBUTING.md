# Contributing

## Before Editing

1. Read [`AGENTS.md`](AGENTS.md) and the affected package's docs.
2. Run `GOWORK=off go test ./...` or the affected package's narrower tests.
3. Identify dependants among this repository's modules (`.`, `integration/references`, `objective/gomoney`, `objective/money`).
4. Preserve unrelated work and generated/corpus provenance.

## Changes

Keep commits focused and conventional. Update every affected changelog with
the behavior and migration impact. Public API changes require compatibility
evidence and documentation. Specification behavior requires a decision record,
fixture coverage, and interoperability evidence.

New direct dependencies and dependency updates must follow the
[dependency governance policy](AGENTS.md#dependencies-and-supply-chain). Package-local
update bots are forbidden; the root policy owns every module and action update.

Specification-backed changes must follow the
[specification governance contract](AGENTS.md#design), update
the affected stable decision entries, and complete the Specification Decisions
section of the pull request template. An unresolved interpretation or stale
source pin is release-blocking; peer behavior cannot silently select policy.

Mutation testing is optional and local, not a required PR status.
Confirmed behavioral or security defects still require a focused regression
and repair; retain reviewed narrow equivalent/invalid-mutant dispositions.

Do not add machine-specific paths, bypass flags, or aggregate quality metrics
that hide a failing package.

## Verification

Standalone `GOWORK=off go test ./...` runs the root module's deterministic tests,
fuzz seeds and saved corpus regressions without sibling repositories or
ecosystem ledgers. The checked-in workspace contains only owned nested modules;
it is optional for an isolated root change. To check an affected nested module,
run `GOWORK=off go test ./...` from its directory. Every declared module has no
required services, build tags or test tags.

`scripts/check.sh` runs the same checks as CI: `go vet`, `go test -race` (the
root and objective modules; `integration/references` runs without `-race`),
the glippy lint configured in `.glippy.toml`, govulncheck and gosec, for every
module. Tool versions are pinned in `tools/go.mod`, so the Go toolchain is the
only prerequisite. Run one step with `scripts/check.sh test` (or `vet`, `lint`,
`vuln`, `gosec`). `API_BASE=<commit> scripts/check.sh api` fails on
incompatible API changes in the root and objective modules since that commit;
CI runs it against the pull request's base.

CI also runs the leak and cancellation tests five times with race detection
(both solvers return cancellation and retain no goroutines over 32 rounds per
solver), the corpus, BoxPacker and dependency-review checks, the
documentation checks for the root and both objective modules, the 32-bit
scalar allocation-admission job, and a fuzz job for every target (plus the
`objective/money` targets). On pull requests and pushes the fuzz job caps each
target at 10000 iterations; the weekly schedule and manual runs use the full
budgets in `verification/fuzz-budgets.tsv`. The BoxPacker check installs its pinned Composer
dependencies and requires Composer/PHP; ordinary Go tests leave that opt-in
integration disabled unless `BOXPACKER_INTEGRATION=1` is selected.

Select one target for short active fuzz exploration:

```bash
GOWORK=off GOMAXPROCS=2 go test -run '^$' -fuzz '^FuzzItemContainerValidation$' -fuzztime=2s -parallel=1 -timeout=2m .
```

Packing, cancellation, allocation, canonical encoding, objectives and public API
changes retain affected oracle, race, architecture, compatibility and direct
consumer checks. Changes reaching the money adapters or reference harness must
check those owned modules; their public dependency contracts stay independent.
Preserve reviewed fixtures and exact fuzz/scenario budgets. See
[release policy](docs/release.md). Report unavailable, skipped and failed
boundaries honestly; a local pass is not hosted-CI, performance, optimality or
public-release proof.

glippy accepts the existing findings recorded in each module's
`.glippy-baseline.json`; new findings fail. Fix a finding, or suppress it
inline with `//glippy:ignore <rule> <reason>`. Regenerate a module's baseline
after fixing findings from its directory with:

```bash
GOWORK=off go tool -modfile="$(git rev-parse --show-toplevel)/tools/go.mod" glippy lint --config="$(git rev-parse --show-toplevel)/.glippy.toml" --generate-baseline=.glippy-baseline.json ./...
```

Secret scanning runs gitleaks with `.gitleaks.toml`. Reviewed false positives
go in `.gitleaksignore` as exact finding fingerprints.

## Adding A Module

Follow [repository structure policy](AGENTS.md#repository-structure). New modules
require an explicit purpose, ownership boundary, dependency review, full
quality gates, documentation, changelog, license, security policy and
compatibility plan.
