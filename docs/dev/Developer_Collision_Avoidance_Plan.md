# SPARC-Horizon Developer Collision Avoidance Plan

Companion to [`Implementation_plan.md`](Implementation_plan.md). Maps work to exact
files and domains, defines branching rules, and documents file-touch hot spots so
work can parallelize without collisions.

**Last updated:** 2026-12-05 (#19, P2-4b: **`cmd/horizon` exists.** The mock moved to `internal/mock`, with its tests; `internal/ingest` records and loads a ledger's documents; the image's binary is `cmd/horizon`, default command `mock`. See the `cmd/horizon` row.)

**Previously:** 2026-12-05 (#19, P2-4a: **`internal/api` and `internal/materialise` are new.** `cmd/mockserver` is now a thin main over `api.Server`. See both rows.)

**Previously:** 2026-12-05 (#19, P2-3: **`internal/ledger` is new, and its hash form is a contract.** `internal/sparc` gains `PullTo` and `record.go`, and `Result` carries the export URI and ETag. See the `internal/ledger` row.)

**Previously:** 2026-12-04 (#102: **`.github/workflows/sonarqube-hdf-emit.yml` is container-build-sign's canonical copy, kept by its tool.** Edit only its values block. Anything else is drift that `tools/sonar_emit check` reports, and the fix belongs in the template upstream. Re-sync with `python3 <container-build-sign>/tools/sonar_emit/sonar_emit.py sync .github/workflows/sonarqube-hdf-emit.yml`.)

**Previously:** 2026-12-04 (#19, P2-2: **`internal/audit` and `cmd/recomputeaudit` are new, and `view.exportDocs` is now a contract surface.** Anything the engine reads must be exported, or the required `Recompute audit` checks fail. A new input (the KSI axis's mapping documents in P2-5, for one) is added to `exportDocs` in the same PR. `cmd/mockserver/audit_test.go` runs the same audit in `go test`.)

**Previously:** 2026-12-04 (#19, P2-1: **`internal/view` becomes P2's hot path.** `assess.go`, `heat.go` and `view.go` now carry the engine's inputs (milestones, risk status, inheritance joined across boundaries) and `engine_test.go` their table tests, so every P2 slice before P2-4 touches them. A change there that moves cell state regenerates `fixtures/api/` (`go run ./cmd/genfixtures`) and, where `docs/testing.md` prints that output, the tester guide in the same PR.)

**Previously:** 2026-12-04 (#165: the `Dockerfile` gains the `cli` target and holds the FIPS pin (`ARG GOFIPS140`) that `tests/fips/check.sh` and the release read; `internal/version` is imported by all three binaries; `build-sign-publish.yml` gains the `binaries` and `binaries-sbom` jobs. **Previously:** 2026-12-04 (#18: four new canaries under `tests/` (`gosec-fixture`, `hadolint-fixture`, `trivy-image-fixture`, `codeql-fixture`) and `codeql-canary.yml`; `TRIVY_VERSION` is now pinned in three workflows that move together. **Previously:** 2026-12-04 (#18: `docs/security/SCANNER_FINDINGS_AUDIT.md` is new, and is touched by every PR that adds a suppression or prepares a release. **Previously:** 2026-12-04 (#172, #151: the ported files under `.github/` re-synced to container-build-sign `d0b0c3bf` (`PROVENANCE.json`), and `secret-scan-hdf-emit.yml` pinned to dev-sec-ops-baseline v0.12.1. No new hot spots. **Previously:** 2026-12-03 (#170: **the Go job, `govulncheck` and the workflow lint run in `sparc-ci-runner` v0.12.0.** No `setup-go` or tool installs in those jobs; each asserts the image's tools equal the repository pins, so govulncheck moved to v1.10.0 and shellcheck to v0.12.0 to match. **Previously:** 2026-12-03 (#168: **deployment reframed as platform-neutral.** Docs and compliance records only: `CLAUDE.md`, `Implementation_plan.md`, `issue_rules.md`, the compliance README, the NIST mapping, the cdef (0.3.7) and the threat model now name ECS Fargate in AWS commercial as the first deployment of a platform-neutral image, not the target. No code changed. **Previously:** 2026-12-03 (#166: **`grants.Grant` gains `Component`**, empty for `responsible-parties`; `grants.Read` also reads every component's `responsible-roles`, the system tier's source since #161, so the detector reads everything the tree binds from. A change to either has to change both. **Previously:** 2026-12-03 (#161: **system-tier bindings name people.** `componentRoles` binds each party a component's `responsible-roles` names, checked as `bindRoles` checks responsible-parties (`unknown-party`, identity), and reports an entry naming no one as `unheld-role`; `systems` takes the SSP's party index. The golden tree's 20 system bindings changed holder; nothing else in it did. **Previously:** 2026-12-03 (#156: **`tree.Result` gains `Subjects`** (party UUID → OIDC subjects, read from `external-ids` only under `Options.Issuers`, matched exactly), and three finding kinds: `subject-conflict`, `subject-drift`, `unmapped-party`. They are reported only when issuers are configured, so the mock and the golden tree are unchanged. `authz.Authorizer` gains `Party(issuer, sub)`, which nothing calls yet: `cmd/horizon` will. `view.Options` and `treereport` gain `-issuer`. `grants.Diff` gains `repointed`. **System-tier role bindings name the component as the party**, so no subject can ever hold one. **Previously:** 2026-12-03 (#155: **`internal/grants` is new**, and `sparcpull` reads each SSP's previous copy before replacing it, to report grant changes. It decodes as `internal/view` does, into go-oscal's 1.2.3 types, and reads only `metadata.responsible-parties` and `parties`, what `internal/tree` binds from. A change to how the tree reads grants has to change both. `internal/sparc`'s test fake now returns bodies with a real OSCAL root. **Previously:** 2026-12-03 (#153: **AC-3 and AC-6 move to `partial`** in the NIST mapping and the component definition, with `// NIST:` comments on `authz.Visible` and `holdsAtOrAbove`. No behaviour changed. **Previously:** 2026-12-03 (#149: **`view.Problem` gains `Stage` and `Kind`**, and tree findings name the SSP's file rather than its system-id. `cmd/treereport` is new. **Previously:** 2026-12-02 (#127: **`internal/view` decodes only the five models it reads.** Any other OSCAL model in a folder is kept as bytes with an empty `UUID()`, so the linker never resolves to it. A change that makes the view read a new model has to add it to `readModels` in `load.go`, or its `Doc` stays empty. `sparc.Kinds` gains `Mapping`, which `Pull` and pruning both iterate. **Previously:** 2026-11-22 (#128: **CI tool pins moved into Go modules.** golangci-lint has its own, `tools/golangci-lint/go.mod`, so no other tool's requirements move its graph; actionlint joined govulncheck in `tools/go.mod`. `GOLANGCI_LINT_VERSION` in `ci.yml` is gone, and a bump is a `go.mod` change that Dependabot can raise. **Previously:** 2026-11-19 (#124: **the boundary node id is shared between `internal/tree` and `internal/view`** through `tree.BoundaryIDs`. A SPARC SSP's boundary is keyed by its `parent-uuid`, not the SSP's document uuid, so code that assumed "boundary id = SSP uuid" is wrong for SPARC exports: `view` now keeps `byNode` (tree ids) apart from `bySSP` (what `import-ssp` names). `internal/sparc` and `cmd/sparcpull` are new. **Previously:** 2026-11-17 (#120: **`internal/view` is the new hot path**: `cmd/mockserver` and `cmd/genfixtures` both compute API responses through it, so a change there moves the goldens and the live mock together, and `cmd/mockserver/live_test.go` holds them equal. `fixtures/oscal/` gains `ap-*.json`. **Previously:** 2026-11-16 (#117: **`tests/container-smoke/smoke.sh` now reads `fixtures/api/personas.json`** and walks every persona's reachable responses through the image, so a change to the persona file's shape breaks the smoke test as well as the mock; `cmd/mockserver` serves the documents an export links at `/oscal/{name}`. Tester guide `docs/testing.md` added. **Previously:** 2026-11-16 (**the pipeline grew a release path** (#105–#113): Go 1.27, the first image and its shared smoke script, `govulncheck` with a `tools/` module, and `build-sign-publish.yml` with `container-baseline.yml`. New hot paths below: `tests/container-smoke/smoke.sh` is run by both `container.yml` and the release, and `tools/go.mod` holds CI tool pins.)))))))))))

**Previously:** 2026-09-24 (**`internal/authz` landed** (#76), and building it found two defects in
`internal/tree`: the system tier was keyed on inventory items rather than the components the frozen
API goldens identify, and sorting the system tier reordered it away from document order. Both are
fixed in #76's PR, because the consumer is what revealed them.)

**Previously:** 2026-09-24 (**P1 opened with `internal/tree`** (#74), which carries the role
bindings each node declares — the frozen `Node` schema requires `roles`, so the tree cannot be
built without them. Deciding anything with those bindings stays in `internal/authz`. `ci.yml`'s
`MIN_TESTED_PACKAGES` floor rises to 7 with the package, or it stops being a floor.)

**Previously:** 2026-09-22 (**API v0 is frozen** (#61). `api/openapi.yaml` changes are versioned
from here, not edited in place — P1's client and P3's HUD are both built against it, so an edit is
a change to two phases. `fixtures/api/` joins `fixtures/` as generated-and-committed, and
`internal/project` is seeded with the two functions `docs/05` specifies, with the rest of that
package explicitly P2's.)

**Previously:** 2026-09-22 (**the namespace is registered and adopted** (#54). Two things
changed shape rather than content: `internal/keys` now **consumes** SPARC's shared contract
instead of publishing vectors, and `fixtures/` regenerated wholesale — every identifier in the
tree is different, so any branch open across this change conflicts everywhere in it and should
rebase and regenerate rather than merge.)

**Previously:** 2026-09-21 (**`internal/oscal` seeded by #49** with the round-trip probe and a
vendored corpus of published NIST documents. Its `testdata/measurements.json` is the same kind of
file as `fixtures/`: generated, committed, and checked — but it records what a third-party library
does, so a diff there is a finding rather than a mistake.)

**Previously:** 2026-09-20 (**P0 code landed.** `internal/keys`, `internal/fixtures`
and the generated `fixtures/` tree. `fixtures/` is a new hot path — 46 generated files
committed beside the generator that writes them — and unlike the three duplication axes
below it is one a check closes completely: `TestCommittedFixturesMatch` fails the moment
the tree and the generator disagree.)

**Previously:** 2026-09-19 (**repository preparation.** No application code
exists, so the collision surface today is entirely docs, contracts, demos, and the
`.github/` tree being stood up in Phase S0. **The hot files are the three
duplication axes described below** — they are the only places in this repository
where a one-line change has to be made in more than one file to be correct, and
they will cause every avoidable conflict until they are removed.)

---

## 1. Domain ownership map

| Domain | Paths | Owner phase | Notes |
|---|---|---|---|
| Design of record | `docs/01-scope.md` … `docs/10-risks-decisions.md` | all | Changing a contract here is a change to the product, not documentation housekeeping |
| Roadmap | `docs/roadmap.md` | all | **Duplicated** into two demo files — see hot files |
| Process | `docs/dev/*.md` | all | `issue_rules.md` is binding; this file and `Implementation_plan.md` update on every issue. `go-oscal-local-definitions.md` is the exception: a third-party bug report, written to be filed as-is, and edited only if the finding changes |
| API contract | `api/openapi.yaml` | P0, P2–P5 | **Frozen 2026-09-22 (#61).** Changes are versioned, not edited in place. CI asserts every golden in `fixtures/api/` validates against it and that it declares nothing the mock cannot answer, so a schema edit that outruns the goldens fails |
| Namespace contract | `schemas/sparc-namespace-props.v1.schema.json` | P0 | **Additive only within v1.** A new prop touches the `enum` and a matching `allOf` branch. The namespace URI itself is `https://sparc.risk-sentinel.org/ns`, registered by SPARC (`sparc#1155`) — it is not Horizon's to change |
| UUIDv5 key grammar | `docs/03-data-model.md` § Deterministic UUIDs | P0 | **Normative, and a change is a v2 not an edit** — the grammar version is part of the hashed input, so touching a field list changes every identifier in the estate. Ports live in `sparc` (X-10) |
| Demos | `demo/*.html` | S0, P3 | Synthetic data, no build step, served at `/demo/` since #122. `full-plan.html` **duplicates** the other two — see hot files. P3 retires them |
| Pipeline | `.github/workflows/`, `.github/actions/`, `.security/`, `container-baseline.yml`, `Dockerfile`, `.dockerignore`, `tests/container-smoke/`, `tests/govulncheck-fixture/`, `tools/` | S0, S1 | One workflow PR at a time (rule below). **`sonarqube-hdf-emit.yml` never gains a `pull_request` trigger** — a fork PR has no OIDC and the evidence stream reflects the default branch. PR-scoped scanning lives in `sonar-pr-findings.yml`, which holds no `id-token` and writes to no bucket. **`vendored-contract-freshness.yml` and `action-pin-verification.yml` are scheduled and must stay off the PR path** — it reaches the network and a sibling repository, which is the opposite of why `internal/keys/testdata/` is vendored (#68). The pin check calls api.github.com about other people's repositories, so requiring it would make every merge here depend on an external service (#57). **Ported files** (`sbom-source.yml`, `sca-scan.yml`, `sca-emit-source.yml`, `.github/actions/*`, `.github/ported/`) change only by re-porting from `container-build-sign`; a local edit carries a `PORT(sparc-horizon)` marker or it does not land. `ported-workflow-drift.yml` is scheduled and stays off the PR path for the same reason as the freshness check (#84) |
| Compliance artefacts | `docs/compliance/` | S0-15, then every security-touching issue | CDEFs, the NIST mapping, inline control comments. **Exists as of #11.** `oscal/cdefs/*.json` must stay OSCAL 1.2.x valid; UUIDs there are deterministic UUIDv5, so do not regenerate them casually |
| Go service | `cmd/horizon/`, `internal/*` | P1–P7 | The service does not exist yet. Four packages do — see the table below. Ownership splits by package, per `docs/02-architecture.md` |
| Fixtures | `fixtures/` | P0 | **Generated. Never edited by hand.** Written by `go run ./cmd/genfixtures`; a hand edit is lost on the next run and fails `TestCommittedFixturesMatch` before that |
| Web UI | `web/` | P3, P7 | **Exists as of #122:** the HUD over API v0. `src/model.ts` (pure, unit-tested) and `src/api.ts` (the client) are the seams; `src/main.ts` draws. `e2e/` is data-agnostic so it runs over any corpus. `package-lock.json` is the whole dependency set — exact pins, no runtime dependencies, both asserted by `web.yml` |

### Package-level ownership, once code lands

The layout in `docs/02-architecture.md` is deliberately one package per concern,
which makes most product phases collision-free against each other:

| Package | Phase | Collides with |
|---|---|---|
| `internal/canonical` | **P0 (#38, #36)** | Nothing yet. **Read by every phase that derives an identifier**, so treat its signatures as a contract rather than an implementation detail. It now canonicalises control ids too, scoped to a vocabulary (#37): the NIST rules apply only where `source-uuid` resolves to an 800-53 catalog, or to a profile over one |
| `internal/keys` | **P0 (#36, #54)** | `internal/canonical` only. **The Go reference implementation of a grammar SPARC now owns.** `testdata/key-grammar.v1.json` is vendored from `sparc:lib/federation/`, not authored here — re-vendor it with its provenance, never edit it. A change to a field list is a v2 of that contract, a regeneration of `fixtures/`, and a change in three runtimes — not a refactor |
| `internal/fixtures`, `cmd/genfixtures` | **P0 (#36)** | `internal/keys`. Every later phase reads its output: P1's tree builder and P2's recompute audit are written against it, so changing the federation's shape invalidates whatever was measured against the old one |
| `internal/project` | **P0 (#61)**, then P2 | Seeded with `StateAt`, `Roll` and the cell thresholds, which `docs/05-projection-engine.md` gives as source. **The ledger, materialisation, invalidation and ranking are P2's and are deliberately absent** — the package doc says so, because the temptation is to keep adding here |
| `internal/mock` (was `cmd/mockserver`), `fixtures/api/` | **P0 (#61)**, read by P1, P3 and `tests/container-smoke/smoke.sh` | `internal/tree` and `internal/authz` since #79 — the mock decides refusals with the implementation rather than by flattening the committed goldens, and computes `GET /v1/tree`. Every other endpoint still serves a golden generated by `cmd/genfixtures`: the mock does not project. The mock enforces the contract's 404 rule rather than describing it; a client written against a lenient mock breaks on the real service. Since #117 that includes the OSCAL export and the documents it links (`/oscal/{name}`, a mock-only route); `docs/testing.md` quotes measured responses, so a golden change means re-running its commands |
| `cmd/horizon`, `internal/ingest` | **P2-4b (#19)** | `internal/api`, `internal/materialise`, `internal/ledger`, `internal/mock`. **`serve` reads only what the ledger records** (`ingest.Load` refuses a digest mismatch), and answers on loopback only until #191. Its flags and `HORIZON_*` variables are the deployment contract (`docs/08`). `cmd/mockserver` is a three-line wrapper over `internal/mock` and stays for existing scripts |
| `internal/oscal` | **P0 (#49)**, then P1 | Seeded with the round-trip probe, its vendored NIST corpus and the version dispatch. P1 adds the adapters on top. **`testdata/measurements.json` is a recorded measurement, not a preference** — regenerate it with `go test ./internal/oscal/ -update` and review the diff; never edit it to make a test pass |
| `internal/tree` | **P1 (#74)** | `internal/authz` reads its output. **Carries the role BINDINGS a node declares, and nothing that decides anything** — inheritance, OIDC subjects and the node-scoped 404 are `authz`, per `docs/02-architecture.md`. Takes `*oscal.SystemSecurityPlan` values, so it does not own file loading and P1's client can be written against it before it exists |
| `internal/baseline`, `cmd/baseline` | **S1 (#113)** | Nothing. Reads `container-baseline.yml` and writes the release gate's `.trivyignore`. **The schema is container-build-sign's and sparc-iac's**; keep it identical so one disposition format serves the estate |
| `internal/authz` | **P1 (#76)** | `internal/tree`, whose `Result.Bindings` it consumes. **Owns every refusal.** There is deliberately no `Exists` method — offering one would let a handler tell an absent node from an unauthorized one, which is the disclosure the 404 rule exists to prevent. The caller is a party UUID until the OIDC subject mapping is decided (`docs/10-risks-decisions.md`) |
| `internal/grants` | **P1 (#155)** | `internal/sparc` (`Pull`). Reads an SSP's role grants and diffs two sets; owns no decision. **Decodes exactly as `internal/view` does and reads exactly what `internal/tree` binds roles from**, so the detector and the tree agree on what a grant is. #156 extends it to party `external-ids`, because re-pointing a bound party's subject is a grant change too. The P2 ledger event consumes its `Change` |
| `internal/sparc`, `cmd/sparcpull` | **P1 (#124)** | Nothing in Horizon imports `internal/sparc` except `cmd/sparcpull` (its tests import `internal/view` to prove the pulled folder is what the mock serves). It mirrors SPARC's `/api/v1` as read from SPARC's source, so a change to SPARC's list envelope, export route or ETag is a change here. **The transport rules are owner decisions, not defaults** (https only including loopback, no mTLS, no CA file): `TestPlainHTTPIsRefusedOnEveryHost` and `TestTheTLSFloorIsConfigured` hold them. The `roots` field is unexported so only the package's tests can trust a test certificate |
| `cmd/treereport` | **P1 (#149)** | `internal/view` and `internal/tree`. It reads a folder through `view.LoadFS` and `view.New`, exactly as `cmd/mockserver -dir` does, and shares its `-role-alias` parser (`view.RoleAliases`). A view problem now carries a `Stage` and, for a tree finding, its `Kind`, so a change to `view.Problem` reaches the report's `-json` shape. `tree.Informational` decides which finding kinds do not fail the report |
| `internal/ledger` | **P2-3 (#19)** | `modernc.org/sqlite` only. Written by `internal/sparc` (`PullTo`), read by P2-4's materialisation and `rebuild`, P4's attestations and P5's decisions as writers, P7's overlays as readers. **The hash form is a contract:** an entry is the JCS form of `{at, payload, prev, seq, type}`, and changing it, or any payload's JSON field names, breaks every existing ledger's `Verify`. Add an entry type to `knownTypes` and `docs/05`; never rename one. **`*Reader` must stay unable to write** (TM-2): `TestReaderExposesOnlyReads` lists its methods, so adding one is a deliberate edit to that list |
| `internal/project` | P2 | P7 reads `project`; do not refactor its signatures while P7 is open |
| `internal/attest` | P4 | `internal/ledger` writers |
| `internal/decide` | P5 | `internal/attest` lifecycle states |
| `internal/federate` | P6 | `internal/project` rollups |
| `internal/api` | **P2-4a (#19)**, then P1–P6 | **Everything.** The handlers moved here from `cmd/mockserver` and run over an `api.Source`: the live `*view.View` for the mock, `*materialise.Materialiser` for `horizon serve`. `TestLiveAndMaterialisedServeTheSameResponses` requires both to answer byte for byte alike, so a change to one source's semantics fails there. The router is the one file every phase adds to |
| `internal/materialise` | **P2-4a (#19)** | `internal/view` (`HeatOf`, `NextActionOf`, `Dependencies`, `DependencyDigest`, `DecisionDates`). **`HeatOf` and `NextActionOf` skip authorization** and exist for this package alone; a handler must never call them, which is why `api.Source` leaves them out. A new input the engine reads must be reachable from `view.Dependencies`, or a change to it leaves stored answers stale. The same rule binds the recompute audit (`exportDocs`) |
| `web/` | **P3 (#122)**, P7 | `cmd/mockserver` (`/mock/personas`, the CSP constants) and `api/openapi.yaml`: the HUD's types in `src/types.ts` are kept by hand against the frozen contract. P7 adds the simulation banner to P3's shell |

`internal/api` is the predictable conflict. Keep route registration one line per
route in a stable alphabetical block so two phases adding routes conflict on
adjacent lines rather than the same line.

---

## 2. Hot files

These are ranked by how likely a change is to be *silently* incomplete rather
than by how often they are touched.

### 2.1 `demo/full-plan.html` — verbatim copies of two scripts and ten documents

`demo/full-plan.html` contains, line for line:

- the entire script body of `demo/hud.html` (verified identical apart from the
  IIFE wrapper and one blank line)
- the entire script body of `demo/planner.html` (identical apart from four
  trailing event-handler lines)
- HTML renderings of the prose in `docs/01` through `docs/10`

So a change to HUD logic, planner logic, or any design doc is **three edits**, and
the file is 66 KB, so a reviewer will not notice the omission. Anything in flight
on any of those sources conflicts here.

**Rule:** a PR that touches `demo/hud.html`, `demo/planner.html`, or `docs/0*.md`
states in its Test plan whether `full-plan.html` needed the same change, and why
if not.

### 2.2 ~~`docs/hud.html`~~ — removed (#4)

Was a byte-identical 26 KB copy of `demo/hud.html` with no generator. Deleted, and
CI now fails if it is re-added. The demos live in `demo/` only; link to
`../demo/hud.html` from docs rather than copying it.

This axis is closed. The two below are not.

### 2.3 Roadmap phase data — three copies

`docs/roadmap.md` prose, the `PH` array in `demo/planner.html`, and the same array
in `demo/full-plan.html` all carry each phase's effort, dependencies, tasks,
deliverables, exit criteria and risks. A phase edit is three edits.

### 2.4 `docs/dev/Implementation_plan.md`, `docs/dev/session-log.md`, and this file

Every issue updates all three, per `issue_rules.md` step 8. Two concurrent branches
will conflict here, always, in the status snapshot and the **Last updated** line.
This is expected and cheap — resolve by keeping both entries, newest first. It is
not a reason to skip the update.

`session-log.md` conflicts in one place only — the top of the entry list — because
entries are append-at-top and never edited once written. Resolve by keeping both
entries in date order. It is **not** a fourth duplication axis: it holds only what
GitHub cannot express, and restating task status there is the failure mode to watch
for in review, not a merge conflict to resolve. The rolling-window trim means the
file does not grow without bound; git history is the archive.

### 2.4a `docs/compliance/threat-model.md` and its attestation records

Editing `threat-model.md` **changes its SHA-256**, and the current attestation's back-matter
binds to that hash. An edit therefore requires a new attestation record — the superseded one is
never edited, so there is no way to "fix" the hash after the fact. Two branches editing the
threat model concurrently will both be right and both be stale: whichever lands second reviewed
a file that no longer exists at that path.

Treat the threat model as **single-writer**. If a change needs it, say so on the issue before
starting, and expect to issue a revision rather than an edit. Nothing in CI enforces the hash
binding today, so the check is a reviewer reading the record against `shasum -a 256`.

### 2.4b Pinned tool versions across the workflows

Every linter in this repository is pinned, and each pin appears in more than one
place. Bumping one occurrence without the others means the gate measures
something nobody chose.

| Tool | Pinned in | Asserted by |
|---|---|---|
| Go | `go.mod`, and `docs/08-build-deploy.md`'s image; CI's Go is the `sparc-ci-runner` image's (#170) | `ci.yml` and `govulncheck.yml` compare the runner image's minor against `go.mod`; `govulncheck` fails on a vulnerable standard library, which bounds a stale patch |
| `golangci-lint` | `tools/golangci-lint/go.mod` / `go.sum`, its own module (Dependabot `/tools/golangci-lint`), and `.golangci.yml`. CI runs the runner image's binary (#170) | `ci.yml` compares the runner's version against the pin, then `golangci-lint config verify` and an enabled-linter count (#128) |
| `cosign` (local) | `tools/cosign/go.mod` / `go.sum`, its own module, equal to `build-sign-publish.yml`'s `cosign-release` | Nothing automatic: bump the two together. From the repository root, `go -C tools/cosign install github.com/sigstore/cosign/v3/cmd/cosign` gives the release's cosign for `cosign verify` of an image before adopting it (#102). `-C` is relative to the current directory, so from anywhere else it fails with `chdir tools/cosign: no such file or directory` |
| `shellcheck` | `SHELLCHECK_VERSION` in `contracts.yml`; the binary is the runner image's (#170) | The job compares the runner's version against the pin (#40), then the SC2012 canary |
| `actionlint` | `tools/go.mod` / `tools/go.sum` (Dependabot `/tools`). CI runs the runner image's binary (#170) | `contracts.yml` compares the runner's version against the pin, then the canary fixture (#128) |
| `govulncheck` | `tools/go.mod` / `tools/go.sum` (Dependabot `/tools`), shared with `actionlint`. CI runs the runner image's binary (#170) | `govulncheck.yml` asserts the scanner reports the locked version |
| Trivy | `TRIVY_VERSION` in `sca-scan.yml` and `build-sign-publish.yml` | Bump both together |
| Base images | The `NODE_IMAGE`, `GO_IMAGE` and `UBI_BUILDER` digests, and the four package versions, in `Dockerfile` | `container.yml` builds the image on every PR |
| Node | `web/.node-version`, matching `NODE_IMAGE`'s Node in `Dockerfile` | `container.yml`'s `setup-node` reads `.node-version`. `web.yml` and the npm jobs in `contracts.yml` run in `sparc-ci-runner` and fail when its Node differs from `.node-version` (#147), so a Node bump moves three pins together: `.node-version`, `NODE_IMAGE`'s digest and the ci-runner digest |
| npm packages | `web/package.json` (exact) and `web/package-lock.json` | `web.yml` refuses a range or a runtime dependency; `npm audit --include=dev` gates at CRITICAL |

**The runner image and the repository pins move together** (#170). The Go job,
`govulncheck` and the workflow lint take their tools from `sparc-ci-runner` by digest, and
each asserts the image's versions equal the pins above. A runner bump that moves Go's
minor, golangci-lint, actionlint, govulncheck or shellcheck fails those jobs until the
matching pin moves in the same PR, which is the intended behaviour: the gate never measures
with a tool nobody chose. (shellcheck used to be a release tarball with its own digest;
the runner's digest now covers it.)

### 2.4c `.sonarcloud.properties` — paths that must track reality

Its exclusions name directories by path, and **a path that stops matching excludes
nothing, silently.** There is no error for an exclusion that matches no file, so
moving or renaming `tests/` or `demo/` would quietly re-expose the two planted
defects and the enforced demo duplication to analysis — and the first finding
someone acts on removes a canary.

Any change to those directory names is also a change to this file. The paths were
verified against `git ls-files` when written; verify them again rather than
assuming, because the failure is invisible.

### 2.5 `.github/workflows/` during S0 and S1

Workflows are added one at a time by design (`pipeline-hardening`: add a scanner,
confirm what it measured, then add the next). Two workflow PRs open at once
defeats the point, because neither has been observed reporting in isolation.

**Rule: one workflow PR at a time.** The exception is a workflow being added
alongside the fixture or config it needs (`secret-scan.yml` with
`tests/trufflehog-fixture/` and `.trufflehog-exclude-paths`), which is one change.

---

### 2.6 `fixtures/` — generated, committed, and checked

46 files written by `internal/fixtures` and committed. The duplication is deliberate:
consumers read the tree without running Go, and the P0 exit criterion is measured by
regenerating it.

**Never edit a file under `fixtures/` by hand.** Change the generator and run
`go run ./cmd/genfixtures`. Unlike the three axes above, nothing here depends on a person
remembering: `TestCommittedFixturesMatch` regenerates the tree and diffs it against what is
committed, in both directions, so a stale fixture and an orphaned one both fail.

Two branches that both regenerate will conflict across the whole tree. Resolve by taking
either side and regenerating — the output is a function of the generator alone.

**`sparc#1155` will invalidate every UUID in it at once.** That is one PR, not a migration:
change `keys.ProvisionalNamespace`, regenerate, and re-measure anything that was stated
against the old identifiers.

## 3. Branching strategy

Per [`issue_rules.md`](issue_rules.md):

- `feature/<issue>_slug` or `bug/<issue>_slug`, issue number in the branch name
- One PR per issue; multiple commits per PR is fine
- Never push to `main`; only the owner merges
- **If the current branch is not `main`, ask before cutting another.** A second
  branch from `main` gets a stale copy of every shared file in this document's
  section 2, and an edit made against a stale copy has to be redone rather than
  cherry-picked

### Supporting changes ride the open bundle

New work arriving mid-bundle goes **on the current branch** by default. The shared
files above are exactly why: `Implementation_plan.md`, this file, and `CLAUDE.md`
are touched by nearly every issue, so a parallel branch guarantees a conflict in
files that carry process rather than code.

---

## 4. Parallel work capacity

| Window | Safe in parallel | Why |
|---|---|---|
| **Now (S0)** | 1–2 streams | Docs/contracts vs `.github/` tree. Both touch `Implementation_plan.md`, so expect a trivial conflict there |
| **S1 + P1/P3** | 2–3 | S1 workflows, P1 Go packages, P3 `web/` are disjoint trees. S1 still serialises within itself |
| **P2** | 1–2 | P2 owns `internal/ledger` + `internal/project`; P7 must not start until its signatures settle |
| **P4/P5** | 2 | `internal/attest` and `internal/decide` are separate packages sharing a lifecycle contract; agree the states before both start |
| **P8** | 3 | Mostly packaging and pilot rehearsal, per `docs/roadmap.md` |

The roadmap's planner already models this (up to `par` people per phase, plus 10%
coordination overhead per extra person). Re-plan with `demo/planner.html` rather
than re-deriving it here.

---

## 5. Cross-repo open work

Horizon writes to no sibling repository. Filed work, owned elsewhere:

| Issue | Repo | Blocks here |
|---|---|---|
| [sparc-iac#715](https://github.com/risk-sentinel/sparc-iac/issues/715) | `sparc-iac` | S0-11 emit role **delivered and proven 2026-09-19**; S2 deployment still open. Hub for the boundary pivot |
| [sparc-iac#721](https://github.com/risk-sentinel/sparc-iac/issues/721) | `sparc-iac` | Re-establishes the evidence encryption deny. Horizon already sends the header (#10), so this lands without action here |
| [sparc#1103](https://github.com/risk-sentinel/sparc/issues/1103) | `sparc` | S0-15 — the 800-53 attribution for the inherited AWS platform rows. Do not work around it by writing the crosswalk here |
| [sparc#1159](https://github.com/risk-sentinel/sparc/issues/1159) | `sparc` | P6 — federated deduplication must be scoped by originating party. Horizon scopes its own ingestion regardless; the fabric's semantics are not ours to change |
| [sparc#1161](https://github.com/risk-sentinel/sparc/issues/1161) | `sparc` | P0 — Ruby and Python ports of the key grammar plus shared test vectors. Horizon owns the grammar and the Go reference only |
| [sparc#1153](https://github.com/risk-sentinel/sparc/issues/1153) | `sparc` | Nothing here — coordination only |
| [sparc-validate#400](https://github.com/risk-sentinel/sparc-validate/issues/400) | `sparc-validate` | Nothing here — coordination only |
| [container-build-sign#325](https://github.com/risk-sentinel/container-build-sign/issues/325) | `container-build-sign` | Nothing here — coordination only |
| [#1](https://github.com/risk-sentinel/sparc-horizon/issues/1) | this repo | S0 exit |

Still to file (X-1, X-2, X-4, X-5, X-6 in `Implementation_plan.md`): the org
inventory declaration, the ECR repo and consumer registration, the namespace
validate rules and mapping documents, deployed-resource profile execution, and the
registered namespace URI.

X-8 needed no new issue: `sparc#1103` was filed upstream on 2026-09-03, before Horizon
needed it, and covers the same defect.

---

## 6. Collision risks, ranked

| Risk | Likelihood | Mitigation |
|---|---|---|
| A demo or doc change lands in one of two or three copies | **High** — it is the default outcome without a check | One copy is gone (#4). `Duplicated copies agree` guards the rest as a smoke test; the Test-plan question in 2.1 covers what it cannot see |
| Two workflow PRs open at once, neither observed reporting alone | Medium | One workflow PR at a time |
| A required check added before it reports, blocking every PR | Medium, and **unrecoverable without owner bypass** | S0/S1 split; read the reported name from the forge, never the workflow file |
| A gate keeps passing after its tool stops assessing anything | **High, and invisible** — it is the failure the whole baseline is built against | Canaries, not presence checks: `tests/trufflehog-fixture/` for secret scanning, `tests/actionlint-fixture/` for actionlint's shellcheck path (#8). A planted defect the tool must catch, asserted every run |
| `internal/api` route registration conflicts | Medium, once code lands | Stable alphabetical one-line-per-route block |
| `Implementation_plan.md` / this file conflict | Certain | Keep both entries, newest first |
| Namespace schema edited non-additively | Low, high cost | v1 is additive only; a breaking change is v2 and a `sparc` issue first |

---

## Summary

Today the only real collision surface is **duplication that nothing checks**:
`full-plan.html` against two demos and ten docs, and roadmap phase data across
three files. None of it is load-bearing for the product, and all of it is
load-bearing for whether a change is correct.

One axis is closed: the `docs/hud.html` copy is gone (#4). The remaining two are
guarded by `contracts.yml`'s `Duplicated copies agree` job, which anchors on
distinctive symbols from each demo script and on all nine roadmap phase IDs. That
is a smoke test, not a diff — it catches a copy that was never updated, not one
edited subtly. Collapsing `full-plan.html` into a generated page is the real fix
and wants its own issue.
