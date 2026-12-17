# Changelog

All notable changes follow Keep a Changelog and Semantic Versioning.

## Unreleased

### Changed

- Run CI with this repository's own `scripts/check.sh` and standard tools
  pinned in `tools/go.mod`: `go vet`, race-enabled tests, glippy, govulncheck,
  gosec, gitleaks and apidiff, plus the leak, corpus, BoxPacker,
  dependency-review and documentation checks, the 32-bit allocation job and
  a fuzz job using `verification/fuzz-budgets.tsv`. The repository no longer
  depends on go-library-tools; `.golib.yaml`, `modules.json`, `packages.json`,
  the Makefiles, the coverage exception and its checker, the cspell setup,
  the API text baselines and the `.verification` evidence are removed.
- Certify interrupted heuristic plans on the caller's context without its
  cancellation instead of a new background context, and list every
  `reflect.Kind` and termination reason explicitly, for the Golib lint floor.
  Plans and errors are unchanged.

## 2.0.4 - 2026-11-26

### Changed

- Require `github.com/faustbrian/go-math` v1.2.0 (from v1.1.3). The module's
  own source and public API are unchanged.

## 2.0.3 - 2026-10-22

### Changed

- Publish the current source and documentation with a fresh immutable tag.
- Build with Go 1.27.3 to address GO-2026-6809 in `crypto/x509`.
  Consumers should use Go 1.27.3 or newer.
- Publish independently versioned modules from the same source snapshot:
  - `objective/gomoney/v2.1.0`.
  - `objective/money/v3.1.0`.

## [Unreleased]

## [2.0.2] - 2026-10-13

This entry records the prepared root patch, not tag publication. Adopt v2.0.2
only after its public tag and module artifacts are available. The existing
money adapters retain their independently published versions.

### Changed

- Clarify physical-item ownership exceptions, plan admission versus verification,
  search/callback bounds and exact objective adapter contracts without changing
  runtime behavior or persisted formats.

### Fixed

- Avoid unused canonical serialization during native component-only scoring
  while retaining checked metric values, public full scores and canonical ties.
  The tiny Exact regression budget reflects complete admitted lattice work;
  historical benchmark evidence retains its original identities.
- Preserve objective/constraint error origin through all Exact scoring and
  verification phases. Budget/proof-shaped callback errors remain fatal errors;
  actual operation cancellation stops verification replay and retains safe state.
- Make Exact's proof search complete for origin-sensitive predicates/objectives
  and non-contact physical placements, including native canonical-origin ties,
  without treating grid or work admission failure as infeasibility. Check newly introduced fragile-support edges across
  the complete placement graph. Preserve representable alternatives but withhold
  optimality when another legal configuration has refused aggregate totals.
- Enumerate finite-stock container counts beyond the number of items when
  predicates or objectives can require unused instances. Apply empty-bin removal
  bounds only for strictly improving native primary metrics without callbacks.
  Unlimited opaque or empty-bin-rewarding objectives now return honest resource
  interruption with retained feasible state instead of a false completed proof;
  supply finite stock when a conclusive custom-objective optimum is required.

- Correct installation and adapter guidance while distinguishing Money v1 and
  v2 inputs and preserving supported legacy packing types. Published canonical
  money v3.0.1 and facade v2.0.2 still require an explicit root v2.0.2 selection
  after root publication to adopt the corrected Exact behavior.

### Source accountability

Frozen source range: `v2.0.1` (`2ac044ebf0fc7a04b0ff7dd9eafbf72d5187a576`)
through `4166acb5415fe3760fd50c34552bef8ab4038f72`. The current scoring and
release-alignment change is outside this range; each of its 16 non-merge source
commits is accounted for exactly once below. Already-published adapter metadata is included
as source history, not as another adapter publication.

