# SPARC-Horizon Developer Collision Avoidance Plan

Companion to [`security_baseline.md`](security_baseline.md). Maps work to exact
files and domains, defines branching rules, and documents file-touch hot spots so
work can parallelize without collisions.

Which files the in-flight work holds is recorded on its beads cards (branch and file
metadata, `area:` labels), not here. Before starting a card, check the other in-progress
cards for the same files. The dated change notes that headed this file until 2026-12-05
are in its git history (before #193); the standing rules they introduced are in the
sections below.

---

## 1. Domain ownership map

| Domain | Paths | Owner phase | Notes |
|---|---|---|---|
| Design of record | `docs/01-scope.md` … `docs/10-risks-decisions.md` | all | Changing a contract here is a change to the product, not documentation housekeeping |
| Roadmap | `docs/roadmap.md` | all | **Duplicated** into two demo files — see hot files |
| Process | `docs/dev/*.md` | all | `issue_rules.md` is binding; `security_baseline.md` is the living baseline and sequencing; this file updates when a domain, package, hot file or coupled pin changes. `go-oscal-local-definitions.md` is the exception: a third-party bug report, written to be filed as-is, and edited only if the finding changes |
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
| `internal/fixtures`, `cmd/genfixtures` | **P0 (#36)**, `Shape` from P2-6 | `internal/keys`. Every later phase reads its output: P1's tree builder and P2's recompute audit are written against it, so changing the federation's shape invalidates whatever was measured against the old one. **One generator, two shapes:** `DefaultShape` is the committed federation (`TestCommittedFixturesMatch`), `ScaleShape` the performance gate's boundary. A builder change must keep the default shape's draw order, or every committed fixture changes |
| `internal/perf`, `cmd/perfgate` | **P2-6 (#19)** | `internal/fixtures` (`ScaleShape`), `internal/api` (the persona header), `internal/view` (`Persona`), `internal/tree`. Measures `GET /v1/nodes/{id}/heat` over HTTP. **The classes are the gate:** stored and live dates, the boundary and the nodes above it, each judged alone. A live offset must be neither a bucket nor a scale-set decision date (`TestLiveDatesAreNotBuckets`) |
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

### 2.4 `docs/dev/session-log.md`

`session-log.md` conflicts in one place only — the top of the entry list — because
entries are append-at-top and never edited once written. Resolve by keeping both
entries in date order. It is **not** a fourth duplication axis: it holds only what
GitHub cannot express, and restating task status there is the failure mode to watch
for in review, not a merge conflict to resolve. The rolling-window trim means the
file does not grow without bound; git history is the archive.

Task status, Started/Completed dates and file holdings are on the beads cards, so the
plan's old **Last updated** and status-snapshot conflicts no longer arise.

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
| Go FIPS 140-3 module | `ARG GOFIPS140` in `Dockerfile`, pinned once (#165) | `tests/fips/check.sh` and the release read it |
| Base images | The `GO_IMAGE` and `UBI_BUILDER` digests, `NODE_VERSION` with its two tarball checksums, the four runtime package versions and the web stage's `libatomic`, in `Dockerfile` | `container.yml` builds the image on every PR |
| Node | `web/.node-version`, matching `ARG NODE_VERSION` in `Dockerfile` | `container.yml`'s `setup-node` reads `.node-version`. `web.yml` and the npm jobs in `contracts.yml` run in `sparc-ci-runner` and fail when its Node differs from `.node-version` (#147), and `contracts.yml`'s duplication job fails when `NODE_VERSION` differs from it (#203), so a Node bump moves three pins together: `.node-version`, `NODE_VERSION` with its checksums, and the ci-runner digest |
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

### 2.4d `sonarqube-hdf-emit.yml` — container-build-sign's canonical copy

`.github/workflows/sonarqube-hdf-emit.yml` is container-build-sign's canonical copy,
kept by its tool (#102). Edit only its values block. Anything else is drift that
`tools/sonar_emit check` reports, and the fix belongs in the template upstream. Re-sync
with `python3 <container-build-sign>/tools/sonar_emit/sonar_emit.py sync
.github/workflows/sonarqube-hdf-emit.yml`.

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
files above are exactly why: `session-log.md`, this file, and `CLAUDE.md`
are touched by nearly every issue, so a parallel branch guarantees a conflict in
files that carry process rather than code.

---

## 4. Parallel work capacity

| Window | Safe in parallel | Why |
|---|---|---|
| **Now (S0)** | 1–2 streams | Docs/contracts vs `.github/` tree |
| **S1 + P1/P3** | 2–3 | S1 workflows, P1 Go packages, P3 `web/` are disjoint trees. S1 still serialises within itself |
| **P2** | 1–2 | P2 owns `internal/ledger` + `internal/project`; P7 must not start until its signatures settle |
| **P4/P5** | 2 | `internal/attest` and `internal/decide` are separate packages sharing a lifecycle contract; agree the states before both start |
| **P8** | 3 | Mostly packaging and pilot rehearsal, per `docs/roadmap.md` |

The roadmap's planner already models this (up to `par` people per phase, plus 10%
coordination overhead per extra person). Re-plan with `demo/planner.html` rather
than re-deriving it here.

---

## 5. Cross-repo open work

Horizon writes to no sibling repository (`issue_rules.md`, Cross-repository work).
Filed upstream work is recorded on the Horizon card it blocks, as an external
dependency, not in a table here. The table that stood here, and the plan's X-1…X-34
table, are frozen in
[`archive/Implementation_plan_to_2026-12-05.md`](archive/Implementation_plan_to_2026-12-05.md)
and this file's git history.

---

## 6. Collision risks, ranked

| Risk | Likelihood | Mitigation |
|---|---|---|
| A demo or doc change lands in one of two or three copies | **High** — it is the default outcome without a check | One copy is gone (#4). `Duplicated copies agree` guards the rest as a smoke test; the Test-plan question in 2.1 covers what it cannot see |
| Two workflow PRs open at once, neither observed reporting alone | Medium | One workflow PR at a time |
| A required check added before it reports, blocking every PR | Medium, and **unrecoverable without owner bypass** | S0/S1 split; read the reported name from the forge, never the workflow file |
| A gate keeps passing after its tool stops assessing anything | **High, and invisible** — it is the failure the whole baseline is built against | Canaries, not presence checks: `tests/trufflehog-fixture/` for secret scanning, `tests/actionlint-fixture/` for actionlint's shellcheck path (#8). A planted defect the tool must catch, asserted every run |
| `internal/api` route registration conflicts | Medium, once code lands | Stable alphabetical one-line-per-route block |
| `session-log.md` / this file conflict | Likely | Keep both entries, newest first |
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
