# SPARC-Horizon Security Baseline and Phase Sequencing

Horizon is the Delivery-layer HUD for authorization risk: it owns attestations, AO
decisions, forward projections, and the role lenses, while SPARC stays authoritative for
catalogs, crosswalks, pipeline translation, and the federation trust fabric.

This is the living engineering plan: the principles every phase is held to, the security
and supply-chain baseline (Phases S0–S2) that comes before product work, how the product
phases sequence behind it, the open decisions, and the application-layer control coverage
Horizon is expected to reach. Product phase content (effort, tasks, deliverables, exit
criteria) is in [`docs/roadmap.md`](../roadmap.md). Process, guardrails and gates are in
[`issue_rules.md`](issue_rules.md).

Work items are tracked on the beads board, not here: `bd prime`, `bd ready`,
`bd epic status`. The hand-maintained plan this replaces, with its status snapshot and
cross-repository issue table, is frozen in
[`archive/Implementation_plan_to_2026-12-05.md`](archive/Implementation_plan_to_2026-12-05.md).

---

## Guiding Principles

- **Security before features.** The pipeline, the evidence path, and branch
  protection land before application code. A prototype is a prototype of how we
  build, not only of what we built.
- **Green has to mean something.** Every check must be able to fail. A scanner
  that assessed nothing and a clean repository must not produce the same
  artifact — assert the count, not the exit code.
- **HDF-native.** Every scanner output converts to Heimdall Data Format and
  reaches the evidence store, including on a clean run. An absent artifact and a
  clean one must not look the same.
- **Horizon dogfoods.** It runs through the same reusable SAF pipeline it
  projects for everyone else and produces its own HDF and OSCAL package. Its own
  posture has to survive the read it performs on others.
- **Recompute from OSCAL is the audit test.** Every cell at every tier
  recomputes identically from exported OSCAL alone. State that cannot be derived
  from OSCAL fields plus the namespace props does not belong in the engine.
- **The namespace contract is additive-only within v1.** Every phase joins on
  those nine props.