- Exact proof domains, representable alternatives and callback ownership:
  [6144e02002](https://github.com/faustbrian/go-knapsack/commit/6144e02002110967aa117c3356e27ae9e555e2a5).
- Published adapter adoption and independent adapter patch metadata:
  [5876e17f37](https://github.com/faustbrian/go-knapsack/commit/5876e17f372d81ee8a4758e531d3b222bc089903), [7e89ac8007](https://github.com/faustbrian/go-knapsack/commit/7e89ac8007bbb84e4c82603979a334a06779ce2a).
- Packing ownership/contracts and standalone adoption documentation:
  [b540033935](https://github.com/faustbrian/go-knapsack/commit/b54003393563352a24179a87d58c20ec74066ea6), [9a85ddff3e](https://github.com/faustbrian/go-knapsack/commit/9a85ddff3e62072a87abed7c69b4aa669934e25e).
- Bounded verification, historical workflow evidence, selected assurance and pinned source-documentation tooling:
  [6f352e2bae](https://github.com/faustbrian/go-knapsack/commit/6f352e2bae591af5bb3100aef185a42197a0f603), [cdc0e3ba7b](https://github.com/faustbrian/go-knapsack/commit/cdc0e3ba7b131752d879d7ab8632944a45af119d), [a1d00bf534](https://github.com/faustbrian/go-knapsack/commit/a1d00bf534f5cfd48e2210c1118619c33925fa86), [cca3bd0b37](https://github.com/faustbrian/go-knapsack/commit/cca3bd0b375b2d1d5769b460c77c141515d85781), [ea073df08b](https://github.com/faustbrian/go-knapsack/commit/ea073df08b316f1ce1810af8e6dbfa021eea3afd).
- Repository development policy:
  [551402806d](https://github.com/faustbrian/go-knapsack/commit/551402806de1e5c419d8690d2b296fd9c7e8d16a).
- npm and Composer dependency-update coverage:
  [2a9f55940f](https://github.com/faustbrian/go-knapsack/commit/2a9f55940f8a39f3534aaef4c24d2831233a82db).

- Source-bound defensive coverage, retained cancellation results and exact
  interruption assertions:
  [0fad0df326](https://github.com/faustbrian/go-knapsack/commit/0fad0df326351ec6929dca2a969fecdb2657e5d0), [9ff50f0618](https://github.com/faustbrian/go-knapsack/commit/9ff50f06188e57903957406ea7aa5acc4009d7aa), [4166acb541](https://github.com/faustbrian/go-knapsack/commit/4166acb5415fe3760fd50c34552bef8ab4038f72).
- Root patch release metadata (not another adapter release):
  [68ce072943](https://github.com/faustbrian/go-knapsack/commit/68ce072943edb33748727e9f2a6f314a26656926).

## [2.0.1] - 2026-10-09

### Fixed

- Refuse unrepresentable selected-plan volume and weight totals with
  `ErrOverflow` before scoring or publishing a complete, infeasible or
  interrupted result. Overflow returns no plan instead of wrapped statistics.

- Apply supported-weight limits to proportional transitive loads rather than
  charging the full item weight to every supporter. Both packing strategies
  now admit valid shared-support placements while retaining fragile-top,
  support-area, load-bearing and stack-depth constraints.

- Enforce the documented per-item orientation cap during physical request
  construction, matching normalized request admission. Exact limits remain
  inclusive; over-limit requests return `ErrInvalidItem` without partial input.

- Keep recovered callback values, JSON field/key/version details, and verifier
  findings out of default rejection errors. Stable error categories and
  cancellation remain available; explicit decoder cause inspection and
  verifier findings remain application-owned diagnostics.

### Changed

- Adopt Math v1.1.3 and Measurement v2.0.2 in the root and reference
  integration modules while preserving exact integer-lattice conversion,
  physical quantities, solver accounting, and canonical request and plan
  representations. The independently versioned `objective/gomoney/v2`
  compatibility facade retains Money v1; `objective/money/v3` uses Money v2.

## [2.0.0] - 2026-09-27

This entry describes the root v2.0.0 release source; its date does not establish
publication. Adoption requires the public root tag and module artifacts.
Independently versioned objective modules retain their own release histories.

### Added

- Add the independently releasable `objective/money` module as the canonical
  target-oriented exact-money objective while retaining the released
  `objective/gomoney` path for compatibility.

### Deprecated

- Mark `objective/gomoney` as the compatibility facade for the canonical
  `objective/money` module. Existing v1 consumers remain supported; new code
  should use the successor. Removal requires the full interval and evidence in
  the compatibility policy and an authorized next-major release.

### Changed

- Move the root module and its packages to `go-knapsack/v2` and require
  `go-measurement/v2` exact quantities. Physical input and result APIs now use
  measurement v2 types; callers must update both imports together. Canonical
  request and plan schema v1 and integer-lattice packing semantics are retained.

- Keep benchmark thresholds, fuzz budgets, mutation classifications,
  dependency review, corpus provenance, and aggregate evidence under the
  repository's verification tree so the reserved specification path cannot
  imply external specification ownership.

- Adopt the `go-library-tools` v1.4.0 schema-v2 cohesion contract and local
  `make cohesion` gate for both releasable modules without changing public API
  or runtime behavior.
- Pin reusable CI to the final immutable W14 workflow and enforce cohesion
  metadata in the required repository contract.

- Delegate repository verification and release rehearsal to the immutable
  shared `go-library-tools` contract while retaining Knapsack-specific fuzz,
  interoperability, concurrency, corpus, dependency-license, and benchmark
  policies.
- Rebind existing benchmark measurements to source-only fingerprints after
  removing an unrelated copied tooling file from their former input set; the
  recorded measurements and execution metadata are unchanged.
- Keep the reusable CI tooling checkout outside benchmark input fingerprints.
- Validate released dependencies outside the multi-module workspace and retain
  their reviewed licenses in the standalone repository.

### Fixed

- Exercise request canonicalization, optional physical limits, defensive
  copies, non-overlapping support, objective callback ownership, and verifier
  error propagation directly so per-package coverage remains exact.
- Validate evidence freshness in the unmutated integration baseline without
  letting intentional Gremlins source changes invalidate later package runs.
- Resolve current-source rehearsal archives through task-owned module files so
  immutable public checksums remain valid during nested-module and CodeQL runs.
- Resolve owned current-source archives through task-owned mutation sums rather
  than conflicting with immutable public release checksums.
- Keep the nested comparison adapter compatible with the strict Go 1.26
  modernization lint policy when reporting subprocess failures.
- Reconcile root and nested-module checksums with the canonical `v1.0.0`
  archives after the standalone repository reset.
- Resolve owned modules from their canonical releases in CI instead of the
  retired pre-release bootstrap proxy.
- Revalidate native and RSS benchmark fingerprints after checksum-only input
  changes and refresh the BoxPacker process comparison on Linux.

### Documentation

- Add the canonical root installation command, state stable-v1 maturity, and
  link the support policy from the package entry point.

- Correct the Apache-2.0 badge and Go 1.26.6 release guidance, and add the
  internal reference-integration entry point.
- Publish family, selection, ownership, lifecycle, support, and delivery
  metadata and link the public README to the immutable v1.4.0 ecosystem
  guidance.

- Replace archived monorepo links and completed execution artifacts with a
  standalone, human-oriented documentation structure.
- Correct release and reproducibility guidance for the standalone repository.

## [1.0.0] - 2026-08-25

### Changed

- Refresh the machine-readable evidence manifest after the standalone source
  inventory changed.

- Bind workflow, advisory-analysis, fuzz, and release evidence to the
  standalone repository contract instead of former monorepo paths.
- Run benchmark evidence and comparison adapters without a former monorepo
  workspace or package-directory assumption.

- Exclude intentional nested modules from root local-proxy archives so local,
  bootstrap, CI, and public module checksums describe the same source
  boundary.

- Track the pinned documentation-tool lockfile so clean CI checkouts install
  the exact validated cspell dependency.

- Reconcile standalone dependency checksums against deterministic current
  module archives so CI, local verification, and release consumers resolve
  identical content.

- Harden standalone documentation validation with deterministic spelling and
  link checks, package-specific documentation gates, and repository-local
  contributor guidance.

### Documentation

- Link the package README to package-owned documentation.

### Changed

- Publish the module from its standalone `github.com/faustbrian/go-knapsack` identity while preserving its documented API and behavior.
- Refresh local `v0.0.0` checksums and aggregate evidence after the Math and
  Measurement release archives changed; runtime behavior and public APIs are
  unchanged.
- Refresh native, peak-RSS, and BoxPacker comparison evidence with Go 1.26.6
  after benchmark inputs changed.
- Refreshed native, peak-RSS, and BoxPacker comparison evidence against the
  current implementation and expanded the fuzz manifest for cost objectives.

### Fixed

- Include adapter subprocess diagnostics when nested interoperability checks
  fail.
- Validate committed platform-specific benchmark evidence against its recorded
  environment instead of the machine running repository checks.
- Resolve the internal comparison harness against the current monorepo checkout
  instead of an unpublished Knapsack archive.

### Compatibility

- Added a pinned module export baseline so incompatible public API changes
  fail the canonical repository gate.

### Changed

- Refresh native, peak-RSS, and BoxPacker benchmark evidence after the final
  dependency and verification-input changes.
- Delegate the root and nested-module mutation checks to the canonical
  exact-100 repository runner; historical classifications no longer waive
  uncovered mutants.
- Refresh benchmark and clean-consumer evidence after owned dependency changes,
  recording the planned stable `v1.0.0` dependency versions.
- Require owned sibling modules at local `v0.0.0`; clean external consumers
  pin each module to an exact main pseudo-version.

- Refresh aggregate release evidence after pinning the Go Money objective's
  resolvable owned-module revisions.
- Restrict evidence discovery to tracked and non-ignored source inputs so
  ignored local dependency trees cannot change clean-clone evidence.
- Enforce the nested Go Money objective fuzzer through the canonical fuzz
  budget instead of merely inventorying it as test source.
- Refresh owned-module checksums against the final consolidated archives.
- Refreshed native, RSS, and BoxPacker benchmark evidence against the final
  module selection and checksum metadata.
- Prevented the BoxPacker evidence fingerprint from recursively hashing its own
  parent-module archive while retaining all independent dependency checksums.
- Prevented aggregate evidence from recursively hashing its own parent-module
  archive while retaining nested adapter sources, tests, and other checksums.
- Track the BoxPacker interoperability lock file and refresh benchmark evidence
  under its actual collection date for reproducible fresh-clone comparisons.
- Validate the advisory NilAway gate through the canonical repository gate
  manifest after removal of the duplicated hard-coded module gate list.
- Normalized standalone module metadata against the canonical owned dependency
  graph, including complete checksums for clean consumer resolution.
- Benchmark evidence freshness now follows complete content fingerprints;
  execution revisions remain traceability metadata and history-only changes no
  longer force expensive benchmark reruns.

### Added

- Exact measurement-lattice domain model and checked cuboid geometry.
- Independent plan verifier and deterministic heuristic packing.
- Bounded exhaustive oracle for fixed and variable containers.
- Strict versioned plan encoding and immutable custom constraints.
- Exact and heuristic solver profiles with explicit proof, infeasibility,
  cancellation, and budget-exhaustion statuses.
- Physical constraints for orientation, stability, support area, transitive
  load, fragility, stack limits, grouping, incompatibility, eligibility,
  reserved regions, stock, and gross weight.
- Independent voxel and exhaustive tiny-grid oracles covering geometry,
  feasibility, optimality, transformations, and exact-solver pruning.
- Native fuzz targets, permanent seed corpora, complete mutation execution,
  race and cancellation leak checks, and meaningful 100% production statement
  coverage.
- Pinned D-Wave, BoxPacker, gopackx, and bp3d differential evidence with
  independent placement verification and license provenance.
- Reproducible benchmarks for exact, ordinary, orientation-heavy,
  weight-limited, stability, stock, impossible, fragmented, cancellation, and
  large bounded workloads, including latency, allocations, quality, search
  work, and peak RSS budgets.
- Fair fresh-process PHP/Go BoxPacker evidence covering startup, solve,
  serialization, peak RSS, output quality, and forced-deadline behavior.
- Machine-readable API, capability, invariant, solver, fuzz, mutation,
  benchmark, resource-limit, supply-chain, and limitation evidence with stale
  artifact detection.
- Hashed v1 request and plan compatibility fixtures with canonical re-encoding
  and independent persisted-plan verification.
- Exact inclusive X/Y/Z center-of-gravity bounds using overflow-safe content
  mass moments, independently enforced by solvers and the verifier.
- Pinned static-analysis, vulnerability, secret-scanning, SBOM,
  reproducibility, dependency-license, corpus, documentation, and release
  gates.

### Changed

- Consolidated workflow, release-event, NilAway, and action-pin evidence onto
  the authoritative root CI contract and regenerated native, RSS, and
  BoxPacker benchmark evidence for the canonical monorepo source revision.
- Removed the pre-v1 inactive `Limits.MaxRetainedResults` and
  `Limits.Parallelism` fields. No released solver implements retained-result
  pools or parallel solving, so exposing those fields falsely implied
  enforceable behavior. `Limits.MaxImprovementRounds` and
  `Work.ImprovementRounds` now bound and report actual complete heuristic
  repacking passes.
- Canonical request and plan decoding now rejects unknown versions and fields,
  duplicate keys, trailing data, invalid UTF-8, non-canonical exact values,
  oversized input, and resource-limit violations.
- Fuzz gates now use reviewed per-target execution counts with larger CI and
  release multipliers instead of nondeterministic wall-clock termination.
- CI and release workflows now pin external actions by commit and run
  fail-closed syntax and dependency-reference checks.
- NilAway now preserves its analyzer status in a dedicated warning-only CI job
  instead of hiding failures inside the ordinary Make gate.
- Workspace release certification now accepts licensed local sibling modules
  while a separate publication gate rejects placeholder versions and local
  replacements. Trusted in-process callbacks are explicitly outside the
  untrusted-code boundary.
- Stability benchmarks now exercise exact three-axis center-of-gravity bounds,
  and tracked native benchmark evidence records its source, semantics, reviewed
  thresholds, and successful gate status.
- `constraint.NewPlacementView` now returns an error and rejects callback state
  above fixed placement or memory bounds before cloning. This is an intentional
  pre-v1 API correction for an otherwise unbounded public entry point.
- Solver and verifier options now reject more than 32 placement callbacks, and
  monetary cost objectives default to 1,000 entries with 1,024-byte type IDs.
  Larger trusted cost maps can select explicit limits with `NewWithLimits`.
- Monetary cost objectives now have explicit boundary proof for mixed
  currencies, cancellation, absent prices, empty plans, and bounded sum
  overflow.

### Fixed

- Corrected support-area verification to union overlapping supporter
  footprints without double-counting.
- Withheld callback-dependent partial plans when cancellation prevents safe
  objective replay, while retaining independently verified built-in results.
- Added a bounded global heuristic repacking pass that can improve greedy
  multi-container results without losing or duplicating items.
- Avoided allocation after pre-cancelled requests and preserved prompt return
  across generation, verification, exact search, and improvement.
- Stabilized source archives by pinning the module-changing commit so unrelated
  concurrent monorepo commits cannot alter archive timestamps.
- Prevented custom placement constraints from mutating container
  center-of-gravity bounds through an aliased immutable view.
- Replaced nil-context panics in solver and objective entry points with the
  stable `knapsack.ErrInvalidOptions` category.

[2.0.0]: https://github.com/faustbrian/go-knapsack/compare/v1.0.0...v2.0.0
[1.0.0]: https://github.com/faustbrian/go-knapsack/releases/tag/v1.0.0
