> **Frozen 2026-12-05 (#193).** This hand-maintained plan stopped here. Its security baseline and roadmap continue in [`../security_baseline.md`](../security_baseline.md); work items are tracked on the beads board (`bd prime`, `bd epic status`).

# SPARC-Horizon Implementation Plan

Structured, prioritized roadmap for the sparc-horizon repository. Horizon is the
Delivery-layer HUD for authorization risk: it owns attestations, AO decisions,
forward projections, and the role lenses, while SPARC stays authoritative for
catalogs, crosswalks, pipeline translation, and the federation trust fabric.

**Last updated:** 2026-12-05 (#19, P2-4b: **`cmd/horizon`.** `serve` answers from the ledger, reading only documents whose digest it recorded, following the ledger as it moves, and stating its head on every response; `rebuild` refills the cache; `ingest` records a folder. Loopback only until sign-in (#191, X-34). A third required check, `Recompute audit (ledger)`, audits `serve`. **Previously:** 2026-12-05 (#19, P2-4a: **materialisation.** `internal/api` holds the handlers the mock and `horizon serve` share; `internal/materialise` stores each node's heat and next action at every bucket, keyed by the digest of the documents they depend on, so a change reaches its boundary, its ancestry and every inheritor, and nothing else. X-33 (container-build-sign#432) carried forward from #102. **Previously:** 2026-12-05 (#102: **done.** The ported SCA chain is re-synced to container-build-sign `b03aab16`: `sca-scan.yml` runs in `sparc-ci-runner` v0.12.0 and takes hdf from it, so `hdf-install` is retired; the SCA labels are read back and a Grype or Trivy document with no target is withheld. The pull stays anonymous, a `PORT(sparc-horizon)` edit, because the job runs on pull requests (#148). The canonical Sonar emit is re-synced: the bucket is the `COMPLIANCE_S3_BUCKET` secret, masked, and `commit` is the revision SonarCloud analysed. X-28, X-29 and X-30 resolved. **Previously:** 2026-12-05 (#19, P2-3: **the ledger.** `internal/ledger` records documents received and removed and every grant change, hash-chained over RFC 8785 entries, refused an edit by its own database, and written by `sparcpull -ledger` in the same step as each file; TM-2 is held by a compile test. TM-4 is decided as an anchor through SPARC (X-32, sparc#1435), so Horizon holds no cloud SDK; X-25 (sparc-iac#894) is reframed to match. Replay of history needs SPARC to keep each export revision (X-31, sparc#1434). X-30 (container-build-sign#429) carried forward from #102. AU-2, AU-3, AU-9 and SI-7 (received documents) are `partial`. **Previously:** 2026-12-04 (#102: **the fleet's HDF design adopted where Horizon can adopt it.** The Sonar emit is container-build-sign's canonical copy (`tools/sonar_emit check` passes): labels and the repository number read back, no SAF fallback, Docker Hub credentials on the pull, fail-closed. The secret-scan emit is on dev-sec-ops-baseline v0.12.2. The ported `sca-scan.yml` still downloads hdf, as upstream does: X-28 (container-build-sign#427). The canonical emit can label the previous commit's findings with this one's: X-29 (container-build-sign#428). **Previously:** 2026-12-04 (#19, P2-2: **the recompute audit is a required check.** `cmd/recomputeaudit` audits the image over the fixtures and NIST's set: every answer, at every bucket and decision date, recomputed byte for byte from the documents the exports carry. Its first run found that component definitions were read and not exported; the export now lists them. Inherited cells recompute from the union of exports (owner decision). CA-5 and CA-7 are `partial`. **Previously:** 2026-12-04 (#19, P2-1: **P2 started; S1 closed** by owner decision, with #183 and #184 as its follow-ups. The engine reads POA&M milestones, risk status and inheritance: a closed or deviation-approved risk no longer blocks, an open milestone due before the horizon takes a control down, and an inherited control is down when its provider's is. Every cell names its evidence (TM-3). The plan of record is on #19. **Previously:** 2026-12-04 (#18, wiki: operator and evaluator pages in `wiki/`, published by `publish-wiki.yml` as `sparc` does; `issue_rules.md` step 8 keeps them current. **Previously:** 2026-12-04 (#18, v0.1.1: sparc's two publish fixes adopted, `latest=false` and the ECR reference built from the secret in the signing job; v0.1.0 published its image but did not complete. **Previously:** 2026-12-04 (#18, release path: the Docker Hub API login moves to `/v2/auth/token`, which takes the organization access token the first `v0.1.0` run was refused with; every release carries curated notes in `docs/releases/`, checked before anything is built. **Previously:** 2026-12-04 (#165: **signed operator CLIs and FIPS 140-3.** `sparcpull` and `treereport` for five platforms, built by the `Dockerfile`'s `cli` target, FIPS-checked, scanned, SBOM'd, and signed with the image's identity after the `production` approval; the image and CLIs built on Go's FIPS 140-3 module v1.0.0 in FIPS mode; `-version` on every binary. The CodeQL canary is the 22nd required check. **Previously:** 2026-12-04 (#18, scanner canaries: planted inputs for gosec, hadolint, container Trivy (PR and release paths) and CodeQL (`codeql-canary.yml`, never uploaded), so every gating scanner must detect on every run. **Previously:** 2026-12-04 (#18, S1 close-out: TM-7's `continue-on-error` removed from Horizon's two emit paths (X-20 upstream); five more required checks (21); the first scanner findings audit (S1-14); S1-3 and S1-4 closed. **Previously:** 2026-12-04 (#172, #151: the secret-scan HDF emit calls dev-sec-ops-baseline v0.12.1 (TruffleHog 3.100.1), and the ported files are re-synced to container-build-sign `d0b0c3bf`, which brings the `hdf@2` docstring and `cp -R` upstream, so X-19's `PORT` edit is gone. **Previously:** 2026-12-03 (#170: the Go, `govulncheck` and workflow-lint jobs run in the org's `sparc-ci-runner` v0.12.0 by digest, asserting its tools against the repository pins. **Previously:** 2026-12-03 (#168: **platform-neutral deliverables, ECS Fargate first.** The guiding principle, S2-3, S2-6, the S2 exit criteria and X-5 name Fargate as the first deployment of a signed OCI image, CLI binaries (#165) and the `HORIZON_*` contract, which run wherever SPARC runs. **Previously:** 2026-12-02 (#127: P1's SPARC client pulls mapping documents. `mapping` is a fifth kind, read from `/api/v1/control_mappings`; the mock keeps mappings as bytes and reads nothing from them until P2's KSI axis. Re-checked against `sparc` `668c56e0` after #1390's FedRAMP package work: the mapping path is unchanged. go-oscal's types cannot decode SPARC's mapping export; written up in `docs/dev/`, not filed. **Previously:** 2026-11-22 (#128: SonarCloud's open Go and workflow findings on `main` cleared: `id-token: write` scoped to the one job that assumes the emit role, golangci-lint and actionlint pinned through `go.sum` rather than `go install @version`, and five functions brought under the complexity limit with no behaviour change. The 43 demo findings stay for P3. **Previously:** 2026-11-19 (#124: P1's SPARC client — `internal/sparc` and `cmd/sparcpull` pull schema-validated OSCAL from SPARC's `/api/v1` over HTTPS with a Bearer token and an ETag cache, into a folder the mock reads; a SPARC SSP's boundary node takes SPARC's stable boundary uuid (`parent-uuid`); `docs/03` realigned to SPARC's SSP form (sparc PR #1197); SC-8 and IA-5 partial. **Previously:** 2026-11-18 (#122: the HUD over API v0 — `web/`, TypeScript with no runtime dependencies, served at `/` by the image with a per-surface Content-Security-Policy; S1-7 `web.yml`, S1-11 Playwright against the built image over the fixtures and NIST's set, an `npm audit` gate because the ported SCA chain skips npm dev dependencies; P0's `sparc-validate` exit criterion measured as met. **Previously:** 2026-11-17 (#120: the mock computes every response live from any folder of OSCAL through `internal/view`, joining on standard OSCAL relationships; the fixtures gain an assessment plan per boundary and satisfied findings; NIST's example set serves end to end; the `horizon` parameter is honoured. **Previously:** 2026-11-16 (#117: the tester guide `docs/testing.md` and a README overview; the mock's OSCAL export brought under the 404 rule, by slug or UUID, with its documents served and hashed; heat columns roll every row, not the last; the image's served tree read-only for every user). **Previously:** 2026-11-16 (S1-5, S1-8, S1-9 and S1-10 landed in #105–#113: Go 1.27, the first image, `govulncheck`, and the release pipeline). **Previously:** 2026-09-19 (**repository joins the estate.** Horizon arrived as))))))
a wire-frame: ten design docs, an OpenAPI v0 skeleton, a namespace JSON Schema,
and three static HTML demos with synthetic data — no application code, no
pipeline, no protection, and no declaration in the org inventory. This plan
inserts a **security and supply-chain baseline (Phase S0/S1/S2) ahead of all
product work**, supersedes the in-repo Terraform sketch in
[`docs/08-build-deploy.md`](../08-build-deploy.md) in favour of `sparc-iac`, and
names **ECS Fargate in AWS commercial** as the first deployment of a platform-neutral
image (#168). The product
phases P0–P8 carry over from [`docs/roadmap.md`](../roadmap.md) unchanged in
content, re-sequenced behind S0.)))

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
  nothing in it. See [Cross-repository issues](#cross-repository-issues).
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

## Issue Process

See **[`issue_rules.md`](issue_rules.md)** for the complete mandatory workflow,
hard guardrails, the suppression-approval bar, the verification gate and its
measurement rules, the security pipeline requirements, and the branch-protection
ordering rule.

**[`session-log.md`](session-log.md)** carries continuity between sessions: where
unpushed work stopped, and what the next session should pick up. It holds only what
GitHub cannot express, so it restates no status this file or the phase epics already
carry. Step 8 updates it in the same PR as the work.

---

## Status snapshot

> **Updated 2026-12-02** (#127): P1's SPARC client pulls mapping documents. Before that,
> 2026-11-22 (#128): SonarCloud's open Go and workflow findings cleared; CI tools pinned
> through `go.sum`. Before that, 2026-11-19 (#124): P1's SPARC client, and the boundary id SPARC's
> SSPs declare.
> Before that, 2026-11-18 (#122): the first TypeScript, the HUD at `/`, and two web CI gates.
> Before that, 2026-11-16: the pipeline rows moved with #105–#113: Go 1.27, the first
> image (#108), `govulncheck` (#111) and the release pipeline with its CVE baseline (#113).
> Earlier: P0's Go module, key-grammar reference and fixture federation, and P1's
> `internal/tree` (#74).

| Bucket | Current state |
|---|---|
| Application code | **15 packages** — `internal/canonical`, `internal/keys`, `internal/fixtures`, `internal/oscal`, `internal/project`, `internal/tree`, `internal/authz`, `internal/view`, `internal/baseline`, `internal/sparc`, `cmd/genfixtures`, `cmd/oscalprobe`, `cmd/mockserver`, `cmd/baseline`, `cmd/sparcpull` (#38, #36, #49, #61, #74, #76, #79, #113, #120, #124). Since P2-4 (#19), `cmd/horizon` serves the API from the ledger (`serve`, `rebuild`, `ingest`, `mock`), over `internal/api`, `internal/materialise`, `internal/ledger`, `internal/ingest` and `internal/mock`; `horizon/` remains an empty placeholder and the module is rooted at the repository |
| Design docs | **11** (`docs/01`–`docs/10` + `roadmap.md`) — the design of record — plus the tester guide, `docs/testing.md` (#117), which quotes measured responses rather than the contract |
| Machine-readable contracts | **2 owned**, one of them now frozen (`api/openapi.yaml`, #61) — `api/openapi.yaml` (v0 skeleton) and `schemas/sparc-namespace-props.v1.schema.json` (v1, 9 props, namespace `https://sparc.risk-sentinel.org/ns`) — plus **1 consumed**, `sparc:lib/federation/key-grammar.v1.json`, vendored with provenance into `internal/keys/testdata/` |
| Demos | **The HUD** (`web/`, #122): TypeScript and Vite, zero runtime dependencies, served at `/` and drawn entirely from API v0, so it shows whatever OSCAL the server reads. The **4** static design demos (synthetic data, seeded PRNG, no build step) move to `/demo/`; P3 retires them |
| CI workflows | **19 files: 16 workflows and 3 ported reusables** — `web.yml` (S1-7, #122: `npm audit` with dev dependencies, `tsc --strict`, ESLint, `node --test` with coverage floors, build; each with a floor on what it covered), `build-sign-publish.yml` (tag-only release: verify per arch, `production` approval, promote, sign, attest — #113), `govulncheck.yml` (module and canary through one gate, weekly too — #111), `container.yml` (hadolint, then the built image run and asserted: `/healthz`, the refusal rule, the HUD and its policy, the demos, uid 1001, no `/bin/sh` — #108; then Playwright in Chrome against two containers of the image, fixtures and NIST's set, failing on any CSP violation or axe WCAG 2.2 AA finding — S1-11, #122), `secret-scan.yml` (gate + fixture canary), `secret-scan-hdf-emit.yml` and `sonarqube-hdf-emit.yml` (emitters, both fail closed on an unset boundary), `pr-checklist.yml`, `contracts.yml` (OpenAPI, namespace schema, **fixture props**, actionlint, duplication drift), `ci.yml` (Go: fmt, vet, lint, race, coverage and package-count floors), `sonar-pr-findings.yml` (this PR's SonarCloud findings as OHDF, reported not gated — #63), `vendored-contract-freshness.yml` (scheduled; notices when SPARC's key-grammar contract moves and the vendored copy has not — #68), `action-pin-verification.yml` (scheduled and on merges touching workflows; checks each pinned SHA against the version its comment claims — #57), `sbom-and-sca.yml` (source SBOM → SCA gate at CRITICAL → emit — #84), `sca-fixture.yml` (the SCA canary), `ported-workflow-drift.yml` (scheduled; notices when `container-build-sign` moves a ported file). The ported reusables are `sbom-source.yml`, `sca-scan.yml` and `sca-emit-source.yml`, with three composite actions under `.github/actions/` |
| Branch protection | **Active.** Ruleset on `main`: 16 required contexts (the web and container three added 2026-11-19; `Go build, vet, lint, test` added 2026-09-28, #42; the five SBOM/SCA contexts the same day, S1-13), PR required with CODEOWNERS review, signed commits, no force-push, no deletion, bypass **pull request only**. Verified by a direct push being refused, not just by reading the config back. **The repository is public since 2026-09-28**, so two Actions settings sit beside the ruleset: fork-PR workflows need maintainer approval for **all** external contributors, and every action must be pinned to a full commit SHA (`sha_pinning_required`) |
| Secret scanning | **Gate + canary landed.** TruffleHog verified-only, `tests/trufflehog-fixture/` planted and asserted, exclude file scoped to the fixture alone |
| SAST / code scanning | **Sonar wired.** Project `risk-sentinel_sparc-horizon` live (**public since 2026-09-28**; it was private, and counted against the organization's line ceiling), `SONAR_TOKEN` an org secret, emitter converts to HDF and verifies the project resolves before fetching. CodeQL and `golangci-lint` still pending — Phase S1, when Go lands |
| Dependency / SBOM / SCA | **SBOM and SCA wired (#84)**, from ported `container-build-sign` reusables: Syft → CycloneDX, then Grype + Trivy fs gating at CRITICAL against an **empty** `.security/sca-allowlist.yaml`, with a canary that must find a CRITICAL per planted package. **Required since 2026-09-28**, every job in both chains (see the context list). Evidence read back from `sca-source/` on `49579f1` and `2bd56f5`. `go.mod` exists (Go 1.27 since #105, three direct dependencies). `govulncheck` gates every PR (#111): reachable vulnerabilities fail, a canary proves it can, and a weekly run catches new advisories |
| Container | **Built, local only (#108).** Minimal UBI 10 root filesystem (4 Red Hat packages, no shell), builders digest-pinned, uid 1001, 17 MB; serves API v0 over the fixtures plus the HUD demos via `cmd/mockserver`. Trivy and Grype both 0 vulnerabilities on amd64 and arm64 (2026-11-16). The smoke test walks every persona's reachable responses through the image's own file modes (#117). **Release pipeline ready, not yet run** (#113): the first tagged release waits on sparc-iac#856, the Docker Hub repository and `production` reviewers |
| HDF evidence emitted | **Live for secret scanning, stalled for Sonar.** `sparc-iac#715` closed 2026-09-19 and `secret-scan-hdf-emit.yml` has landed a dated object plus the `latest/` alias on every merge since at least 2026-09-22 — `risk-sentinel/<date>/sparc-horizon/trufflehog/`. **`sonarqube-hdf-emit.yml` has failed since 2026-09-24T02:44**, because `main`'s analysis was failing on an organization-wide 50,000-line ceiling (#42): `40718 + 9553 = 50271`, over by 271. **Ceiling cleared 2026-09-28** by making this repository and its Sonar project public — public projects do not count, and the private total fell to 40,791. The stream resumes with the first analysis of `main` after that; until one has emitted and been read back, treat it as stalled. The emit is behaving correctly — it refuses to stamp a new commit onto 02:44's findings rather than misattribute them (#13). **This row said "0 artifacts, blocked on the role" until #42 measured it**, which understated the estate by five days |
| Org inventory (`dev-sec-ops-baseline`) | **Not declared.** `devsecops-inventory-reconciliation` does not see this repo |
| `container-build-sign` consumer list | **Not applicable to the image** (this repository publishes it, S1-9). **A ci-runner consumer since #102**: both Sonar jobs run in `sparc-ci-runner` v0.12.0 by digest (#162), and since #147 so do the Node jobs in `web.yml` and `contracts.yml` (pulled anonymously). container-build-sign's `consumer-watch.yml` finds them in the workflow files. The image ships Go 1.27.4, shellcheck and actionlint since v0.12.0 (container-build-sign#380 closed); since #170 the Go job, both `govulncheck` legs and the workflow lint run in it too, asserting its tools against the repository pins |
| AWS deployment | **None.** No `sparc-iac` module, no emit role, no task definition |
| NIST control coverage (application layer) | **0 documented.** No `docs/compliance/` tree yet |
| Highest-priority next work | **P1, and it is not blocked.** P0 is task-complete. Of its exit criteria, the `sparc-validate` one is **met by measurement** (#122): `sparc#1154` closed 2026-09-30 with `SparcNamespacePropsRule`, and that rule run read-only over the fixtures passes 21 documents and 150 props (`tests/sparc-namespace-rule/`); the OpenAPI review by both owners remains. P1's tree builder landed as #74 and node-scoped authorization as #76, both against the OSCAL fixtures. **P1's SPARC client landed as #124**: `internal/sparc` and `cmd/sparcpull` pull SSP, SAP, SAR and POA&M OSCAL from `/api/v1` (`sparc#1181`, X-13) over HTTPS with a Bearer token and ETags, into a folder the mock serves. It has not been run against a live SPARC; that is the next measurement. **Mapping documents are pulled as of #127**, stored and selected by nothing until P2. Control-id normalisation is not a task (owner, 2026-11-19): OSCAL's `control-id` is the catalog's token. TM-1's remaining two requirements need a signed bundle and the ledger (P2), so the next P1 work is a live pull that returns documents, once the token's account holds a boundary role, then `treereport` over it (#149) |

---

### Landed 2026-09-19

- **Estate onboarding docs.** `issue_rules.md` (ported and de-Railsed — the copy that
  arrived carried `bundle exec rspec`, ActiveRecord migration rules, the wiki
  publishing arc, and SPARC's auth-mode matrix), `Implementation_plan.md`,
  `Developer_Collision_Avoidance_Plan.md`, `CONTRIBUTING.md`, `CLAUDE.md`.
- **Evidence boundary decided: `risk-sentinel`**, and filed as a coordinated
  five-repo pivot — `sparc-iac#715` (hub: IAM, bucket policy, org variable),
  `sparc#1153`, `sparc-validate#400` (+ its 20-repo fleet), `container-build-sign#325`,
  `sparc-horizon#1`. Measured while scoping it: the org variable
  `EVIDENCE_BOUNDARY = sparc` is the single source every producer reads, so the flip
  itself needs no PR in 25 repositories — but **24 hardcoded `|| 'sparc'` fallbacks**
  sit behind it, and `sparc-validate`'s fleet carries the boundary as a *committed*
  value in `.gitlab-variables.yml`, which no GitHub org variable reaches. That second
  one is how the two forges could file evidence under different boundaries with both
  pipelines green.
- **Secret scanning, gate and canary** (S0-1, S0-3). The canary is the load-bearing
  half: without it a regressed scanner and a clean repository are the same artifact.
- **HDF emitter** (S0-2), failing closed on an unset boundary. The reusable's
  `boundary` input is `required` and deliberately undefaulted for this reason, but an
  empty string satisfies `required: true`, so the preflight check lives here.
- **PR machinery** (S0-4, S0-5, S0-6): CODEOWNERS over the security-relevant paths,
  the five-section template, the checklist gate.
- **`contracts.yml`** (S0-7, S0-8) — and it asserts counts rather than exit codes:
  the OpenAPI spec must declare a non-zero path count (11 today), actionlint must find
  workflows to lint, and the namespace schema is checked in **both** directions —
  9 documented prop examples must validate, 8 malformed ones must be rejected.
  Verified locally: 17 passed, 0 failed.
- **Duplication drift guard** — the three copies this repository carries
  (`docs/hud.html` vs `demo/hud.html`, `demo/full-plan.html`'s verbatim demo scripts,
  roadmap phase data in three files) now fail CI when they diverge. All three pass
  against the current tree. **The first axis was then closed outright** — `docs/hud.html`
  deleted in #4, with the diff replaced by a guard against the copy returning.
- **`horizon.zip` dropped** (S0-13) and `*.zip` ignored.

- **Evidence emit proven end to end** (S0-11) on 2026-09-19. The object was read back
  from the bucket rather than inferred from a green job, which matters more here than
  usual: every emit path in the estate carries `continue-on-error: true` on the
  credential step, so a refused write leaves the workflow green *and* reports the step's
  conclusion as `success` through the API. The check that means anything is the
  `upload: … to s3://` line in the log, then the object itself.

  Landed at `risk-sentinel/2026-09-19/sparc-horizon/trufflehog/trufflehog-hdf.json` and
  its `latest/` alias, 3689 bytes each, server-side encrypted with KMS. The payload is
  the one-control execution record — `trufflehog 3.96.0`, the commit, the ref, the run
  id, `findings 0`, tagged `IA-5(7)` and `SA-11` — so a clean scan is recorded as a scan
  that ran, not as an absence.

  Two upstream fixes unblocked it, both in `sparc-iac#719`: the OIDC trust policy was
  corrected (this repository is new enough that GitHub issues it an **immutable
  subject**, `repo:<org>@<id>/<repo>@<id>:…`, which the original pattern did not match),
  and the encryption deny was reverted. That deny returns under `sparc-iac#721` — see
  #10, resolved on this branch, for why the emit would otherwise have started failing
  again.

**Phase S0 is complete.** The last two items closed on 2026-09-19: the compliance directory (#11) and the threat model attestation (#12). The threat model produced eight findings, none marked mitigated — which is the right result for a repository with no application code — and they are carried as named requirements on P1, P2, P4, P6, P7 and S1 rather than as a document nobody reads again. TM-4 goes to `docs/10-risks-decisions.md` as an open phase-0 decision; TM-6 is filed as `sparc#1159`. The attestation was then **re-issued the same day** (#28): #27 fixed what a signature is computed over, which tripped the attestation's own early-staleness trigger for a change to the canonicalisation rule, and produced TM-9. That is the freshness mechanism working on the first occasion it fired, and the reason to prefer a dated attestation over a page that ages quietly. It then fired a **second** time hours later, on #30's normative UUID key grammar — logged rather than re-attested at the time, so r2 read as stale in that area for a day. **#31 settled the cadence and produced r3 on 2026-09-20**, and **the P0-exit checkpoint it promised produced r4 on 2026-09-22** (#64), folding in five firings and adding TM-10 and TM-11 — both measured rather than supposed, and neither reachable by reasoning. That checkpoint also found the interim ledger had not been maintained, which is recorded in the ledger itself rather than corrected quietly. The cadence rule was: while a phase whose deliverables are the contracts the model reasons about is open, a firing is logged in the model's interim staleness ledger and folded in at phase exit, rather than re-attested per merge. The triggers are **not** narrowed, a firing that contradicts a finding re-issues immediately, and the expiry does not reset on a revision. The next checkpoint is **P1 exit**, or any firing that contradicts a finding, which re-issues immediately.

**S0-12 branch protection is active** as of 2026-09-19. Ruleset `main`, enforcement
`active`, copied from `sparc-validate`'s shape with two deliberate departures:

- **bypass `pull_request`, not `always`.** `sparc-validate` grants repository admins
  `always`, which permits a direct push to the protected branch. `pull_request` refuses
  that while still letting the owner merge their own PR — which matters where one person
  authors most changes and self-approval is impossible. Some web UIs will not render the
  bypass-merge button under this mode; the CLI honours it.
- **`required_signatures` added.** Not present on `sparc-validate`. Safe here because
  every commit on `main` already verifies server-side, checked before enabling — turning
  it on against unsigned history would have blocked all work.

Verified by attempting a direct push to `main` and reading the refusal
(`GH013 ... Changes must be made through a pull request`, `7 of 7 required status checks
are expected`), not by reading the configuration back. A protection rule nobody has
tested is a claim.

`delete_branch_on_merge` is now on, matching `sparc-validate`, and the merged
`feature/1` and `feature/4` branches were removed.

**Neither HDF emitter is a required context, deliberately.** Both run on push-to-main
and schedule but never on `pull_request`, so requiring either would leave every PR
waiting on a check that cannot arrive.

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
  and tracked here.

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

## Cross-repository issues

Filed, not done here. Update this table as issues are opened and closed.

**All cross-repo dependencies are filed.** Re-verified 2026-09-22 against the live issue
state rather than against this table.

That re-verification found one gap, which is worth recording as a pattern rather than a
correction. `sparc-iac#715` carried **two** asks — the evidence boundary and the ECS Fargate
deployment — and closed when the first was delivered and proven. The second went with it, and
nothing tracked S2-3 for three days. Nothing was blocked, because Horizon has no image to deploy
yet; the defect is that this table asserted completeness while an ask had quietly stopped
existing. **A closed issue that carried more than one ask is the case to check**, because the
closure is legitimate and the remainder is invisible.

| # | Repository | Ask | Blocks | Issue | Status |
|---|---|---|---|---|---|
| X-1 | `dev-sec-ops-baseline` | Declare `sparc-horizon` in the org inventory and add its coverage declaration under `inputs/`. **Currently an undeclared repository, so `devsecops-inventory-reconciliation` is failing on it today** | S0 exit | [#71](https://github.com/risk-sentinel/dev-sec-ops-baseline/issues/71) | **Filed** 2026-09-19 |
| X-2 | `container-build-sign` → `sparc-iac` | ~~Onboard Horizon as a container-build-sign image~~ — **closed 2026-11-16**: this repository publishes its own image (S1-9). The ECR repository and a tag-scoped publisher role moved to [sparc-iac#856](https://github.com/risk-sentinel/sparc-iac/issues/856). Running the Go jobs on ci-runner waits on [container-build-sign#380](https://github.com/risk-sentinel/container-build-sign/issues/380) | S1-9 | [#326](https://github.com/risk-sentinel/container-build-sign/issues/326) (closed) | **Superseded** 2026-11-16 by sparc-iac#856 |
| X-3 | `sparc-iac` | Emit role `SPARC_HORIZON_EMIT_ARN` scoped `risk-sentinel/*/sparc-horizon/*` | S0-11 | [#715](https://github.com/risk-sentinel/sparc-iac/issues/715) | **Delivered and proven** 2026-09-19 — the first object was read back from the bucket. Required a trust-policy correction for GitHub's immutable subject form (`sparc-iac#719`). Encryption deny returns landed as `sparc-iac#721` |
| X-3a | `sparc-iac` | **ECS Fargate service, task definition, ALB, secrets wiring** for the `HORIZON_*` contract in `docs/08-build-deploy.md`, plus a task role for evidence access distinct from CI's emit role. The signing key wants a platform key service rather than an environment variable — threat model TM-5 shapes the task definition | S2-3 | [`sparc-iac#753`](https://github.com/risk-sentinel/sparc-iac/issues/753) | **Filed 2026-09-22.** Split out of #715, which closed carrying it. Not blocking: Horizon has no image to deploy until S1 |
| X-4 | `sparc` | `sparc-validate` rules rejecting SSP/AR/POA&M documents missing the required namespace props; publish the KSI and 800-53 mapping documents Horizon's axis swap reads; confirm the Delivery API surface Horizon consumes | P0, P1 | [#1154](https://github.com/risk-sentinel/sparc/issues/1154) | **Closed 2026-09-30** (this row read "Filed" until #122). The rules landed in `sparc` as `SparcNamespacePropsRule`, an export gate, not in `sparc-validate`; run over the fixtures they pass (`tests/sparc-namespace-rule/`, 2026-11-18). The mapping documents were re-checked in #127 against `668c56e0`: `/api/v1/control_mappings/:id/export` serves validated `mapping-collection` OSCAL, and `sparcpull` pulls it |
| X-14 | `container-build-sign` | **Make the repository public.** The SonarCloud organization's 50,000-line ceiling counts private and internal projects only, and it is shared; this repository's images are already published to a public registry, so private source protects little. The pre-flight review — history, runners, OIDC trust scope, fork-PR settings — is the owner's | **S1-6, S1-9** | [#342](https://github.com/risk-sentinel/container-build-sign/issues/342) | **Filed** 2026-09-28 for the ceiling, which Horizon going public cleared on its own. **It became blocking the same day:** a public repository cannot call a reusable workflow in an internal one, and both `sbom-source.yml`/`sca-scan.yml` (S1-6) and `build-sign-publish.yml` (S1-9) live here. **Owner decision 2026-09-28: port rather than wait** — S1-6 ported in #84, S1-9 to follow with S1-8. If this lands, the ports retire. The failure is a 0-second run with no jobs and no logs (see `issue_rules.md`). `dev-sec-ops-baseline`, which `secret-scan-hdf-emit.yml` calls, is public and unaffected |
| X-7 | estate-wide | **Evidence boundary pivot to `risk-sentinel`**, filed in unison: [sparc-iac#715](https://github.com/risk-sentinel/sparc-iac/issues/715) (hub — IAM + bucket policy + org variable), [sparc#1153](https://github.com/risk-sentinel/sparc/issues/1153), [sparc-validate#400](https://github.com/risk-sentinel/sparc-validate/issues/400) (+ its 20-repo fleet), [container-build-sign#325](https://github.com/risk-sentinel/container-build-sign/issues/325), [sparc-horizon#1](https://github.com/risk-sentinel/sparc-horizon/issues/1) | S0-11 | see left | **Horizon's leg complete** 2026-09-19 — first producer in the estate writing under `risk-sentinel`, verified from the bucket. The flip was applied before the bucket policy accepted the new prefix, which denied every producer estate-wide while their workflows stayed green (`sparc-iac#719`); the encryption deny returns under `sparc-iac#721`, which #10 prepares for. The rest of the estate's legs are not Horizon's to close |
| X-5 | `sparc-validate` | Execute the first deployment's baselines (ECS Fargate and secrets) against the deployed Horizon service and emit HDF | S2-6 | [#401](https://github.com/risk-sentinel/sparc-validate/issues/401) | **Filed** 2026-09-19 |
| X-6 | `sparc` | Replace the illustrative namespace URI with the registered one, and register the federation namespace UUID the UUIDv5 grammar derives from | P0 | [#1155](https://github.com/risk-sentinel/sparc/issues/1155) | **Delivered 2026-09-21, adopted here in #54.** SPARC had already registered `https://sparc.risk-sentinel.org/ns` (its own, not Horizon's placeholder), so the change belonged here; the federation namespace UUID `9f434272-f796-589b-b972-954790395630` is **derived** from that URI rather than random, so any peer recomputes it. Every fixture identifier regenerated |
| X-8 | `sparc` | **Unblock the 800-53 attribution for the inherited AWS platform layer.** Horizon's component definition imports the AWS Labs service definitions for component identity; their control implementations are keyed to AWS Security Hub control ids, and SPARC already owns the Security Hub to NIST 800-53 rev 5 converter. The blocker is that those definitions import as a document with **zero controls**, so the converter has nothing to map | S0-15 | [#1103](https://github.com/risk-sentinel/sparc/issues/1103) | **Open upstream**, filed 2026-09-03 before Horizon needed it. Recorded here 2026-09-19 because the inherited rows in `docs/compliance/nist-sp800-53-rev5-mapping.md` now depend on it. Horizon must not work around it by authoring the crosswalk locally |
| X-9 | `sparc` | **Deduplication must be scoped by originating party, not by object UUID alone.** UUIDv5 over natural keys is deterministic and its grammar is published, so any peer can compute any boundary's identifiers and claim them. `sparc` owns the federation trust fabric and therefore the dedup semantics | P6, threat model TM-6 | [#1159](https://github.com/risk-sentinel/sparc/issues/1159) | **Filed** 2026-09-19. Horizon scopes its own ingestion on (UUID, originating party) regardless, but cannot fix the fabric's semantics from here |
| X-10 | `sparc` | **Ruby and Python reference implementations of the UUIDv5 key grammar, with shared test vectors.** Horizon specified the grammar normatively and owns the Go reference; Ruby and Python are SPARC's runtimes | P0 | [#1161](https://github.com/risk-sentinel/sparc/issues/1161) | **Delivered 2026-09-21.** Both ports shipped, and **ownership of the shared artifact moved upstream**: `sparc:lib/federation/key-grammar.v1.json` is the source of truth for the field lists, type rules, vectors and dedup rule, and Horizon consumes it (#54). Our `fixtures/key-vectors.v1.json` is deleted. Conformance holds on all **28** vectors and the nine field lists. The one type rule that was not adopted — `family-id` normalisation — was challenged as `sparc#1175` and **fixed upstream in Horizon's favour**; re-vendored in #68 |
| X-11 | `sparc` | **Control identifiers are canonical in the catalog endpoints and raw everywhere else.** `ControlId` (SPARC #852) defines `ac-2.1` as canonical because `control-id` is `TokenDatatype` in six OSCAL schemas, but it reaches only `ksi_catalog` and `control_lookups`. The endpoints that carry identifiers *between* documents do not use it: `evidences` builds control links from raw caller strings, `ssp_control_statements` filters on exact string match, and `catalog_controls.control_id` has a case-sensitive unique index with no normalisation on write | P0, P1 | [#1162](https://github.com/risk-sentinel/sparc/issues/1162) | **Filed** 2026-09-20. Framed as SPARC's own OSCAL conformance, with no Horizon coupling. Horizon canonicalises on ingest regardless — `internal/canonical` accepts every observed spelling and converges them — so this is defensive on both sides rather than a dependency |
| X-12 | `sparc` | **`key-grammar.v1.json` lowercases `family-id` unconditionally**, so a family from a non-NIST authority — `ACM`, `S3`, `EC2` — is normalised into a value that names nothing, exactly as `ACM.1` → `acm.1` would. Horizon holds the vocabulary-scoped rule #37 established, so the same input derives **two different cell identifiers** with neither side erroring | P2 (projection cells) | [`sparc#1175`](https://github.com/risk-sentinel/sparc/issues/1175) | **Filed 2026-09-22. ACCEPTED and merged upstream 2026-09-23 as `1cb999b1`** — `vocabulary-normalisers` is now keyed by vocabulary **and** identifier kind, and the `family-id` type rule is vocabulary-aware. Two new vectors carry `b9691843-…` and `f2a38fbf-…`, exactly what Horizon derived, so the divergence is closed rather than re-specified. **No UUID moved.** Re-vendored here in #68, which also added `vendored-contract-freshness.yml` because the conformance test asserts against the vendored copy and could not have noticed |
| X-13 | `sparc` | **OSCAL export is reachable over `/api/v1` for `cdef_documents` only.** `GET /api/v1/cdef_documents/:slug/export?format=oscal` works, via `OSCAL_EXPORT_FORMATS` and a `validate` flag. The equivalent SSP, SAP, SAR and POA&M endpoints have no `format` branch — they return `JsonExportService`'s internal shape (`{document_name, controls}` for an SSP: no metadata, no parties, no back-matter). The OSCAL exporters all exist and are used by `download_oscal` on the **web** routes, which sit behind session auth with mandatory FIDO2 and OIDC/PIV, so a service account cannot reach them. Party UUIDs are constructed *during* the export, not stored, so they cannot be assembled from other API responses either | **P1** — the SPARC client has no OSCAL to parse without it | [`sparc#1181`](https://github.com/risk-sentinel/sparc/issues/1181) | **Filed 2026-09-23.** Narrow by design: extend the pattern `cdef_documents` already proves, rather than build anything. `sparc#895` (Catalog API had no `Api::V1` surface) is the accepted precedent. Measured in #70 against `origin/main` `bb82c75f`. **Horizon is not blocked meanwhile** — `internal/tree` and `internal/authz` build against the OSCAL fixtures, which carry the parties, `member-of-organizations` and `responsible-parties` the tree joins on |
| X-15 | `sparc` | **The SSP and SAR exports drop what the tree reads:** no `security-sensitivity-level`, an empty `metadata.responsible-parties`, and `import-ap` of `"#"`. Found by the first live pull that returned documents | P1 (live tree has no bindings) | [#1421](https://github.com/risk-sentinel/sparc/issues/1421) | **Filed** 2026-12-03 by the owner. Sensitivity level measured fixed on the live instance the same day; the other two open |
| X-16 | `sparc` | **Export each person party's OIDC identity as `external-ids`** (`scheme` the issuer URL, `id` the subject), so a signed-in user resolves to a party. #16's OIDC task, option (a) | P1 (#156) | [#1422](https://github.com/risk-sentinel/sparc/issues/1422) | **Filed** 2026-12-03; SPARC plans it for its next release |
| X-17 | `sparc` | **Sign OSCAL exports** (detached Ed25519, a published instance key), so ingestion can verify a document before reading its role content. TM-1's first requirement | P1 (TM-1) | [#1423](https://github.com/risk-sentinel/sparc/issues/1423) | **Filed** 2026-12-03; SPARC plans it for its next release |
| X-18 | `dev-sec-ops-baseline` | **`secret-scan-hdf` fails every clean run under hdf 3.8.0:** `scan_receipt.py` writes HDF v2 and `hdf label set` refuses it. Earlier auditor images accepted the call and wrote nothing, so no clean-run receipt has carried labels | S1 evidence (the secret-scan HDF emit) | [#98](https://github.com/risk-sentinel/dev-sec-ops-baseline/issues/98) | **Closed** upstream. v0.12.0 pinned here by #162; the emit has passed on every push to main since (checked 2026-12-04). #172 moves to v0.12.1 |
| X-19 | `container-build-sign` | **shellcheck 0.12.0 warnings in the shared workflows:** SC2336 (`cp -r` → `cp -R`) in `sca-scan.yml` and `iac-scan.yml`, and SC2337 (`… \| grep -q` under `pipefail` can fail on SIGPIPE) in several dry-run and emit workflows. Horizon carried `cp -R` as a marked `PORT(sparc-horizon)` edit until the re-port | S1 (#170) | [#415](https://github.com/risk-sentinel/container-build-sign/issues/415) | **Closed** 2026-12-04 by container-build-sign#416; re-ported under #151 and the `PORT` edit dropped |
| X-20 | `container-build-sign` | **`continue-on-error` on the OIDC credential step in `sca-emit-source.yml`** masks a failed emit as green (TM-7). The stopgap for sparc-iac#719, outlived. Horizon carries the removal as a marked `PORT(sparc-horizon)` edit until the re-port | S1 (#18, TM-7) | [#417](https://github.com/risk-sentinel/container-build-sign/issues/417) | **Filed** 2026-12-04 |
| X-21 | `dev-sec-ops-baseline` | **`continue-on-error` on the OIDC credential step in `secret-scan-hdf.yml`** (checked at v0.12.1) masks a failed secret-scan emit as green (TM-7). Not ported, so Horizon cannot carry an edit; it picks the fix up with the next pin bump | S1 (#18, TM-7) | [#102](https://github.com/risk-sentinel/dev-sec-ops-baseline/issues/102) | **Filed** 2026-12-04 |
| X-22 | `sparc` | **Docker Hub staging-tag cleanup logs in with the legacy `/v2/users/login`**, which refuses organization access tokens; with the estate's new token the cleanup would leave `stage-` tags behind. Releases unaffected. Horizon made the same fix in #179 | S1-9 (#18) | [#1429](https://github.com/risk-sentinel/sparc/issues/1429) | **Filed** 2026-12-04 |
| X-23 | `container-build-sign` | **Same legacy login in two tag-cleanup steps** of `build-sign-publish.yml`; publishes unaffected | S1-9 (#18) | [#420](https://github.com/risk-sentinel/container-build-sign/issues/420) | **Filed** 2026-12-04 |
| X-24 | `sparc-iac` | **The publish role cannot delete ECR staging tags** (`ecr:BatchDeleteImage` refused), so each release leaves its two `stage-` manifests in ECR. Asked for a separate statement on `repository/sparc-horizon` only, or a lifecycle rule on `stage-*` | S1-9 (#18) | [#893](https://github.com/risk-sentinel/sparc-iac/issues/893) | **Filed** 2026-12-04 |
| X-25 | `sparc-iac` | **The ledger's chain head needs an anchor its writer does not control** (TM-4). Asked for a write-once prefix in the artifacts bucket, written by the runtime's task role (#753), not the CI emit role: per-object compliance-mode retention, no retention bypass, readable by audit principals | P2-3 (#19) | [#894](https://github.com/risk-sentinel/sparc-iac/issues/894) | **Filed** 2026-12-04. **Reframed 2026-12-05** (owner): Horizon no longer writes to the bucket; the anchor goes through SPARC (X-32), and #894 asks only for write-once retention on SPARC's storage |
| X-26 | `sparc` | **The SSP export does not carry the boundary's FedRAMP certification type, path and class**, which decide the evidence cadence FedRAMP's Consolidated Rules require. SPARC already holds them (#1390). Asked for four namespace props on SSP `metadata`, additive to v1 | P2 expiry (#19) | [#1431](https://github.com/risk-sentinel/sparc/issues/1431) | **Filed** 2026-12-04 |
| X-27 | `sparc` | **Exported observations carry no `expires` unless the source had one**, so most evidence reads as valid for ever (TM-3). Asked SPARC to set it at export: FedRAMP's timeframe for a classed boundary, otherwise the organization's CA-7 parameter for the system's baseline, recorded in an `expires-basis` prop | P2 expiry (#19) | [#1432](https://github.com/risk-sentinel/sparc/issues/1432) | **Filed** 2026-12-04 |
| X-28 | `container-build-sign` | **`sca-scan.yml` still downloads hdf itself** (`HDF_CLI_VERSION`, `hdf-install`), the last shared workflow to, against #378's single delivery channel; and its Grype and Trivy labels are not read back, nor do they carry the `github=` external ID the Sonar emit now writes. Horizon's copy is a port, so it waits | #102 | [#427](https://github.com/risk-sentinel/container-build-sign/issues/427) | **Resolved** 2026-12-05 (container-build-sign #430, #431); re-ported in #102. Filed 2026-12-04 |
| X-29 | `container-build-sign` | **The canonical Sonar emit labels `commit=<sha>` on whatever analysis is latest**, which on a push is usually the previous commit's: mislabelled evidence that the label read-back confirms. Asked it to wait for the analysis of the pushed commit, or fail. Horizon adopts the canonical copy unchanged | #102 | [#428](https://github.com/risk-sentinel/container-build-sign/issues/428) | **Resolved** 2026-12-05 (container-build-sign #430, #431); re-ported in #102. Filed 2026-12-04 |
| X-30 | `container-build-sign` | **The canonical Sonar emit prints the evidence bucket's name in clear**: it reads a repository variable, which Actions does not mask, so the name appears in public run logs. Asked for it to be read from a secret or masked. Carried forward from #102 | #102 | [#429](https://github.com/risk-sentinel/container-build-sign/issues/429) | **Resolved** 2026-12-05 (container-build-sign #430, #431); re-ported in #102. Filed 2026-12-05 |
| X-31 | `sparc` | **An OSCAL export revision's bytes cannot be fetched again**: exports are rendered on request, so the ledger's digest can show that a document changed but cannot replay what Horizon read. Asked SPARC to keep each revision's exact bytes, retrievable by document UUID, write-once where the deployment enables it, as #680 and #686 do for evidence artifacts | P2-3, P2-4 (#19) | [#1434](https://github.com/risk-sentinel/sparc/issues/1434) | **Filed** 2026-12-05 |
| X-32 | `sparc` | **The ledger's chain head needs an anchor Horizon does not control (TM-4)**, reached without a cloud SDK in Horizon. Asked SPARC for an endpoint that stores a consumer's head write-once and returns its URI, refuses a conflicting head at the same sequence number, and is reachable with a token scoped to that endpoint alone | P2-3 (#19) | [#1435](https://github.com/risk-sentinel/sparc/issues/1435) | **Filed** 2026-12-05 |
| X-33 | `container-build-sign` | **`sca-scan.yml` prints no `hdf version`**, since #427 moved it into `sparc-ci-runner`: nothing in the SCA run's log says which hdf converted the evidence, against #378's adoption criterion. Asked for a version step like the canonical Sonar emit's, or the version in the provenance record. Carried forward from #102 | #102 | [#432](https://github.com/risk-sentinel/container-build-sign/issues/432) | **Filed** 2026-12-05 |
| X-34 | `sparc` | **Sign-in parity: SPARC as an OIDC provider for estate applications** (Sign in with SPARC). Horizon can verify only OIDC on its own, and SPARC exports only OIDC subjects (#1422), so PIV, LDAP and local users have no way in; local and FIDO2 credentials exist only in SPARC. With SPARC issuing an ID token whose `sub` is `users.uuid`, already the party uuid, every SPARC method works in Horizon through one OIDC client. Owner decision 2026-12-05 | #191 | [#1436](https://github.com/risk-sentinel/sparc/issues/1436) | **Filed** 2026-12-05 |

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