- **Cross-repo work is filed, not done.** Horizon reads the estate and writes
  nothing in it. See [Cross-repository work](issue_rules.md#cross-repository-work).
- **One binary, static, no shell.** `CGO_ENABLED=0`, pure-Go SQLite, embedded
  TypeScript UI via `go:embed`, on a minimal UBI 10 root filesystem: four Red Hat packages, no shell (#108).
- **FIPS 140-3 by default.** The service and the operator CLIs are built with Go's
  FIPS 140-3 module (`GOFIPS140=v1.0.0`, the certified one, pinned once in the
  `Dockerfile`) and run in FIPS mode (#165). `fips140=only` is out: UUIDv5 is SHA-1.
- **Platform-neutral deliverables; ECS Fargate first.** Horizon ships a signed OCI
  image, signed CLI binaries (#165) and the `HORIZON_*` configuration contract, and
  runs wherever SPARC runs (AWS EC2 or ECS, Azure, on premises). The PoC's first
  deployment is ECS Fargate in AWS commercial, matching the existing SPARC deployment
  and `rs-aws-ecs-fargate-baseline`. Platform specifics live in the deployment, never
  in the code or the image, and each deployment brings its own inherited controls.
  Kubernetes is out of scope for the prototype (#168).

---

## Sequencing: why the security baseline splits in two

The obvious plan — "stand up every scanner, then turn on branch protection, then
build" — cannot be executed in that order on a repository with no application
code, and attempting it bricks the repository.

CodeQL language detection and SonarCloud analysis both key off the **default
branch**. With no Go or TypeScript on `main`, they detect nothing, so they report
nothing. A required check that never reports blocks every pull request forever,
and the block presents as "expected, waiting for status" — including the very PR
that would land the code and fix it.

So the baseline splits:

- **Phase S0 — pre-code.** Everything that can be true of a repository with no
  application code: secret scanning and its detection fixture, the PR and
  CODEOWNERS machinery, the contract linters, the evidence path, the org
  declaration, and protection covering **only the checks that demonstrably
  report**.
- **Phase S1 — with the first code.** The scanners that need a language on
  `main`: SAST, code scanning, SonarCloud, SBOM, SCA, `govulncheck`, the signed
  container. Each is added one at a time, observed reporting, and only then
  required. S1 interleaves with product phase P1, which produces the first Go
  package.
- **Phase S2 — deployment baseline.** Mostly `sparc-iac`'s work, filed as issues
  and tracked on the board.

Nothing in P2 onward starts before S1 is complete.

---

## Phase S0 — Repository and security baseline (pre-code)

Make the repository a first-class estate member before any code lands.

- **Base effort:** 2 engineer-weeks, up to 2 people
- **Depends on:** nothing
- **Target window:** 2026-09-22 to 2026-10-03 (ahead of the P0 start)

| ID | Task | Issue | Done |
|---|---|---|---|
| S0-1 | TruffleHog verified-only gate (`secret-scan.yml`) **plus** the `fixture-detection` job that scans `tests/trufflehog-fixture/` and asserts the planted synthetic key is found. Ported from `sparc-validate`/`container-build-sign` so the estate runs one scanner with one configuration | | 2026-09-19 |
| S0-2 | `secret-scan-hdf-emit.yml` as a caller of `dev-sec-ops-baseline`'s reusable `secret-scan-hdf.yml`. **A clean scan still emits** a one-control HDF recording the execution. Never runs on `pull_request` | | 2026-09-19 |
| S0-3 | `.trufflehog-exclude-paths` scoped to the fixture only | | 2026-09-19 |
| S0-4 | `CODEOWNERS` covering `docs/`, `api/`, `schemas/`, `.github/`, and (once they exist) `internal/authz/`, `internal/attest/`, `internal/decide/` | | 2026-09-19 |
| S0-5 | `.github/PULL_REQUEST_TEMPLATE.md` with the five-section shape, and `pr-checklist.yml` failing on any unchecked `- [ ]` outside `## Test plan` | | 2026-09-19 |
| S0-6 | `CONTRIBUTING.md` documenting the PR convention and pointing at `issue_rules.md` | | 2026-09-19 |
| S0-7 | Contract CI: Redocly lint on `api/openapi.yaml`, ajv compile on the namespace schema, and a check that every `props[]` example in the design docs validates against it | | 2026-09-19 |
| S0-8 | Workflow linting (`actionlint`) in CI — a schema error yields a 0-second run with no jobs and no logs, so it must be caught in the change that introduces it | | 2026-09-19 |
| S0-9 | `sonarqube-hdf-emit.yml` copied in self-contained (a public repo cannot call a private reusable), CONFIGURATION block set to `REPO_SLUG: sparc-horizon`. It verifies the project **resolves** before fetching, so it fails rather than reporting a clean empty result | [#6](https://github.com/risk-sentinel/sparc-horizon/issues/6), [#13](https://github.com/risk-sentinel/sparc-horizon/issues/13) | 2026-09-19 |
| S0-10 | `.github/dependabot.yml` for `github-actions` now; `gomod` and `npm` ecosystems added in S1 when the manifests exist | | 2026-09-19 |
| S0-11 | Evidence path proven end to end with the secrets HDF: prefix `risk-sentinel/<date\|latest>/sparc-horizon/trufflehog/`, provenance stamped, and the **landed object read back and verified** rather than trusting a green upload. No `\|\| 'sparc'` fallback — fail closed on an unset boundary | [#1](https://github.com/risk-sentinel/sparc-horizon/issues/1), [#10](https://github.com/risk-sentinel/sparc-horizon/issues/10) | 2026-09-19 |
| S0-12 | Branch protection: ruleset copied from `sparc-validate`, `strict_required_status_checks_policy: true`, signed commits, reviews required, bypass **pull request only**, enforcement **active** not evaluate. Required contexts are the seven names below, all now observed reporting | | 2026-09-19 |
| S0-13 | Delete `horizon.zip` from history-going-forward and gitignore it; it is a snapshot of the repo that goes stale on every commit *(already dropped from the working tree 2026-09-19 — confirm the ignore rule)* | | 2026-09-19 |
| S0-14 | De-duplicate `docs/hud.html` (byte-identical to `demo/hud.html`) — removed, with a CI guard against it returning | [#4](https://github.com/risk-sentinel/sparc-horizon/issues/4) | 2026-09-19 |
| S0-15 | `docs/compliance/` skeleton: `README.md`, `nist-sp800-53-rev5-mapping.md`, `oscal/cdefs/`, and the inline-control-comment format. Horizon's own control story starts empty and grows per issue, per `issue_rules.md` step 9 | [#11](https://github.com/risk-sentinel/sparc-horizon/issues/11) | 2026-09-19 |
| S0-16 | `docs/dev/Developer_Collision_Avoidance_Plan.md` — domain ownership and hot files | | 2026-09-19 |
| S0-17 | Threat model and security architecture review recorded as a dated, signed attestation document. This is the one stage `dev-sec-ops-baseline` deliberately does not automate: it produces a document and a conversation, and is evidenced through the attestation path where freshness is asserted | [#12](https://github.com/risk-sentinel/sparc-horizon/issues/12) | 2026-09-19 |
| S0-18 | **Canary for actionlint's shellcheck integration.** `actionlint` exits 0 when the `shellcheck` binary is absent — it skips the integration rather than reporting it, so a runner-image change would remove a class of coverage while the job stayed green. `tests/actionlint-fixture/` carries a planted `SC2012` defect the lint job must report | [#8](https://github.com/risk-sentinel/sparc-horizon/issues/8) | 2026-09-19 |

### Required check contexts, as the forge reports them

Observed reporting on PR #2, 2026-09-19 — all seven green. These are the strings to
put in the ruleset. They are **read from the forge, not from the workflow files**,
because the reported name is the job's `name:` rather than the workflow's, and a
mismatch produces a required check that never arrives:

```text
Duplicated copies agree
Fixture detection (proves scanner works)
Namespace schema
OpenAPI lint
Test plan checklist
Verified secrets gate
Workflow lint
```

Added 2026-09-28 (#42), read from the forge's check-runs on PR #82 and on `main`, where it
reports on every push:

```text
Go build, vet, lint, test
```

Added 2026-09-28 (S1-13), after reporting on #85, #88 and `main` (`2bd56f5`). The names were read
from that commit's check-runs:

```text
Source SBOM / Generate CycloneDX SBOM
SCA gate / Scan + reconcile
Stage the fixture SBOM
Scan / Scan + reconcile
SCA fixture detection (proves scanner works)
```

**All five, not just the two that assert.** A required check whose job is *skipped* counts as
passing. `SCA gate` needs `Source SBOM`, and the fixture assertion needs `Stage` and then `Scan`.
So a failure upstream in either chain would skip the asserting job and satisfy the rule, unless
every job in the chain is required.

Added 2026-11-19 (S1-13, owner), after reporting on PR #123 and on `main` (`261ecc1`). The names
and their app (GitHub Actions, integration 15368) were read from that commit's check-runs. Neither
workflow has a `paths:` filter, so all three report on every pull request:

```text
Web types, lint, test, build
Build and smoke the image
Dockerfile lint
```

`Build and smoke the image` is the job that also runs the Playwright suite (S1-11). The rest of the
ruleset was read back unchanged after the edit.

Added 2026-12-04 (S1-13, owner), after reporting on PR #173 and on `main` (`cfe9c68`). The names
and their app (GitHub Actions, integration 15368) were read from #173's head-commit check-runs.
None has a `paths:` filter: `govulncheck.yml` and `contracts.yml` run on every pull request, and
CodeQL's default setup analyses every pull request to `main`. The ruleset holds 21 contexts:

```text
govulncheck (module)
govulncheck (canary)
Fixture namespace props
Analyze (go)
Analyze (javascript-typescript)
```

Left out on purpose: `PR findings -> HDF`, because it writes evidence and TM-7 says no gate may
depend on an emit; `SonarCloud Code Analysis`, an external app's check; and `Analyze (actions)` and
`Analyze (ruby)`, which cover workflow files and a few lines of fixtures.

Added 2026-12-04 (owner), after reporting on PR #176 and on `main` (`cea8426`), GitHub Actions,
integration 15368, read from the merge commit's check-runs. No `paths:` filter. The ruleset holds 22:

```text
CodeQL canary (proves CodeQL still detects)
```

`Secret scan HDF emit (TruffleHog)` is deliberately **not** in that list: it does not
run on `pull_request`, so requiring it would block every PR permanently.

### Exit criteria

- A planted secret fails the gate; the fixture job fails if the scanner regresses.
- A clean secret scan produces a valid HDF in the bucket at the canonical key,
  with provenance, and the object has been read back.
- A PR with an unchecked box outside `## Test plan` is blocked.
- A direct push to `main` is refused for the owner as well.
- `gh api repos/risk-sentinel/sparc-horizon/rules/branches/main` shows the
  ruleset **active**, and a test PR is blocked for the expected reason.
- The repo is declared in `dev-sec-ops-baseline`'s inventory and
  `devsecops-inventory-reconciliation` passes.

### Risks

- Requiring a check that cannot yet report bricks the repository — mitigated by
  the S0/S1 split and by reading reported names from the forge.
- Horizon's emit is blocked until the `risk-sentinel/*/sparc-horizon/*` emit role
  exists (`sparc-iac#715`). S0 can still complete: land the emit workflow in a
  state that **fails closed** on the missing role, which is the correct behaviour
  anyway and is verifiable without the role existing.

---

## Phase S1 — Pipeline completion (with the first application code)

Add the language-dependent scanners one at a time, each observed reporting before
it is required.

- **Base effort:** 2 engineer-weeks, up to 2 people
- **Depends on:** S0. **S1-1 and S1-2 landed early, in P0** (#38) — the fixture
  generator cannot derive a UUID without implementing the key grammar, so the
  first Go package arrived in P0 and its obligations came with it rather than
  being deferred. The remaining twelve tasks still depend on P1's packages
- **Interleaves with:** P1

| ID | Task | Issue | Done |
|---|---|---|---|
| S1-1 | `go.mod` at the Go version pinned in [`docs/08-build-deploy.md`](../08-build-deploy.md), `.golangci.yml` with a pinned `golangci-lint`, `gosec` enabled | [#38](https://github.com/risk-sentinel/sparc-horizon/issues/38) | 2026-09-20 |
| S1-2 | `ci.yml`: `gofmt -l`, `go vet`, `golangci-lint`, `go test ./... -race` with coverage. Assert the package count and coverage number — a package with no tests exits 0 and prints `no test files` | [#38](https://github.com/risk-sentinel/sparc-horizon/issues/38) | 2026-09-20 |
| S1-3 | CodeQL for `go` and `javascript-typescript`; assert the detected language list is non-empty. GitHub default setup; configured languages read from the forge: `actions`, `go`, `javascript-typescript`, `ruby` (owner-accepted as the evidence) | [#18](https://github.com/risk-sentinel/sparc-horizon/issues/18) | 2026-12-04 |
| S1-4 | SonarCloud project onboarded (`risk-sentinel_sparc-horizon`); compare analysed lines against the tree — indexed is not analysed. Go `ncloc` 12,759 = the tree's non-blank, non-comment Go lines; #13 and #42 closed | [#18](https://github.com/risk-sentinel/sparc-horizon/issues/18) | 2026-12-04 |
| S1-5 | `govulncheck` on every PR that touches `go.mod`/`go.sum`, not only at release. A transitive advisory gets no Dependabot PR, so the queue being empty is not evidence. **Landed broader:** every PR (a code change can make a present vulnerability reachable), `main` and weekly; gates on symbol-level findings and on a scan that analysed nothing; a run-time canary module (GO-2022-1059) must be flagged. HDF evidence deferred: no native hdf source, SARIF only | [#111](https://github.com/risk-sentinel/sparc-horizon/issues/111) | 2026-11-16 |
| S1-6 | `sbom-and-sca.yml` running `container-build-sign`'s `sbom-source.yml` + `sca-scan.yml` + `sca-emit-source.yml` as **ported local copies**. A public repository cannot call an internal one's reusables (X-14). `.security/sca-allowlist.yaml` starts **empty** as the intended steady state, every future entry carrying an expiry. A canary (`sca-fixture.yml`) proves the gate can fail | [#84](https://github.com/risk-sentinel/sparc-horizon/issues/84) | 2026-09-28 |
| S1-7 | `web/` CI: `tsc --strict`, ESLint, unit tests, axe accessibility run that gates. **Landed in `web.yml`** with floors on files compiled, files linted and tests run, and coverage floors per module; unit tests use `node --test` rather than Vitest (npm 10.9.8 crashes resolving Vitest's peer set — reproduced in an empty directory). The axe run gates in `container.yml`, against the image. **Plus `npm audit --include=dev`:** the ported SCA chain does not assess `web/` (Grype and Trivy skip npm dev dependencies by default; measured with a planted package), so this stands in until the fix lands upstream. Each gate shown failing on a planted defect | [#122](https://github.com/risk-sentinel/sparc-horizon/issues/122) | 2026-11-18 |
| S1-8 | Dockerfile hardened from the sketch: base images pinned **by digest**, non-root, `CGO_ENABLED=0`, `-trimpath`. hadolint in CI. **Base changed from distroless to a minimal UBI 10 root filesystem built with `dnf --installroot`** (owner decision 2026-11-16: trusted publishers, Iron Bank-style, matching `sparc`'s lineage); runs `cmd/mockserver` with the fixtures and demos until `cmd/horizon` exists. `container.yml` reports, not yet required | [#108](https://github.com/risk-sentinel/sparc-horizon/issues/108) | 2026-11-16 |
| S1-9 | ~~Port `container-build-sign`'s `build-sign-publish.yml`~~ — **owner decision 2026-11-16: this repository publishes its own image the way `sparc` does**; container-build-sign manages shared images only. `build-sign-publish.yml` modelled on sparc's: native per-arch builds to OCI archives → a verify job per arch (`smoke.sh` + a Trivy gate against `container-baseline.yml`) → the single `production` approval → promote the verified bytes (nothing rebuilt) → cosign keyless sign, CycloneDX attestation, verify in both registries → GitHub Release. **Dual-publish**, Docker Hub and ECR. Only a pushed `v*` tag publishes; a dispatch is a dry run. Needs sparc-iac#856, the Docker Hub repository, and reviewers on `production` before the first release | [#113](https://github.com/risk-sentinel/sparc-horizon/issues/113) | |
| S1-10 | `container-baseline.yml` for CRITICAL/HIGH dispositions, each with `rationale`, `nist_control`, `reviewed_by`, `next_review_date`. **Landed with S1-9:** the container-build-sign schema; `cmd/baseline` validates it (an acceptance past its review date fails) and writes the `.trivyignore` the release gate reads. Empty, as intended: re-measured 2026-12-04, Trivy 0 CRITICAL/HIGH and Grype 0 matches on the image from `main`. Closes with the first release | [#113](https://github.com/risk-sentinel/sparc-horizon/issues/113) | |
| S1-11 | Playwright smoke suite (Chrome, zero CSP violations) against the built image, run detached and polled — not concurrently with the Go suite. **Landed in `container.yml`** over two containers of the image (fixtures, and NIST's example set mounted read-only): every persona's tree → heat → cell → chain, keyboard operation, export hash verification, phone width, and axe WCAG 2.2 AA in both themes. 18 tests, at least 16 must pass (one skips on a corpus with no drillable row). Not yet required (S1-13) | [#122](https://github.com/risk-sentinel/sparc-horizon/issues/122) | 2026-11-18 |
| S1-12 | `required-checks.json` + an aggregating `required-passed.yml` if path-filtered checks start leaving PRs waiting, as they did in `sparc` (#436). Not triggered as of 2026-12-04: no workflow that runs on `pull_request` is path-filtered, apart from the release dry run, which is not required | | |
| S1-13 | Extend branch protection with the now-reporting contexts, read from the forge. **Partial:** `Go build, vet, lint, test` and the five SBOM/SCA contexts are required as of 2026-09-28; `Web types, lint, test, build`, `Build and smoke the image` and `Dockerfile lint` as of 2026-11-19; both `govulncheck` legs, `Fixture namespace props`, `Analyze (go)` and `Analyze (javascript-typescript)` as of 2026-12-04 (owner), 21 in all. The rest report but stay optional by design (see the required-contexts list above) | [#18](https://github.com/risk-sentinel/sparc-horizon/issues/18) | 2026-12-04 |
| S1-14 | `docs/security/SCANNER_FINDINGS_AUDIT.md` and the release-time refresh cadence: every release PR re-runs the scanners, reconciles counts and the suppression inventory, and confirms no suppression's review date is older than 90 days. First audit: two suppressions in force, both SonarCloud (a "Won't fix" on a namespace URI, and `demo/**` excluded by owner decision), every allow-list and baseline empty, four classes without a planted canary | [#18](https://github.com/risk-sentinel/sparc-horizon/issues/18) | 2026-12-04 |

### Exit criteria

- Every scanner class in `issue_rules.md`'s requirements table reports, and each
  has been shown failing on a known-dirty input.
- The published image verifies by cosign and its attestation SBOM has a non-zero
  component count.
- `dev-sec-ops-baseline`'s `devsecops-coverage-*` controls pass for `sast`,
  `secrets`, `sca`, `sbom`, `container`, and `test_execution`.
- HDF lands for every class, on clean runs too.

---

## Phase S2 — Deployment baseline (AWS commercial)

Mostly filed work. Horizon owns the container and the configuration contract;
`sparc-iac` owns everything that runs it.

- **Base effort:** 1 engineer-week here, plus `sparc-iac`'s own effort
- **Depends on:** S1

| ID | Task | Owner | Issue | Done |
|---|---|---|---|---|
| S2-1 | ECR repository `sparc-horizon`, immutable tags, no `:latest` | `container-build-sign` / `sparc-iac` | | |
| S2-2 | Emit role `SPARC_HORIZON_EMIT_ARN`, scoped to `<boundary>/*/sparc-horizon/*` | `sparc-iac` | | |
| S2-3 | First deployment (AWS): ECS Fargate service, task definition, ALB, secrets wiring for `HORIZON_*`, evidence bucket access | `sparc-iac` | | |
| S2-4 | OIDC application registration with the agency IdP; `HORIZON_OIDC_ISSUER` | owner / `sparc-iac` | | |
| S2-5 | Signing certificate provisioning, and a dev CA behind the same interface for the prototype environment | `sparc-iac` | | |
| S2-6 | The deployment's baselines executed against the deployed service (first: `rs-aws-ecs-fargate-baseline` + `rs-aws-secrets-baseline`), HDF to the evidence store | `sparc-validate` | | |
| S2-7 | Horizon's own OSCAL package produced by the pipeline it runs through | this repo | | |
| S2-8 | Configuration contract kept current in [`docs/08-build-deploy.md`](../08-build-deploy.md), and the in-repo Terraform/Helm sketch removed | this repo | | |

### Exit criteria

- The image the deployment runs is the signed digest the pipeline published.
- Deployed-resource InSpec results reach the evidence store
  (`artifact-inspec-deployed`).
- No Horizon secret exists outside the deployment's secret store (first: Secrets
  Manager) or the CI secret store.

---

## Product phases

Carried from [`docs/roadmap.md`](../roadmap.md), which remains the source for
effort, dependencies, tasks, deliverables, and exit criteria. **That file's phase
data is duplicated in `demo/planner.html` and `demo/full-plan.html` — change one,
change all three.** The only change here is the dependency on the security
baseline and the deployment target.

| Phase | Name | Effort | Depends on | Notes |
|---|---|---|---|---|
| P0 | Contracts and fixtures | 3 ew | **S0** | Namespace schema v1 already exists. **Landed:** the UUIDv5 key grammar (#30, #37), the `go-oscal` decision (#26) and its re-test (#49), the Go toolchain and CI (#38), and the Go reference implementation, test vectors and fixture federation (#36). Frozen API v0 and the mock over the fixture federation (#61). **All P0 tasks are complete**; the exit criteria are what remain, and one of them is upstream. The `sparc-validate` rules are filed as `sparc#1154` |
| P1 | SPARC client and tree builder | 4 ew | P0 | First Go code — carries **S1** with it. **Landed:** the tree builder (#74), node-scoped authorization (#76), and the SPARC client (#124: HTTPS and a Bearer token, no mTLS and no CA file by owner decision; schema-validated exports only; ETag cache; boundary ids from SPARC's `parent-uuid`). Mapping documents pulled (#127: a fifth kind, `mapping-collection` from `/api/v1/control_mappings`, stored for the KSI column axis). **The orphan report landed as `cmd/treereport` (#149)**: every load, link, assessment and tree problem in a folder, typed by stage and tree kind, exit 1 when anything counts. **A live run returned documents (2026-12-03):** 1 SSP and 1 SAR, after the token's account was given a boundary role; `treereport` found three problems in the exported content and none in Horizon (session log, #153). **AC-3 and AC-6 are `partial` (#153)**, claimed for `internal/authz` with `// NIST:` comments; AC-2, IA-2 and IA-8 wait on the OIDC subject mapping. **Grant changes are reported (#155):** `sparcpull` logs every role grant an SSP gains or loses, apart from content edits; the P2 ledger event will consume it. **OIDC subjects map to parties through `party.external-ids` (option a, #156):** read only under configured issuers, matched exactly; a contested or drifted subject identifies no one; `authz.Party` resolves or refuses; AC-2, IA-2 and IA-8 are `partial`. SPARC exports `external-ids` under sparc#1422. Left in P1: TM-1's signature check, which waits on signed exports (sparc#1423), and a live check of both once SPARC's next release ships. **Control-id normalisation is not a task (owner, 2026-11-19):** Horizon reads OSCAL only, and an OSCAL `control-id` is the catalog's own token, so there is no second spelling to reconcile. `internal/canonical` already handles the spellings that reach key derivation |
| P3 | HUD heatmap interface | 6 ew | P0 | Built against the mock; first TypeScript — also carries S1. **Started 2026-11-18** (#122): the API-backed HUD served by the image — tree, heat, cell drill, next action, evidence chain, horizon, export; S1-7 and S1-11 with it. Left: the look-ahead slider snapping to decision dates, the moderated session, `go:embed` in `cmd/horizon` |
| P2 | Ledger, rollup, projection engine | 4 ew | P1, **S1** | The recompute-from-OSCAL audit test is a gate from here on. **Started 2026-12-04**, once S1 (#18) closed; plan of record on #19, in six slices. **P2-1, engine inputs (#19):** POA&M milestones, risk status, inheritance joined to the provider's assessment, evidence named per cell. **P2-2, the recompute audit (#19):** `cmd/recomputeaudit`, two required checks against the image, component definitions added to the export. **P2-3, the ledger (#19):** `internal/ledger` on `modernc.org/sqlite`, JCS-hashed entries, append-only in the API and in the database, `sparcpull -ledger`; grant changes are their own entries (P1's TM-1 item); TM-2 held by a compile test; TM-4 decided as an anchor through SPARC (sparc#1435). **P2-4a (#19):** `internal/api` (the handlers, shared) and `internal/materialise` (answers stored per node and bucket, invalidated by dependency digest, inheritance included). **P2-4b (#19):** `cmd/horizon` (`serve`, `rebuild`, `ingest`, `mock`) is the image's binary; `serve` answers from the ledger, states its head on every response, and is audited as `Recompute audit (ledger)`. Sign-in is #191 (owner decision: through SPARC, sparc#1436). Next is P2-5 (KSI axis), P2-6, or P2-1b once sparc#1431 lands |
| P4 | M&O attestation workflow | 4 ew | P2 | Signing lands here; S2-5 must precede the real-PKI leg |
| P7 | What-if mode *(optional, in default scope)* | 2 ew | P2, P3 | A test must prove an overlay writes nothing to the ledger |
| P5 | AO decisions and POA&M *(optional, in default scope)* | 3 ew | P4 | |
| P6 | Federation sync and blast radius *(optional, not in default scope)* | 4 ew | P2 | |
| P8 | Hardening, packaging, and pilot | 3 ew | all included, **S2** | Much of the original P8 packaging work moves into S1/S2; what remains is the pilot and the audit export |

**Schedule effect.** The roadmap's default plan starts 2026-10-05 and reaches a
pilot-ready prototype on 2027-02-05. S0 fits in the window before that start. S1
interleaves with P1/P3 rather than preceding them, because the scanners it adds
need code on `main` to analyse. S2 runs alongside P4–P5. Net effect on the pilot
date: roughly the S2 residue plus whatever `sparc-iac` needs, not the full
5 engineer-weeks of S0–S2. Re-plan with `demo/planner.html` once the S-phases
carry real effort numbers.

---

## Open decisions

Carried from [`docs/10-risks-decisions.md`](../10-risks-decisions.md), plus the
ones this plan surfaces. All are owner decisions.

| Decision | Bearing | Needed by |
|---|---|---|
| ~~Evidence boundary~~ — **decided 2026-09-19: `risk-sentinel`.** Horizon is the first producer to use it; the estate pivots under `sparc-iac#715`. Remaining sub-decision there: whether `sparc` is subsumed by `risk-sentinel` or coexists beneath it | Which SAR the evidence joins; the prefix and the emit role scope, which must move together | Resolved |
| Signature format: CMS detached, Sigstore bundle, or JWS over canonical JSON | `internal/attest` interface. Whichever is chosen, it signs the received bytes — see #26 | P4 |
| ~~`go-oscal` versus types generated from the NIST JSON schemas~~ — **decided 2026-09-19: `go-oscal`, pinned** (#26). 1.2.x coverage is real; the round trip is lossless apart from timestamp normalisation; the fallback was the same generator self-hosted | Settled. It surfaced a new rule instead: signatures cover the bytes as received, never a re-serialisation | Resolved |
| Who owns the ranking weights — each AO, or the organization | Config surface and the AO lens | P2 |
| When the ledger moves from SQLite to Postgres | S2 task definition and backup posture | P2 / S2 |
| Whether decision dates live only in SSP metadata or also come from the GRC calendar | Projection buckets | P0 |
| ~~Attestation cadence while contracts are still being written~~ — **decided 2026-09-20: checkpoint at phase exit** (#31, r3). Triggers unchanged; interim firings logged in the threat model's staleness ledger; a firing that contradicts a finding re-issues at once; the expiry does not reset on a revision | How often the threat model is re-reviewed, and whether SA-11(2) may be read as continuously current | Resolved for P0; #31 stays open until the P0-exit checkpoint |
| ~~Public image, or ECR-only~~ — **decided 2026-11-16: both**, Docker Hub and ECR, like `sparc-auditor` and `sparc-ci-runner`. The ECR repository and a tag-scoped publisher role are [sparc-iac#856](https://github.com/risk-sentinel/sparc-iac/issues/856); the Docker Hub repository `risksentinel/sparc-horizon` is the owner's to create | `publish_to_dockerhub: true` on the S1-9 caller | S1-9 |
| How Horizon trusts SPARC's TLS identity beyond the system roots. **Partly decided 2026-11-19** (#124): no mTLS unless a FedRAMP requirement calls for it, no per-deployment CA file, no plain http even for tests. What replaces the system roots follows SPARC's trust-store relationship model, [`sparc#1354`](https://github.com/risk-sentinel/sparc/issues/1354) | `internal/sparc` reads `Config.roots` from nothing today; the trust store becomes its source | S2 |
| Whether a GitLab mirror of the pipeline is required | Two hand-maintained copies drift; if both exist, one is declared canonical in both files | S1 |

---

## NIST control coverage (application layer)

Starts empty and grows per issue, per `issue_rules.md` step 9. The table below is
the intended shape, not a claim — no row is filled until the implementation and
its CDEF exist.

| Family | Controls Horizon is expected to implement | Status |
|---|---|---|
| AC | AC-2, AC-3, AC-6 — node-scoped authorization from `responsible-parties`, roles inheriting downward | Not started |
| AU | AU-2, AU-3, AU-9, AU-12 — the append-only hash-chained ledger | Not started |
| CM | CM-3, CM-6 — signed image, pinned digests, required checks | Not started (S1/S2) |
| IA | IA-2, IA-2(1), IA-8 — OIDC to the agency IdP, MFA delegated; IA-5 for the service's own token to SPARC | IA-5 partial (#124); the rest not started |
| RA | RA-5 — the scanner classes in `issue_rules.md`'s requirements table | Not started (S0/S1) |
| SA | SA-11, SA-11(1), SA-15 — SAST, SCA, the verification gate | Not started (S0/S1) |
| SC | SC-8, SC-13, SC-28 — TLS to SPARC and its peers, evidence hashing, signing | SC-8 partial (#124: the SPARC client) |
| SI | SI-7 — hash-chained ledger, signed evidence, exports carrying the chain head | Not started |
| SR | SR-3, SR-4 — SBOM, signed provenance, pinned bases | Not started (S1) |

Coverage is documented in `docs/compliance/nist-sp800-53-rev5-mapping.md` and the
OSCAL CDEFs under `docs/compliance/oscal/cdefs/`, with configuration
dependencies recorded in `remarks` — a control whose coverage depends on
`HORIZON_OIDC_ISSUER` being set is Partial without it, and saying so is the
point.
