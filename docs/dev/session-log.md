# SPARC-Horizon Session Log

Continuity record for work in progress. Companion to the beads board, which holds work items and cross-repo dependencies,
to [`security_baseline.md`](security_baseline.md), which holds the baseline and
sequencing, and to [`issue_rules.md`](issue_rules.md), which holds the workflow.

**Last updated:** 2026-12-13 (#203, Node 26). (**File created** 2026-09-20 under #33. Restores were costing a
reconstruction — six queries to re-derive branch state, merge status, phase position, and
upstream blockers — and the part that no query answers is work that stopped half-done before
it reached a commit.)

---

## What belongs here

GitHub is authoritative for everything it can express. This file holds only what it
structurally cannot.

| Goes in | Stays out |
|---|---|
| The exact stopping point of unpushed work: branch, what is uncommitted, the next command | Task or phase status — the epic's checkboxes are authoritative |
| Alternatives rejected that reached no PR body and no issue | Verification-gate measurements — the PR body's `## Verified by CI` holds these |
| Upstream blocker checks, with the date checked | Anything already on a beads card or in `security_baseline.md` |
| The recommended next slice, and why the others are blocked | Design rationale — that belongs in `docs/01`–`docs/10` |

**If GitHub can answer it, it does not go here.** Without that rule this file becomes a fourth
copy of the roadmap, and the repository already carries three duplication axes it would rather
not have.

The guardrail on account-specific identifiers applies to this file exactly as it applies to
commit, PR and issue text: no account numbers, ARNs, registry URIs, resource IDs or regions.

## How it is kept

Newest entry first, so a restore reads the top of the file and stops. One entry per session that
touched the repository, headed with the date, the issue numbers, and the branch.

**A rolling window, not an archive.** Roughly the last ten entries are kept; older ones are
trimmed. Git history already holds them and is the record of account. The file staying short
enough to read in full is the only property that makes it useful.

Updated in the same PR as the work it describes — `issue_rules.md` step 8. A continuity record
that updates out of band goes stale unnoticed, which is the failure this file exists to prevent.

---

## 2026-12-13 — #203 (Node 26, card p2i) — `feature/203_node_26`

**In flight:** the branch until the PR opens; card p2i holds the plan and the measurements. The PR closes #203 and supersedes Dependabot #198, whose `@types/node` 26.6.12 change it carries line for line.

**Chosen here (owner, 2026-12-13):** UBI's newest `nodejs-26-minimal` (built 2026-12-10) ships Node 26.13.1; the runner ships 26.15.0. Rather than let the image build on a Node CI never ran, the web stage installs the nodejs.org tarball on the pinned UBI builder, sha256-pinned per architecture, and a `contracts.yml` step holds `ARG NODE_VERSION` to `web/.node-version`.

**Rejected:** UBI's Node 26 image a patch behind (a loosened match); waiting for Red Hat's 26.15 (timing not ours); the official `node` Debian image (a base-provenance change for the build).

---

## 2026-12-13 — #203 (Go 1.27.5, card 57i) — `feature/203_go_1275`

**In flight:** the branch until the PR opens; card 57i holds the plan and the measurements. **After the merge:** merge `main` into #202 and the Dependabot PRs (#196, #197, #199), whose `govulncheck (module)` is red until then.

**Chosen here (owner, 2026-12-13):** sparc-ci-runner v0.13.0 moves Node 24.22.3 to 26.15.0 as well as Go 1.27.4 to 1.27.5. Only the workflows that use the runner for Go move here (`ci`, `govulncheck`, both Sonar workflows, `container`). `web.yml` and `contracts.yml` stay on v0.12.0 until the Node 26 card (p2i) moves them with `web/.node-version`, since their Node agreement steps would fail on 26. The ported `sca-scan.yml` follows upstream. So #203 stays open after this PR.

---

## 2026-12-12 — #19 (P2-5, KSI axis) — `feature/19_ksi_axis`

**In flight:** the branch until the PR opens. The card (P2-5, under the P2 card) holds the plan and the owner's rulings. `govulncheck (module)` was red on every PR until #204 moved CI to Go 1.27.5; `main` was merged in on 2026-12-13.

**Chosen here:**
- **One cell function serves both axes.** The heat files each assessment under the columns an axis gives it, and the rollup does not know which axis it is on. A test holds the two axes equal under a crosswalk that places every control under its own family.
- **The crosswalk is in every boundary's export.** Every KSI answer is placed through it, and the recompute audit can only reproduce what the exports carry. So it is served to anyone who can see any boundary, like a shared component definition. It is FedRAMP's and says nothing about a boundary.
- **409 for an axis the documents cannot draw.** It does not depend on the node, so it tells a caller nothing the 404 rule hides.
- **`offAxis` counts controls from every authority.** On the KSI axis an AWS Security Hub id is off it for the same reason it is off the 800-53 axis: no indicator names it.
- **The whole crosswalk, not a per-set extract.** The design said to extract the entries for the controls each set implements. SPARC exports all 558, and filtering them would be a Horizon invention, so both sets carry all of them.

**Open for the owner:** the committed fixtures have never drawn a `watch` cell on either axis. A watch needs a pass ratio from 0.85 to 0.95, so at least seven controls in one cell, and no fixture cell holds that many. The KSI test there asks for every state the 800-53 axis draws. The scale set draws all four.

**Rejected:**
- go-oscal's `MappingCollection` type. It cannot decode SPARC's array-shaped `mappings` (docs/dev/go-oscal-mapping-collection-mappings.md).
- A base control's themes for an enhancement the crosswalk does not name. FedRAMP lists enhancements explicitly, so inheriting them would be a mapping nobody made.

---

## 2026-12-09 — #19 (P2-6, performance gate) — `feature/19_perf_gate`

**In flight:** the branch until the PR opens; the card (P2-6, under the P2 card) holds the plan and the measurements. **After the merge:** add `Performance gate (heat p95)` to ruleset 23700346 (the owner's action), as with the audit checks.

**Owner ruling, 2026-12-09 (what "10,000 controls" means):** control responses in one small boundary, not controls across a federation. A Moderate boundary is about 650 control parts (parents plus enhancements), High about 1,045; a small production boundary has 600-800 components; component controls times components, plus the system level, is about 10,000.

**Chosen here:**
- **The tiers are the boundary and the nodes above it.** The plan split boundary from system, but a system node has no heat: it is a row in its boundary's. Found by the first run, which the gate failed loudly with 404s.
- **The gate checks each heat's rows against the tree**, outside the timed span, so a fast 200 with an empty body cannot pass.

**Rejected:**
- A second, scale-only generator. One generator with a `Shape` keeps one source of OSCAL shape; the default shape's output is unchanged byte for byte.
- Serving the scale set at today's date. The evidence would expire a little more every day and the gate would drift toward an all-red set; it serves at the generator's base date instead.

**Measured locally, 2026-12-09:** p95 is 1.5 ms (stored) and 4.2 ms (live) for the boundary, against the image. The margin is wide, so a regression would have to be large to trip it; the gate's value is catching that, and the recompute audit over the same set.

---

## 2026-12-05 — #19 (P2-4b, `cmd/horizon`) — `feature/19_horizon_serve`

**In flight:** nothing unpushed once the PR is open. **After the merge:**
- **Ruleset:** add `Recompute audit (ledger)` to ruleset 23700346, as was done for the other two audit checks. That is 25 required checks, and it is the owner's action.
- **Host networking:** the ledger entry runs `serve` with `--network host` on `127.0.0.1`. That could not be exercised locally, because macOS Docker Desktop does not share the container's loopback with the host. The first CI run is the proof.

**Owner decision, 2026-12-05 (authentication parity):** sign-in goes through SPARC as an OIDC provider (sparc#1436, Horizon #191, X-34). The agency IdP directly (S2-4) stays as a second issuer. Until #191, `serve` refuses non-loopback addresses and a configured issuer.

**Chosen here:**
- **`ingest` attributes grants against the ledger's replayed `grant-changed` entries**, because an edit in place leaves no earlier copy. It cannot see a repointed party, since the ledger does not record `external-ids`; `sparcpull` can.
- **The audit sets an export's `ledger` member aside after checking its shape**, rather than recomputing it. It is provenance, not a projection.

**Rejected:**
- Copying the source folder into a managed one, so ingest could reuse sparcpull's puller. The puller's names are per SPARC kind, and it has no component definitions, which the chains need.
- Keeping `cmd/mockserver` as the package. `cmd/horizon` cannot import a main package, so the mock moved to `internal/mock`.

---

## 2026-12-05 — #19 (P2-4a, materialisation) — `feature/19_materialise`

**In flight:** nothing unpushed once the PR is open. **Next is P2-4b:** `cmd/horizon` (`serve`, `rebuild`, `ingest -dir`, `mock`), the image entrypoint, the ledger head on exports and as a header, and a third `Recompute audit` matrix entry. All owner-approved on #19 (comment 7431854284).

**Design choice made here:** invalidation is by **dependency digest**, not by walking edges. Each stored answer is keyed by the SHA-256 over its node's dependency documents (`view.Dependencies`: the exports of the boundaries under the node, plus everything they inherit from). The rejected alternative was an explicit graph of ancestry and inheritance edges kept beside the engine. It would need updating whenever the engine learns a new input, and it would go stale silently. Assessment plans are not dependencies: they only place an assessment-results document, and placement shows up as a change to the export list.

**Owner question, 2026-12-05, since decided (see the P2-4b entry):** does Horizon mirror SPARC's authentication methods? The first answer given was no. Horizon binds roles through party `external-ids`, and SPARC exports only OIDC subjects (sparc#1422). PIV would need SPARC to export a PIV identity. Local, LDAP, GitHub and GitLab are left out by design. The decision is pending with the owner.

---

## 2026-12-05 — #102 (SCA re-port, Sonar re-sync) — `feature/102_sca_resync`

**In flight:** nothing unpushed once the PR is open. **After the merge**, check the first `main` runs:
- `SBOM + SCA`: `Scan + reconcile` runs in `sparc-ci-runner` (anonymous pull). Grype and Trivy are labelled and read back, and the emit lands under `<boundary>/<date>/sparc-horizon/sca-source/`. The bucket name appears in no log line.
- `SonarQube HDF emit`: the `commit` label is the revision SonarCloud analysed. Its line reads `Emitted to <boundary>/…` with no bucket.

**Owner decision, 2026-12-05:** "land 102". The pull-request container jobs stay anonymous (decision of 2026-12-04), so upstream's new `credentials` on `sca-scan.yml`'s container is a `PORT(sparc-horizon)` removal. Upstream converged on two of `sca-emit-source.yml`'s PORT edits (the bucket as a secret, no `continue-on-error`), so those markers are gone.

**Done-when item 1 (`hdf version 3.8.0` in every hdf-using job's log):** the SCA path prints no `hdf version`. Upstream doesn't either, and adding it here would be a new PORT edit. The job runs the same `sparc-ci-runner` digest whose Sonar emit logs `hdf version 3.8.0`. An upstream issue asking `sca-scan.yml` to log it is worth filing, with owner approval.

**Rejected:** keeping `hdf-install` as an unused ported file. Nothing calls it, and the drift check would keep watching it for nothing.

**Upstream, checked 2026-12-05:** container-build-sign `main` at `b03aab16` (#430, #431 merged; #427, #428, #429 closed as completed).

---

## 2026-12-05 — #19 (P2-3, the ledger) — `feature/19_ledger`

**In flight:** nothing unpushed once the PR is open. **After the merge:** nothing runs the ledger in CI beyond `go test`; the first real run is an operator's `sparcpull -ledger`. Its last line should read `ledger <id> at entry N, head <hash>`.

**Owner decisions, 2026-12-05:** the anchor goes through SPARC (sparc#1435), not into the bucket from Horizon. Document bytes are referenced by digest, not stored in the ledger, the way OSCAL back-matter references a resource. Replay of history needs sparc#1434, because the same document UUID can render to different bytes. In-house JCS. `sparcpull -ledger` now. The owner will get sparc#1434 and #1435 prioritised. sparc-iac#894 was corrected by comment.

**Rejected:**
- A `blobs` table holding every document's bytes. The owner chose references, and SPARC already versions content (#680, #686) through ActiveStorage, which works on any cloud.
- Horizon writing the head to S3. It would put a cloud SDK in the service.
- `gowebpki/jcs`. The ledger needs only integers, strings, booleans, arrays and objects, and refusing fractions keeps the in-house code small enough to check by reading.
- `go build -o /dev/null` in the TM-2 test. gosec G204 flags it; `go vet` with literal arguments type-checks the same way.

**Attribution rule chosen here:** grant changes are attributed against what the ledger last recorded, not against the folder. A new ledger over an existing folder records every grant as added, although the log reports none. A folder copy whose digest is not the ledger's refuses, rather than guessing.

**Upstream, checked 2026-12-05:** sparc `main` at `e82b555a`. Evidence artifacts are versioned at `/api/v1/artifacts/versions/:uuid` (#680), but document exports are rendered per request, which is what sparc#1434 asks to change.

---

## 2026-12-04 — #102 (fleet HDF adoption) — `feature/102_hdf_fleet_adoption`

**In flight:** nothing unpushed once the PR is open. **After the merge:** the Sonar emit runs on `main` for the first time as the canonical copy. Confirm in that run:
- `hdf version` reports 3.8.0;
- the project key is verified;
- every label and the `github=` external ID read back;
- `hdf validate --type results` passes;
- the object lands at `risk-sentinel/<date>/sparc-horizon/sonarqube/` and `latest/`.

The bucket now comes from the `EVIDENCE_BUCKET` variable, not the `COMPLIANCE_S3_BUCKET` secret, and their equality could not be checked from here. #102 stays open for the `sca-scan.yml` re-port (container-build-sign#427).

**Owner decisions, 2026-12-04:** #102 goes ahead of P2-3. Image-pull credentials go on every `sparc-ci-runner` job **that a fork PR never pulls** (the Sonar emit, PR findings, the recompute audit); the five PR-time container jobs stay anonymous, because empty credentials fail a fork PR before the job starts (#148). Both container-build-sign issues filed.

**Rejected:** editing the canonical emit to keep our old "wait for an analysis on `main`" step. It would be drift that `check` flags. It also never pinned the commit, so it did not fix what container-build-sign#428 describes.

**Upstream, checked 2026-12-04:** container-build-sign `main` at `e82a4b5` (#426 merged); `pin.env` at sparc-ci-runner v0.12.0, the digest Horizon uses. dev-sec-ops-baseline v0.12.2 still has `continue-on-error` on the secret-scan credential step (X-21, its #102).

---

## 2026-12-04 — #19 (P2-2, recompute audit) — `feature/19_recompute_audit`

**In flight:** nothing unpushed once the PR is open. **After CI is green on this PR:** add `Recompute audit (fixtures)` and `Recompute audit (NIST)` to the `main` ruleset, for 24 required checks (owner-approved 2026-12-04).

**Owner decisions, 2026-12-04:** "alone" means the union of exports (option A). Per-boundary would need a provider's documents in a leveraging boundary's export, which breaks the 404 rule. Component definitions are added to the export when the audit shows they are needed, which it did on its first run.

**Rejected:**
- Steps inside the existing smoke job. A step is not a check, and the two corpora should fail separately.
- Go on the hosted runner. Its version is not pinned, so the audit is built in `sparc-ci-runner` by digest instead.
- An independent second engine. The claim is about inputs, not arithmetic, and the engine's table tests carry correctness.
- More fixture personas so the image audit reaches all seven boundaries. That would change the goldens, the HUD picker and the smoke count. `internal/audit`'s own test derives a persona per role holder and covers all seven, which closes the gap without that churn.

**Measured:**
- Fixtures: 3 personas, 3 boundaries, 10 documents, 7 dates, 17 nodes, 98 cells, 15 chains, 358 answers compared.
- NIST: 1 persona, 1 boundary, 3 documents, 4 dates, 2 nodes, 4 cells, 1 chain, 23 answers.
- Against the built image, both passed. A wrong `-role-alias` failed it loudly.
- The three planted divergences (a tampered cell, an export missing documents, altered bytes) are each reported.

---

## 2026-12-04 — #19 (P2-1, engine inputs) — `feature/19_engine_inputs`

**In flight:** nothing unpushed once the PR is open. **Next: P2-2**, the recompute audit as a required check (a CI workflow change, so plan first).

**Owner decisions, 2026-12-04:** P2 is planned in six slices, posted on #19 as the plan of record. S1 (#18) is closed with follow-ups #183 and #184. Also decided: `modernc.org/sqlite`; FIPS 199 weights as configuration (3/2/1 default); `cmd/horizon` gets `serve` and `rebuild` in P2-4; the TM-4 anchor goes in the evidence bucket (sparc-iac#894).

On evidence with no `expires`, the owner chose FedRAMP's published cadence for classed systems, and the organization's parameter by baseline for the rest. That is filed as sparc#1431 (the class on SSP metadata) and sparc#1432 (SPARC sets `expires`, with an `expires-basis` prop).

**Re-scoped:** P2-1 as planned included the expiry derivation. It moved to its own slice, **P2-1b**, because its inputs are prop names sparc#1431 has not settled, and because it rewords TM-3, which re-issues the threat model. Building it on guessed names would mean renaming them in the v1 namespace contract, which is additive only.

**Rejected:**
- Naming the provider in an inherited control's reason. The provider may be outside the caller's tree, and the 404 rule forbids disclosing it. The leveraging SSP's leveraged authorizations already say who it is.
- Propagating a provider's blocker into the leveraging boundary. It belongs to P6's blast radius; here it would let one boundary turn another red.
- Serving `CellEvidence`. A provider's half needs filtering by the 404 rule first (P2-4).

**Measured:** only the IA goldens changed (6 updated, 2 new cell goldens), all through Identity Services' failing ia-5. No OSCAL fixture and no chain golden changed.

**Upstream, checked 2026-12-04:** sparc#1425 (signed exports, `external-ids`) is merged to sparc `main`, the 1.17.x line, but is in no release yet. Latest is v1.17.11; v2.0.0 is not `main`'s line. The live check of TM-1's signature verification waits for the next 1.17.x release.

---

## 2026-12-04 — #18 (wiki) — `feature/18_wiki`

**In flight:** nothing unpushed once the PR is open. **Before the merge, owner: create the wiki's first page** (Wiki → Create the first page → Save, any content). GitHub creates `sparc-horizon.wiki.git` only then (checked: `Repository not found`), and `publish-wiki.yml` checks it out. The first sync replaces that page. Then P2 (#19).

**Owner decisions, 2026-12-04:** the wiki plan as proposed (eight pages, sparc's publish workflow). The Docker Hub overview is set by hand: text handed over in the PR, not kept in the repository.

**Measured:** 56 links across 9 pages resolve (wiki pages and anchors, repository paths and anchors on `main`); the checker was shown failing on three planted bad links. External links return 200. Private vulnerability reporting is enabled, which the Security page names. Every command on the pages was run against v0.1.1 in #181, or is the tester guide's.

**Rejected:** copying the design docs into the wiki (a fourth copy; the repository already carries three duplication axes); a link-check CI job (offered as a follow-up, not built, to keep this to the approved plan).

**Mirrored, owed since #165:** `demo/full-plan.html`'s Release paragraph had not been updated for the CLIs, FIPS and release notes; one sentence added.

---

## 2026-12-04 — #18 (v0.1.1 released, README quick start) — `feature/18_readme_quickstart`

**In flight:** nothing unpushed once the PR is open. **Next: the wiki** (`wiki/` source and `publish-wiki.yml`, as `sparc` does), owner-approved; then P2 (#19).

**v0.1.1 released and verified** (run 47422830375, tag on `87b1e87`), independently of CI from an empty directory with cosign v3.1.4: Docker Hub `v0.1.1`, `v0.1`, `v0` at `sha256:5bded740…`, signature and CycloneDX attestation verify (1,875 components); the workflow verified both in ECR as well (no AWS credentials here to repeat it). The release has 33 assets; `SHA256SUMS` signature OK, 20/20 checksums, 10/10 binary bundles; image and darwin/arm64 CLI report `v0.1.1`, commit `87b1e87`, `fips140 mode: enabled`. `latest` did not move. #165's done-when, S1-9, S1-10 and S1's published-image exit criterion are met (#18 updated).

**Still open for the owner:** Docker Hub `latest` still points at the incomplete v0.1.0 (`sha256:8ad3df29…`), against the policy; delete it, and decide on `v0.1.0`. ECR keeps `v0.1.0` unsigned and the staging manifests until sparc-iac#893.

**Owner, 2026-12-04:** container-build-sign has already landed the `/v2/auth/token` change (#420); sparc stays as it is (#1429) and is at parity. No correction posted on either: the shared Docker Hub secret is a personal token for user `risksentinel` again, which holds a Team seat in `risksentinelorg`, so both login endpoints work and nothing needs rotating. The rate-limit header check could not be run (the token is not available locally); the Team limits are inferred from the seat, not measured.

**README quick start:** written after the release and run against it: `cosign verify` by tag, `docker run` + `curl` (HUD 200, `/v1/tree` 200), `verify-blob` + `shasum -c --ignore-missing`, `-version`, the `sparcpull` flags, `treereport` on `fixtures/` (exit 0).

---

## 2026-12-04 — #18 (v0.1.1) — `feature/18_release_v0_1_1`

**In flight:** nothing unpushed once the PR is open. **Then the owner tags `v0.1.1`** from the merged `main` and approves `production`. Do not re-tag `v0.1.0`: its ECR tag exists and ECR tags are immutable, so a rebuild cannot be pushed under it.

**What v0.1.0 left behind (run 47409161793, four attempts):** Docker Hub `v0.1.0`, `v0.1`, `v0` and `latest` at `sha256:8ad3df29…`, signed (cosign verify passes) but with no SBOM attestation; ECR `sparc-horizon:v0.1.0`, unsigned; no GitHub release, CLI assets or `SHA256SUMS`. **Owner to decide:** delete Docker Hub `latest` (against policy) and whether to keep `v0.1.0`. v0.1.1 moves `v0.1` and `v0`.

**Why it took four attempts, in order:**
1. Docker Hub token scope: the estate's new organization access token (from `risksentinelorg`) cannot push to `risksentinel/*`, a **user** namespace; an org token reaches only its own org's namespace. Reads worked because the repository is public. Owner replaced it with a personal access token for user `risksentinel`.
2. Secret visibility: `gh secret set --org` defaults to `--visibility private`, which drops a public repository. Re-shared with sparc-horizon.
3. Two workflow defects Horizon had and **sparc had already fixed**: no `flavor: latest=false` (sparc#1359), so `latest` moved; and the ECR reference passed as a job output, which GitHub drops when it contains a secret, so ECR signing got `@sha256:…`. Both now as sparc does them. The release workflow was modelled on sparc's in #113 but not reconciled with it line by line, and dry runs stop before these steps.

**Compared with sparc's `build-sign-publish.yml` (owner asked):** nothing else is a defect. Not adopted, by choice: sparc's VEX vulnerability attestation (sparc#917, fits #174 later) and its sparc-iac pin-bump issue (useful from S2).

**Docker Hub structure, open:** a Team plan needs an organization, and an organization cannot take the namespace `risksentinel` (the user's). The user is a member of `risksentinelorg`; whether its seat gives it Team pull limits is to be measured with the rate-limit header. Anonymous pulls are 100 per hour per IP (measured), and some CI `container:` pulls of `sparc-ci-runner` are anonymous. Converting the user into an organization is the long-term option; irreversible, and container-build-sign's call as much as Horizon's.

---

## 2026-12-04 — #18 (Docker Hub auth, release notes) — `feature/18_hub_auth_release_notes`

**In flight:** nothing unpushed once the PR is open. **Then: delete and re-create `v0.1.0` on the merge commit.** The first `v0.1.0` (on `a65368b`) stopped in `prepare`; nothing was built, pushed or released. A tag push runs the workflow file at the tagged commit, so the fix only takes effect on a new tag. Re-using the name is safe because nothing under it was published:
`git tag -d v0.1.0 && git push origin :refs/tags/v0.1.0`, then `git tag -s v0.1.0 -m v0.1.0 && git push origin v0.1.0` from the merged `main`.

**Why v0.1.0 failed:** `DOCKERHUB_TOKEN` and `DOCKERHUB_USERNAME` (org secrets) were replaced at 18:02–18:03Z, with the plan upgrade. Registry pulls kept working; the preflight's `POST /v2/users/login` returned no token. That legacy endpoint takes only a user's password or personal access token; Docker's `/v2/auth/token` also takes organization access tokens. Both Hub API logins (preflight, staging-tag cleanup) now use it, with the body built by `jq`. **Owner to confirm:** for an organization token, `DOCKERHUB_USERNAME` is the organization name, and the token's scope covers `sparc-horizon` (created 19:08Z), with delete for the staging-tag cleanup. sparc and container-build-sign call the same legacy endpoint with the same secrets, only in tag-cleanup steps, so their releases are unaffected: filed as sparc#1429 (X-22) and container-build-sign#420 (X-23).

**Owner decisions, 2026-12-04:** curated release notes per release in `docs/releases/`, required by `prepare` and placed at the top of the release body; v0.1.0 ships with them. A wiki follows in its own PR (`wiki/` source and `publish-wiki.yml`, as `sparc` does), with Getting Started holding the quick starts.

---

## 2026-12-04 — #18 (v0.1.0 release prep) — `feature/18_release_prep`

**In flight:** nothing unpushed once the PR is open. **Next, after it merges: the owner pushes a signed `v0.1.0` tag** (`git tag -s v0.1.0 -m v0.1.0 && git push origin v0.1.0`) and approves `production`. That release is the only end-to-end proof for #165, S1-9 and S1-10, and S1's signing exit criterion. Then verify the assets from a clean machine.

**Release prerequisites, all checked 2026-12-04:** `SPARC_HORIZON_PUBLISH_ARN` is an org secret visible to sparc-horizon only (set 18:59:47Z by the owner from `terraform output -raw`, never printed). `ECR_REGISTRY`, `AWS_REGION`, `DOCKERHUB_USERNAME`, `DOCKERHUB_TOKEN` are org secrets visible here. sparc-iac#856 is closed, ECR repository `sparc-horizon`. Docker Hub `risksentinel/sparc-horizon` created 19:08:12Z, public. `production` exists (v* tags, one reviewer).

**Corrected mid-session:** I first reported the publish ARN invisible to this repository. The org-secrets list I read had exactly 30 names, the API's default page; the secret was on page 2 of 52. Lists are now read with `--paginate`.

**Owner decision, 2026-12-04:** the Docker Hub repository is `risksentinel/sparc-horizon`, matching ECR, the GitHub repository and the signing identity. A `risksentinel/horizon` repository was also created that day (public, empty); it is unused and can be deleted. `SPARC_HORIZON_EMIT_ARN` is still a repository secret; moving it to org level needs the repository copy deleted, or it shadows the org one.

---

## 2026-12-04 — #165 — `feature/165_signed_binaries_fips`

**In flight:** nothing unpushed once the PR is open. Owner: review and merge. **Signing and attaching are provable only by the first real release**, which waits on sparc-iac#856; the PR's dry run proves everything before the approval.

**Owner decisions, 2026-12-04:** container-build-sign manages only the shared images, so Horizon owns its publication, and `build-sign-publish.yml` may differ from `sparc`'s. FIPS 140-3 is the direction, pinned to `GOFIPS140=v1.0.0` (the version, not the `certified` alias). Horizon manages the binaries' supply-chain coverage. Plan approved as proposed, with `-version`. The CodeQL canary was made the 22nd required check.

**Measured before writing:** under `GOFIPS140=v1.0.0`, `go test ./...` passes with the default `fips140=on`; under `fips140=only`, 8 packages panic on `crypto/sha1: use of SHA-1 is not allowed in FIPS 140-only mode`, from `uuid.NewSHA1` (UUIDv5). So `on`. Every binary's only cryptography is the standard library's. Trivy `rootfs` inventories Go binaries (`gobinary`, 3 and 7 modules).

**Open:** confirm CMVP certificate #5247 at NIST before SC-13 leaves `partial`. `csrc.nist.gov` returned 503 on 2026-12-04, twice; the number comes from secondary sources only.

**Rejected:**
- Building the binaries with `setup-go` on the runner. The `Dockerfile`'s `cli` target uses the image's pinned Go digest, `GOFIPS140` and flags, so the CLIs and the service cannot drift apart.
- One SBOM per platform covering both commands. The issue asks for one per binary; a matrix of five jobs with two Syft calls each gives that with the image's Syft.
- Apple notarization and Authenticode. Out of scope; `docs/08` says what operators see without them.

---

## 2026-12-04 — #18 (scanner canaries) — `feature/18_scanner_canaries`

**In flight:** nothing unpushed once the PR is open. Owner: review and merge. **`CodeQL canary` is a new check, not yet required**; add it to the ruleset once it reports on `main` (S1-13 pattern). The other three canaries are steps in jobs already required.

**Owner decision, 2026-12-04:** CodeQL is proven by a side-run with `upload: never` over a planted fixture, falling back to an API assertion on default setup's analyses if `codeql-action` refuses to run beside default setup. Whether it does is measured by this PR's first run.

**Measured before writing:** each plant tripped its scanner in the scratchpad, and each new CI step was run both ways (gosec: plant reported → pass, plant fixed → fail; hadolint: canary → pass, the real `Dockerfile` → fail; Trivy: planted image → pass, the real image's report → fail). `trivy fs` and `grype dir:` over `tests/` find 0 packages, so the fixtures cannot reach the SCA gate.

**Post-#175, open:** `SonarQube HDF emit` and `Secret scan HDF emit` failed on `257d40b`, twice, on **Docker Hub's pull limit** for the account both jobs authenticate with ("Docker Personal"), pulling `sparc-ci-runner` and `sparc-auditor`. Not TM-7: the Sonar job never reached the credential step. Both passed on re-run the same day. **Resolved, owner, 2026-12-04:** the Docker Hub plan was upgraded, so the required checks that pull `sparc-ci-runner` no longer share a Personal-tier pull limit.

**Found by this PR's first run (all red, all fixed here):**
- **GitHub runs `run:` steps as `bash -e`.** `set -uo pipefail` does not turn `-e` off, so capturing an expected non-zero exit with `out=$(…); rc=$?` kills the step first. Both the gosec and hadolint canaries failed that way; the local two-way tests had run the extracted scripts without `-e`. Fixed with `|| rc=$?`, and re-tested under `bash -e`.
- **The CodeQL side-run is accepted beside default setup** (`upload: never`), answering the open question. But it extracted nothing from `.codeql-canary-src/`: the JavaScript extractor skips dot-directories. The repo is now checked out into `repo/` and the canary sits in `codeql-canary-src/`. The rule count read `tool.driver.rules`; CodeQL lists rules under `tool.extensions`.
- **SonarCloud never read `sonar-project.properties`.** Automatic analysis reads `.sonarcloud.properties` only, so `tests/**`, `demo/**` and the test inclusions never applied. #175's demo exclusion did nothing, and #42 was closed on a false premise (reopened; this PR closes it). Renamed. S1-4's line-count match counted `_test.go` as source; re-measure after merge.

**Rejected:** a new required job per canary. A step in the job that already runs the scanner fails a check that is already required, needs no ruleset change, and cannot be skipped independently of the scan it vouches for.

---

## 2026-12-04 — #18 (S1 close-out) — `feature/18_s1_closeout`

**In flight:** nothing unpushed once the PR is open. Owner: review and merge. **TM-7 is provable only on main**: both emits run on push, never on a pull request.

**Done outside the repository, owner-approved, 2026-12-04:** the `main` ruleset gained five required checks (21 in all), and the `production` environment was **created**. It did not exist, so the first `v*` tag would have auto-created it unprotected. It now admits only `v*` tags and requires `clem-field`, with self-review allowed while there is one maintainer; turn on prevent-self-review when a second exists. sparc-iac held #856's apply until it was in place. **Not done:** a tag ruleset restricting who may create `v*` tags, offered and optional.

**Owner decisions, 2026-12-04:** sparc-iac#719 is worked but not closed, so TM-7 proceeds. The ported `sca-emit-source.yml` takes a `PORT(sparc-horizon)` edit, filed upstream as container-build-sign#417 (X-20). S1-3 closes on the forge's configured language list.

**Found doing it:**
- **The secret-scan emit still masks a failed emit.** dev-sec-ops-baseline's reusable `secret-scan-hdf.yml` keeps `continue-on-error` on its credential step (checked at v0.12.1, `fbf9f662`). Filed as dev-sec-ops-baseline#102 (X-21).
- **SonarCloud had 41 open findings on `main`, all in `demo/`**, one BLOCKER and five HIGH. Owner decision: exclude `demo/**` from analysis, recorded in the audit as a suppression.
- **Owner decision on SonarCloud dispositions:** made in the UI with a reason, never `// NOSONAR`. `issue_rules.md` said to prefer in-code suppression in general, which read as the opposite for Sonar; it now names the exception. The UI-only "Won't fix" on `go:S5332` (the AWS namespace URI) is therefore correct, and the audit is its in-repository record.
- **`docs/dev/govulncheck-to-hdf.md` reached `main` by mistake** in #173 (staged with `git add docs/dev`). Removed here; #174 holds its content.
- **Four scanner classes have no planted canary:** gosec, CodeQL, container Trivy, hadolint. That is what stands between S1 and its "shown failing on a known-dirty input" exit criterion.

**Next:** the canaries above, or #165.

---

## 2026-12-04 — #172, #151 — `feature/172_secret_scan_v0_12_1`

**In flight:** nothing unpushed once the PR is open. Owner: review and merge. **The v0.12.1 pin is provable only on main**: the emit job never runs on a pull request, so its first run on v0.12.1 is the push that merges this.

**Why #151 rode along:** container-build-sign#416 (merged 2026-12-04) fixed both #410 (`hdf@2` in `summary.py`) and #415 (`cp -R`), so one re-port closes #151 and drops X-19's `PORT` edit. Upstream `d0b0c3bf` moved 3 of the 8 ported files. Its other changes were already here (`download-artifact` v8.0.2 by Dependabot) or sit under existing `PORT` edits (the composite-action pins, now `@a07c7da` upstream). The other 5 files' hashes did not change.

**Owner decisions, 2026-12-04 (#165):** container-build-sign manages only the shared org images; Horizon owns its publication pattern, so the CLI binaries get a Horizon workflow, not an upstream one. `build-sign-publish.yml` is Horizon's own and may differ from `sparc`'s as needed (`CLAUDE.md` called it a port; corrected here). FIPS 140-3 (`GOFIPS140`) is the direction for the image and the binaries. Horizon manages the binaries' supply-chain coverage (SBOM, SCA, the SR-4/SA-10 rows).

**#158 closed without a change:** every `sparc-ci-runner` reference was already on the v0.12.0 digest (#162, #170).

**Still blocked upstream (checked 2026-12-04):** #102's last item. Upstream `sca-scan.yml` at `d0b0c3bf` still installs hdf through `hdf-install` with `HDF_CLI_VERSION`, so this repository's port keeps it until container-build-sign#378 moves that job into the runner image.

**Next:** #165, now unblocked, or the phase epics.

---

## 2026-12-03 — #170 — `feature/170_go_jobs_on_runner`

**In flight:** nothing unpushed once the PR is open. Owner: review and merge.

**Owner decision, 2026-12-03:** the repository's pins stay the version of record (they drive the local gate), and CI asserts the runner image matches them. The rejected alternative was trusting the runner and dropping the CI pins, which lets the local gate and CI drift apart silently.

**Measured in v0.12.0:** Go 1.27.4 with gcc and `CGO_ENABLED=1`, golangci-lint 2.15.0, actionlint 1.7.12, govulncheck 1.10.0, shellcheck 0.12.0, jq, gawk, uid 1001. The last two disagreed with our pins (1.9.0, 0.10.0), so the pins moved.

**shellcheck 0.12.0 found four warnings** the 0.10.0 pin never reported. Three were real SC2337 races in our scripts (`… | grep -q` under `pipefail`), now here-strings. The fourth, SC2336 `cp -r` in the ported `sca-scan.yml`, is a `PORT(sparc-horizon)` edit to `cp -R` (owner decision), filed upstream as container-build-sign#415 (X-19). **Drop that marker at the next re-port of `sca-scan.yml` once #415 lands.**

---

## 2026-12-03 — #168 — `feature/168_platform_neutral`

**In flight:** nothing unpushed once the PR is open. Owner: review and merge. The S2 epic (#22) is already retitled "Deployment baseline (first: ECS Fargate)" and its S2-3, S2-6 and exit-criterion wording matches the plan.

**Measured:** `grep -rniE 'fargate|\bECS\b'` outside this log found 23 lines in 7 files, all docs or records; no Go package imports a cloud SDK. `docs/08-build-deploy.md`'s env contract was already neutral (`HORIZON_EVIDENCE_URI` is an "object store", the signing key a "reference"); its AWS mentions are only in the Terraform sketch already marked superseded. `demo/full-plan.html` mirrors none of the changed prose.

**Not done here:** the inherited-layer AWS rows stay as they are, labelled as the first deployment. A second platform's inherited table is written when that deployment is planned, not ahead of it.

---

## 2026-12-03 — #165, #166 — `feature/166_component_grants`

**In flight:** nothing unpushed once the PR is open. Owner: review and merge.

**Owner direction, 2026-12-03:** Horizon must be deployable wherever SPARC runs (EC2, Azure, on premises), not only ECS Fargate, once PoC work is done. `CLAUDE.md`, `docs/08-build-deploy.md` and the S2 epic (#22) still name Fargate as *the* target; reframing them is not done yet. #165 (signed `sparcpull` and `treereport` binaries per release) was filed in that frame, with two owner calls open: whether the release pattern belongs upstream in container-build-sign, and FIPS (`GOFIPS140`) for binaries and image.

**Measured:** the fixture SSP `ssp-bgm-grants.json` now reads as 6 grants, not 3: its three components each name the boundary's system owner. A first pull of it prints 6 grant lines, and a repoint of that person 4.

---

## 2026-12-03 — #161 — `feature/161_system_tier_parties`

**In flight:** nothing unpushed once the PR is open. Owner: review and merge. Rebased over #163 (pins), merged the same day.

**Owner decision, 2026-12-03:** system-tier roles bind the parties `responsible-roles` names (the recommendation, approved as written in #161).

**Measured:** the golden tree's root and findings are byte-identical; its 41 bindings keep their count, the 21 above the system tier are unchanged, and the 20 system bindings moved from the component (20 of 20) to 7 distinct people. The persona goldens in `fixtures/api/` did not change, as #161 required.

**Left open:** `sparcpull`'s grant detector reads `metadata.responsible-parties` only, so a change to a component's `responsible-roles` is reported as a content edit. Logged in the threat model's ledger for the P1-exit checkpoint rather than widened here.

---

## 2026-12-03 — #160, #162 — `feature/162_pins_v0_12`

**In flight:** nothing unpushed once the PR is open. Owner: review and merge. **The secret-scan emit's fix is provable only on main**: the job never runs on a pull request, so its first green run is the push that merges this.

**Owner decisions, 2026-12-03:** `unmapped-party` counts against a folder (already so; only `implicit-federation` is informational). System-tier role bindings name the component, not the people its `responsible-roles` lists: filed as #161 after the owner asked what it meant.

**Found doing it:** #162 was filed over the owner's #160, which already covered the dev-sec-ops-baseline half and added what this session's draft missed. With no `profile_ref`, the evidence tools come from dev-sec-ops-baseline `main` whatever the workflow pin is, so the pin alone does not fix the shape. #162 was narrowed to the runner.

**Next:** move the Go, shellcheck and actionlint jobs onto `sparc-ci-runner` v0.12.0 (not yet filed).

---

## 2026-12-03 — #156 — `feature/156_oidc_external_ids`

**In flight:** nothing unpushed once the PR is open. Owner: review and merge. Then the new CBS pins and the dev-sec-ops-baseline update the owner reported mid-session (check whether it fixes dev-sec-ops-baseline#98), on their own branch.

**Found by building it:**
- **System-tier roles can never be held by a signed-in user.** `componentRoles` binds the component's own uuid as the party, so there is no person whose `external-ids` could name it. A test that counted bindings rather than `responsible-parties` caught it: 41 bindings, 21 parties. Not changed here; whether a system owner at the system tier should be a party is a design question for the owner.
- **An `external-ids` edit is a privilege grant**, so the grant detector reports it (`repointed`), and the threat model's ledger records the firing.

**Open questions for the owner:**
- `unmapped-party` counts against a folder, like `unknown-role`. Every live SPARC export reports it for every role holder until sparc#1422 ships.
- Which issuers a deployment trusts for non-organisational users (IA-8) is configuration with no documented decision.

**Alternatives rejected:**
- Reading every `external-ids` scheme as an issuer. A document could then introduce an identity provider of its own; only operator-configured issuers count, matched exactly, with no trailing-slash or case normalisation.
- Resolving a contested subject to the first party read. An authorization decision must not depend on load order.
- Adding `external-ids` to the fixtures. It would change the frozen fixture set and its goldens for a field the mock does not use; the tests plant them instead.

---

## 2026-12-03 — #155 — `feature/155_grant_changes`

**In flight:** nothing unpushed once the PR is open. Owner: review and merge. #156 (OIDC subjects through `external-ids`) is next, on its own branch.

**Owner decisions, 2026-12-03:** P1's two ingestion items stay on P1. The OIDC subject mapping is option (a), `party.external-ids`. SPARC is putting sparc#1422 (`external-ids`) and sparc#1423 (signed exports) in its next release, expected 2026-12-03 or 2026-12-04. Re-pull when it ships: the grant detector should then show the roster's grants as added (sparc#1421 permitting), and #156 can be checked against live `external-ids`.

**Found by building it:**
- **Re-pointing a bound party is a grant change too.** Under option (a), a party's `external-ids` decide who holds its grants, so a changed subject on a bound party re-grants the role without `responsible-parties` moving. Out of scope here; #156 extends the detector.
- **The live SSP transfers on every pull** ("1 transferred", never 304) while the mappings answer 304. Not investigated; worth a look after SPARC's next release before calling it a SPARC defect.

**Alternatives rejected:**
- Keying grants by the SSP document's uuid. It changes per revision, so every revision would read as all removed and all added. The file name (the SPARC slug) is used; a slug change reads as one SSP removed and another added, which over-reports rather than hides.
- A grant log written into the pulled folder. The folder is `sparcpull`'s and pruned by prefix; the lines go to stderr with the run, and the ledger (P2) is their durable home.
- Writing an unreadable export anyway and reporting afterwards. The old copy is kept instead, so the comparison can still be made once someone looks.
- Claiming AU-2/AU-3 or AC-2. A log line is not an audit record, and AC-2 waits on #156.

---

## 2026-12-03 — #153 — `feature/153_authz_nist_claims`

**In flight:** nothing unpushed once the PR is open. Owner: review and merge.

**First live pull that returned documents (#16's last open P1 run).** The token's account now holds a role on one boundary. `sparcpull` brought down 1 SSP and 1 SAR; SPARC lists no AP or POA&M for it. `treereport` exits 1 with three counted problems, all in the exported content rather than in Horizon:
- The SSP has neither `security-sensitivity-level` nor `security-impact-level`, though its title says Moderate. Horizon weights it as low.
- The SAR's `import-ap` is `"#"`, a placeholder, so it is placed under the only SSP by fallback.
- **The SSP's `responsible-parties` is empty.** It defines the three contract roles and binds no one, so the live tree has no bindings and every caller sees nothing. `treereport` says nothing, because nothing failed to join. Whether an empty `responsible-parties` is a finding is the same owner question as `unknown-role` (#149 entry). Raising the first two with SPARC is the owner's call.

**Upstream blocker, checked 2026-12-03:** `secret-scan-hdf-emit` has failed on main since #145 moved `dev-sec-ops-baseline`'s `secret-scan-hdf.yml` to v0.11.0. Its `scan_receipt.py` writes HDF v2 and `sparc-auditor:v1.4.0`'s `hdf label set` refuses v2. The same job fails on main in `container-build-sign`, `sparc-validate` and `dev-sec-ops-baseline` itself. No open issue upstream; filing one is with the owner. The secret-scan gate is unaffected.

**Alternatives rejected:**
- Claiming AC-3 and AC-6 as implemented. The caller is a party UUID the mock's persona switch hands in; with no authenticated subject, `partial` is the honest status.
- Claiming AC-2, IA-2 and IA-8 in the same change. All three wait on the OIDC subject mapping (`docs/10-risks-decisions.md`).
- Re-serialising the component definition with `jq`. The file mixes `\u2014` escapes and raw characters, so a round trip rewrites unrelated lines; it was edited as text.

---

## 2026-12-03 — #149 — `feature/149_treereport`

**In flight:** nothing unpushed once the PR is open. Owner: review and merge.

**Found by building it:**
- **Tree findings named a system-id, not a file.** `tree.Finding.Source` is the SSP's first system-id, or its uuid when it has none. The report maps it to the SSP's path; a system-id two SSPs share names both files.
- **A fixture edit by first occurrence missed.** The first `role-id` in a fixture SSP is in a control's `responsible-roles`, which the tree does not read. The tests edit only after `metadata.responsible-parties`, and fail if an edit changes nothing.

**Open question for the owner:** `unknown-role` counts against a folder. NIST's example names `developer` and `system-engineer`, which no `-role-alias` can honestly map, so a real SPARC export with extra roles will exit 1 every time. Making it informational is a one-line change to `tree.Informational`. It was left as planned until the owner decides.

**Alternatives rejected:**
- Parsing `"tree: kind: detail"` out of the problem prose. `view.Problem` carries `Stage` and `Kind` instead.
- Writing the report into the pulled folder. That folder is `sparcpull`'s, and a clean pull prunes by kind prefix.
- An API endpoint in the same change. It needs an authorization rule first (#150).

---

## 2026-12-03 — #102, #147 — `feature/147_node_jobs_ci_runner`

**In flight:** nothing unpushed once #148 is ready. Next: #149 (`treereport`, P1 task 6), plan in the issue, awaiting approval.

**Measured, not assumed:**
- **Container credentials cannot be conditional.** An empty `credentials.username` is an invalid template that fails the job before its `if:` or any step. An expression that yields `null` is refused the same way. Fork PRs and Dependabot PRs get no Actions secrets, so a credentialed container job cannot start for them.
- **Docker Hub's anonymous limit for a hosted runner** is `ratelimit-limit: 100;w=3600`, keyed to the runner's own IP. Each job pulls once.
- **Dependabot runs read Dependabot secrets only.** The org Dependabot pair (`DOCKERHUB_USERNAME`, `DOCKERHUB_TOKEN`, read-only) went in on 2026-12-03. Its repository access must include this repository by name: an org secret limited to private repositories skips this one, which is public.

**Alternatives rejected:**
- Conditional credentials in the Node jobs. Refused by GitHub (above). The Node jobs pull anonymously; the two Sonar jobs keep credentials, because they need secrets anyway.
- Running `secret-scan.yml` from the image's TruffleHog. container-build-sign and sparc-validate run the pinned action, and this repository's copy exists to match them.
- Reverting #145's `download-artifact` bump in the two ported files. Owner: leave it, upstream is catching up.

**Upstream checks (2026-12-03):** container-build-sign#380 (Go in ci-runner) is open, so the Go jobs stay on `setup-go`. #378's canonical Sonar emit and sync tool do not exist, but nothing in the adoption depends on them.

---

## 2026-12-02 — #127 — `feature/127_sparc_mappings`

**In flight:** nothing unpushed once this PR is open. Owner: review and merge.

**Re-checked before code (owner's condition for approval):** the plan was read at `sparc` `e66d83fa`. `main` had moved to `668c56e0` with #1390's FedRAMP package work: per-boundary FedRAMP profile, rule and KSI statements, SDR, package overview, significant changes and incidents, ongoing reports. None of it touches `control_mappings`, the export helper, `MAPPING_NAME`, `rebuild_crosswalk` or the vendored rules. The new statements read KSI controls from the same vendored rules file as the crosswalk, so SPARC still has one KSI→800-53 source. Read from a scratch clone, not `../sparc`.

**Found by the measurement, not by reading:**
- **The plan's premise was wrong.** It said `internal/view` already skips models it does not read. It decoded every model. The "same tree and heat" test failed on one extra problem: go-oscal cannot decode SPARC's mapping export, because it types `mappings` as one object where the schema also allows an array. v0.7.3 (2026-11-30) has the same type. The view now decodes only the five models it reads. Written up with a reproducer in `docs/dev/go-oscal-mapping-collection-mappings.md`; unfiled, the owner's call.
- **The fake SPARC agrees with itself.** It builds paths with the client's own `collection()`, so a wrong mapping path would pass every existing test. `TestEveryKindIsReadFromSPARCsOwnRoute` writes the five paths out from SPARC's `routes.rb`.
- **A reproducer that used `go get @version` without checking the result** ran v0.7.3 for both versions. Pinned with `go mod edit -require`, and the `go.mod` line printed beside each run.

**Alternatives rejected:**
- Upgrading go-oscal to fix the decode. v0.7.3 is unfixed.
- Decoding mappings into a local type now. P2 reads them; this pull only stores them.
- Mirroring the `docs/03` paragraph into `demo/full-plan.html`. It does not carry #124's `docs/03` prose either, and the demos are throwaway (P3).

**Next:** a run of `sparcpull` against a live SPARC; then the orphan report.

---

## 2026-11-22 — #128 — `feature/128_sonar_findings`

**In flight:** nothing unpushed once this PR is open. Owner: review and merge. After the merge, check that `sonarqube-hdf-emit.yml` still assumes its role on `main`, now that `id-token` is job-scoped.

**Found by the measurement, not by reading:**
- **The SonarQube MCP's `analyze_code_snippet` misses Go complexity.** On the pre-change `internal/keys/conformance_test.go` it reported 0 issues, while SonarCloud holds two S3776 findings on that file. It does report on HTML (it reproduced `Web:S6819` in `demo/planner.html`), so it is not simply off. A clean Go result from it proves nothing, so complexity was measured with `gocognit` instead. gocognit scores 1 to 5 points above Sonar on every flagged function; every touched function now scores 11 or less.
- **The local coverage total depends on the patch release.** The same tree measures 81.4% on Go 1.27.0 and 80.3% on 1.27.4, identical per package. CI's own figure on `main` is 85.5%, so the 80% floor is not at risk. Compare totals only on the same toolchain.
- **One planted defect was not a defect.** Deleting the "key only in source" case in `compareObjects` changed nothing, because the default branch records the same difference. The plant that counts skips the key outright, and `TestResultLocalDefinitionsLosesTasksAndAssessmentAssets` catches it.

**Alternatives rejected:**
- golangci-lint in `tools/go.mod` beside govulncheck. Upstream advises against sharing its graph: minimal version selection would let govulncheck's requirements move the linter's dependencies.
- Editing the ported `hdf-evidence` action for S131. It is fixed upstream first. The issue text for `container-build-sign` is drafted, and filing it is the owner's call.

**Next:** unchanged: #126's PR after the owner's VS Code test, #127 on approval, a run against a live SPARC.

---

## 2026-11-19 — #124 — `feature/124_sparc_client`

**In flight:** nothing unpushed once this PR is open. Owner: review and merge.

**Owner decisions (2026-11-19), made while reviewing the plan:**
- No mTLS unless a FedRAMP requirement calls for it.
- No per-deployment CA file. A CA is acceptable only as shared roots, the way a trust store holds them, and SPARC is building a trust-store relationship model. Until then, the system roots.
- No plain http, not even on loopback or for tests: it is not FedRAMP-compliant for a High system.
- SPARC has one SSP per boundary (`has_one :ssp_document`), which is the shape `internal/tree` already builds. I had first read SPARC's `node-type: system` as a structural difference needing its own issue; it is not, and the only real gap was the boundary's id.

**What SPARC actually serves**, read from `sparc` `origin/main` `44585a6d`: Bearer auth (`ApiAuthentication`), the `{data, meta}` list envelope, `/export?format=oscal` with `validate=true` by default and a 422 on a non-conforming document, and a strong ETag over the exported bytes (`OscalApiExport`).

**Alternatives rejected:**
- An unexported-but-settable "allow loopback http" for tests. The owner ruled out http entirely, so the tests run an `httptest` TLS server, trusted through the unexported `Config.roots`.
- Calling the tool `ingest`. That word is TM-1's signed path, and this verifies nothing.
- Putting `sparcpull` in the image. The image serves; the token lives where the operator is.
- A merged node for two SSPs claiming one boundary uuid. It would mix two documents' role bindings, so each keeps its document uuid and a `duplicate-boundary` finding names them.

**Found by the measurement, not by reading:**
- `internal/view` looked boundaries up by tree node id in a map keyed by SSP uuid. That is invisible while the two are equal, which they are for every fixture. The SPARC-form mock test panicked on it, so `byNode` and `bySSP` are now separate.
- Opening a FIFO token file blocks before any mode check, so `readToken` now `Lstat`s first; `fifo_test.go` hung until the fix.
- Three plants passed at first, so the tests changed:
  - Go's client already refuses TLS below 1.2, so the floor is asserted from the configuration instead of a handshake.
  - The final count check masked the mid-walk check, so a page-count skew test was added.
  - Reading a directory fails anyway, so the FIFO case replaced it.

**Not measured:** a run against a live SPARC instance. The tester guide's section 8 says so.

**Upstream checked 2026-11-19:** SPARC's trust-store work is `sparc#1354` (owner-confirmed; its title reads as FedRAMP intake and trust-center ingest, which is why a search did not surface it).

**Owner rulings after the first push (2026-11-19):** control-id normalisation is not a task, because an OSCAL `control-id` is the catalog's token and Horizon reads OSCAL only; and there is no "SPARC SSP format" to move the fixtures to, because SPARC's SSP is NIST OSCAL. The fixtures differ only in two prop values the tree reads either way. `Web types, lint, test, build`, `Build and smoke the image` and `Dockerfile lint` were made required (S1-13), 16 contexts in all.

**Next:**
1. Run `sparcpull` against a real SPARC instance and record what differs.
2. Pull mapping documents, which the KSI column axis reads (P1).
3. P3's slider, then P2.

---

## 2026-11-18 — #122 — `feature/122_hud_api`

**In flight:** nothing unpushed once this PR is open. Owner: review and merge.

**Owner direction (2026-11-18):** "launch" for this push means **demoing locally with OSCAL
artifacts in the container**, on the way to the MVP (P1–P4). The image already computed API v0 from
any mounted folder (#120); nothing visual read it. This PR is P3's first slice.

**Alternatives rejected:** Vitest (npm 10.9.8 crashes in `#loadPeerSet` resolving its peer set —
reproduced in an empty directory, so not our tree; `node --test` with native type stripping and
coverage thresholds replaces it, one dependency fewer). A UI framework (`docs/02` says none is
needed; zero runtime dependencies keeps the browser's code ours). Embedding with `go:embed` now
(that is `cmd/horizon`'s; the mock serves a directory). A `/mock/session` carrying the startup
problems (not node-scoped, so it would leak other boundaries' file names past the 404 rule; the log
keeps them). The newest `ubi10/nodejs-22-minimal` digest (built the same day; a 13-day-old one is
pinned, build stage only).

**Found by measuring, not reading:**

- **The ported SCA chain does not assess `web/`.** Grype and Trivy both skip npm **dev**
  dependencies by default, and every HUD dependency is dev. A planted lodash 4.17.15: 0 from either
  as dev, 5 / 6 as production. `web.yml` gates `npm audit --include=dev` meanwhile. The fix to the
  ported files belongs in container-build-sign first; **not filed** (owner: no CBS work for now).
  Draft for when it is: *sca-scan.yml's Trivy fs and Grype dir scans omit npm devDependencies, so a
  consumer whose lockfile is all dev dependencies is assessed on nothing — pass
  `--include-dev-deps` to Trivy and set Syft/Grype's `javascript.include-dev-dependencies`*. Check
  the Grype key against the pinned version before filing.
- `npm audit`'s first run found 8 moderate (GHSA-g3hv-75wg-m249, `minimatch` < 11.0.1, via
  `eslint` 10.14.0 and `typescript-eslint` 8.72.1). Fixed by taking eslint 10.15.0 and
  typescript-eslint 8.73.0, newer than the two-week age rule the other pins follow.
- `@axe-core/playwright` pulled a second `playwright-core` (1.65.1, five days old) through its
  open peer range; `playwright-core` is now an explicit dev dependency so one copy resolves.
- Local `govulncheck` reports 11 standard-library findings on Go 1.27.0 and none on 1.27.4, which
  CI and the image use. Local toolchains drift; measure on the pinned one.
- `pins.txt` and `err.txt` were committed by accident in #86 (local pin-check output); removed and
  root-ignored.

**Upstream checked 2026-11-18:** `sparc#1154` closed 2026-09-30 (P0's `sparc-validate` criterion
measured as met, `tests/sparc-namespace-rule/`); `sparc-iac#856` (ECR for the first release) and
`sparc-iac#719` still open; `container-build-sign#342` and `#380` open.

**Next:** P1's SPARC client (mTLS + ETag against sparc's `/api/v1` OSCAL export), with the
`sparc` PR #1197 data-model alignment (SSP `node-type: system`, `parent-uuid` = boundary) that
`docs/03` does not reflect yet. A SPARC export dropped into `-dir` is the demo corpus until then.
Then P3's slider that snaps to decision dates, and P2.

---

## 2026-11-17 — #120 — `feature/120_byo_oscal`

**In flight:** nothing unpushed. Owner: land this PR; another session picks sparc-horizon up after it.

**Owner decisions (2026-11-17):** Horizon is **OSCAL-only**, a visualization tool; translation (HDF and
the like) stays outside it. Approved as filed: roles from dropped-in documents decide visibility in the
local mock only; honour `horizon`. No SPARC export was supplied, so NIST's example set is the second corpus.

**What the measurement found:** the old derivation joined on conventions only the generator emits (an
observation link naming the control; one result per known boundary), so no other producer's documents
would have shown anything. NIST's set also had no federation party (one organization) and none of the
contract's role names (`owner`), so `internal/tree` built nothing from it. Both fixed on this PR: a
lone organization goes under a derived local federation **only when no SSP in the set names a
federation** (the first version let a federation document missing its organization root the tree;
`TestDocumentWithNoOrganizationIsReported` caught it), and `-role-alias`.

**Regression:** `internal/view` over the regenerated fixtures reproduces every API golden except 6:
two are ordering only (organization rows now in tree order, by name, instead of the generator's table
order; si-4 ties broken by component), and four are the Security Hub chains, keyed on a component
definition requirement every boundary shares, so the golden holds whichever boundary is written last.
`Chain` now returns the first one the caller can see (the first version stopped at the first match).

**Alternatives rejected:** keeping goldens as what the mock serves (a tester's folder has none);
decoding each version with its own types (the fields read are unchanged across 1.1.2–1.2.3, and
go-oscal-local-definitions.md records what the types drop); a new contract path for documents (frozen).

**Next:** P1's SPARC client is unblocked (sparc#1181 closed 2026-09-30, PR #1197); its export is the
corpus this mock should be checked against next. sparc PR #1197's owner decision that "Horizon's
data-model doc changes to match" (SSP `node-type: system`, `parent-uuid` = boundary) is not yet
reflected here.

---

## 2026-11-16 — #117 — `feature/117_tester_docs`

**In flight:** nothing unpushed.

**Owner decisions:** fold the bugs that measuring the guide found into this PR rather than separate
ones (one CI cycle). After it, back to building: **seed test data and stand up a sample boundary to
share data into**, for testing beyond the fixtures.

**Found by running every guide command against the image, not by reading:**

- **The export skipped the 404 rule** — it checked only that the persona existed, so `so-ods-portal`
  could list `bgm-grants`'s documents. The cdef's own AC-3 text describes this failure ("a handler
  that checks the endpoint passes for a node the caller may not read"). Its UUID form could never
  resolve (it looked for `ssp-<uuid>.json`), and its hrefs were 404s.
- **Heat columns counted only the last row.** `Roll` returns an `Agg` with `Weight` 0, and the
  generator folded the running total back in as a child, so every row but the last was multiplied
  away. The Portal SO's heat drew nothing while their next action was a down si-4.
- **The image served 404 for files `genfixtures` had just created**: it writes `0600`, git keeps no
  mode, so CI was fine and only a local regenerate-then-build broke — the path a tester takes.

**Alternatives rejected:** a new contract path for the documents (the API is frozen; the href is a
string, so a mock-only `/oscal/{name}` serves it); `genfixtures` writing `0644` (gosec G306 — the
image now sets its own modes with `chmod -R` in the build stage). **`COPY --chmod=u=rwX,go=rX` was
tried first and passed locally, then failed in CI** ("open api/personas.json: permission denied"):
the runner's engine did not apply the symbolic mode as Docker Desktop's did, so it is engine-dependent
and not used; serving documents through the
JSON re-encoder (it HTML-escapes `&`, so the bytes would not match the `sha256` the export lists).

**Measured:** the new tests fail on the old logic (the column test reads "pass 2 of 2" with a
failing row present); the smoke walk fails on exactly the three new cell goldens without the mode fix
and passes with it; every command in `docs/testing.md` re-run against the final image.

**CI found a fourth, environmental:** the ported `sca-scan.yml` pins `pyyaml==6.0.2`, which has no
wheel for the runner's Python 3.14 (`--only-binary :all:` sees only 6.0.3), so both SCA scans failed
before scanning. Bumped to 6.0.3 here. container-build-sign's canonical copy carries the same pin
(checked 2026-11-17) and will break the same way; not filed there (owner: no CBS work for now), and
`ported-workflow-drift.yml` will report the divergence.

**Noticed, not fixed:** Implementation_plan's "NIST control coverage: 0 documented, no
`docs/compliance/` tree yet" row predates the compliance directory (#11) and is stale.

**Next:** the sample boundary and seed data (owner direction above).

---

## 2026-11-16 — #115 — `feature/115_oscal_1_2_3`

**In flight:** nothing unpushed. Rebased onto `main` after #114 (the publish pipeline) merged; the component
definition keeps #114's requirements and moves to 1.2.3 as version 0.3.0.

**Owner decision:** everything Horizon produces or types moves to OSCAL 1.2.3, because the lower
schemas have known issues. Inbound documents are still read at the version they declare (1.1.2–1.2.3),
which is the only honest way to read NIST's examples and a peer's export.

**What moved:** `fixtures.OSCALVersion`, the `oscal-1-2-3` types in the generator, tree, authz and the
mock server, all 25 fixture documents (regenerated: 0 UUID lines changed; the 29 changed SHA-256 values
are back-matter hashes of documents whose `oscal-version` changed, recomputed against the files), and
the component definition (1.2.1 → 1.2.3, validated against the v1.2.3 schema with a corrupted copy
rejected).

**What the measurement says:** `measurements.json` regenerated with `-update`, not edited. Its 1.2.3
column is identical to 1.2.2's for all eight NIST documents, including the `local-definitions/tasks`
loss; the authored result-level document loses the same two fields at 1.2.3 as at 1.2.2. So 1.2.3 fixes
nothing `go-oscal-local-definitions.md` records. The recorded go-oscal version was still v0.7.1 from
before #99; the regeneration corrected it to v0.7.2.

**SonarCloud S3776 on the touched fixture files** (pre-existing: `assess` 28, `implementedRequirements`
19, both over 15): split into helpers with the generator's random draws kept in their original order,
proved by regenerating the fixtures with **0 files changed**. gocognit, which matched Sonar's 28,
measures 14 and 9 after. `Generate` (32) and `apiResponses` (19) are also over 15 but in files this
change does not touch.

**Next:** the first release (see #113's prerequisites below), then a docs PR: a tester guide and a
README overview.

---

## 2026-11-16 — #113 — `feature/113_publish`

**In flight:** nothing unpushed. The first real release is not run: it waits on sparc-iac#856
(ECR repository + `SPARC_HORIZON_PUBLISH_ARN`), the Docker Hub repository `risksentinel/sparc-horizon`
(404 on 2026-11-16) and required reviewers on `production` (no environments exist yet).

**Owner decisions:** this repository publishes its own image, the way `sparc` does; container-build-sign
manages shared images only (CBS#326 closed). Mirror sparc's shape because it guards against burning
tags, and keep its single `production` environment.

**Differences from sparc's pipeline, each on purpose:**

- A dry run never reaches the `production` job. sparc's `build-and-push` carries the environment for its
  dry-run steps too, so even a dry run waits for an approval.
- Every run except a pushed `v*` tag is a dry run, and pull requests touching the release path run it.
  `workflow_dispatch` only exists for workflows on the default branch, so without the PR trigger the
  pipeline's first execution would have been a real tag.
- `prepare` refuses a publish that is not a tag push. The signing identity is the workflow at
  `refs/tags/v*`, and `gh release create --verify-tag` needs the tag, so a branch publish would push
  to both registries and then fail.
- The Trivy gate sits in `verify`, before the approval (sparc scans only after publishing, for its
  VEX attestation), and asserts the OS was identified, since a hand-built UBI root without content
  sets reports no findings at all (#108).
- Each registry's digest is read back separately and signed as read, without assuming they match.

**Measured locally:**

- `smoke.sh` passes against the image and fails three ways against stock ubi-micro;
- the gate step script passes a real Trivy report and fails on an injected vulnerability, a report with
  no OS, and an injected secret;
- `cmd/baseline` refuses `../` paths (`os.Root`: "path escapes from parent");
- the OSCAL component definition validates against OSCAL 1.2.1, and a corrupted UUID is rejected.

**Found and fixed on the way, without suppression:** gosec G304 on `os.Open(flag)` → `os.OpenRoot(".")`
(the `#nosec` first written was removed: it is a suppression under this file's rules). shellcheck
SC2317 on a trap-only function → an inline trap. The misspell linter on a deliberately misspelt test
key → a different unknown key.

**Carried forward from #110 and #112 (step 9 missed):** the NIST mapping and OSCAL component
definition now cover CM-7 and the container AC-6 (#108), govulncheck in RA-5/SI-2/SA-11(7) (#111),
and SI-7, CM-8 and the CM-3 release approval (#113). New implemented-requirement UUIDs use a recorded
key; the older ones' keys were never recorded and could not be reconstructed (tried exhaustively).

**Next:** the first release, once the three prerequisites exist. Then a docs PR: a tester guide and a
README overview.

---

## 2026-11-16 — #111 — `feature/111_govulncheck`

**In flight:** nothing unpushed.

**Two canary designs failed before the one that landed.** A committed fixture module (`go.mod` pinning
`x/text v0.3.7`) is scanned by Syft and Trivy as a real dependency — the SBOM absorbs it and Trivy fs
reports CVE-2022-32149 and two 2026 HIGHs against this repository — and Dependabot alerts on it. So
the module is assembled at run time in `$RUNNER_TEMP` from `testdata/`, which the Go tool skips: its
`go.mod`/`go.sum` are committed as `canary.mod`/`canary.sum`, names no scanner matches, and are
verified with `go mod download` + `go mod verify`.
And calling `language.Parse` is **not** a finding: GO-2022-1059 names `MatchStrings` and
`ParseAcceptLanguage` only, so a `Parse` call reports at package level (exit 0 in text mode). The
canary calls `ParseAcceptLanguage`.

**`-format json` always exits 0,** so the gate reads the findings: symbol level is a finding whose
`trace[0].function` is set. Measured locally, five ways: module pass, canary pass, canary findings
under the module gate fail, an empty module (0 modules, 0 roots) fails, a clean module under the
canary row fails.

**SonarCloud S8545 ("dependency versions are not predictable") failed the first push** on
`go install …@v1.9.0` and `go get x/text@v0.3.7`: neither is checked against a committed `go.sum`.
govulncheck now installs from a `tools/` module (`tool` directive, `go.sum` committed, its own
Dependabot entry), and the canary from `canary.sum`. Trivy fs sees `tools/go.mod` with 0 findings.

**Rejected:** path-filtering to `go.mod`/`go.sum`, as S1-5 was written. Reachability is a property of
the code too, and a path-filtered check is the S1-12 pending-required-check trap once it is required.

**Next:** S1-9, sparc-horizon's own `build-sign-publish.yml` modelled on `sparc`'s (not
container-build-sign's; container-build-sign#326 closed 2026-11-16 on that basis). Running the Go jobs
in ci-runner waits on container-build-sign#380.

---

## 2026-11-16 — #108 — `feature/108_local_container`

**In flight:** nothing unpushed.

**Base image: owner decisions, in order.** Distroless is out ("trusted publishers, Iron Bank-style",
not Google). Stock `ubi10/ubi-micro` ships `bash` and 137 utilities, which breaks the "no shell"
property TM-8, `docs/07` and `issue_rules.md` rely on, so the owner chose UBI with the shell removed,
then asked for the stricter form: a root filesystem built from only the Red Hat packages chosen.

**Where it landed:** `dnf --installroot` in a pinned `ubi10/ubi` builder installs `filesystem`,
`redhat-release`, `setup`, `tzdata` (versions pinned, `--forcearch` for the target, `noscripts`), then
`FROM scratch` copies the root in. 17 MB. The rpm database lists exactly those four plus Red Hat's
three signing keys. `ca-certificates` was rejected as a package: it pulls 39, including `bash` and
`coreutils`. The CA bundle is copied as a file instead, so it updates only with a builder bump.

**Rejected on the way, each measured:**

- `RUN rm -rf /usr/bin/*` in ubi-micro: hadolint SC2115. The exec-form `rm`: SC2114. Both flag the
  intended action, so either would have needed an approved suppression.
- `FROM scratch` + `COPY --from=ubi-micro --exclude=usr/bin …`: built, but left the rpm database
  listing `bash` and `coreutils-single` with their files gone, and **failed twice on the runner**
  ("failed to calculate checksum … not found"). The runner's Docker engine refuses any dangling link
  (`usr/lib/.build-id/…`, then `var/lock`); Docker Desktop and BuildKit v0.34.2 accept them, so it
  never reproduced locally.

**Trivy trap, worth knowing for any hand-built UBI root:** with no content sets, Trivy 0.74.0 fails
the whole OS scan with "unable to find CPE indices" (trivy-db#435), because it has no RHEL 10
default. It reads `/usr/share/buildinfo/content-sets.json`; `/root/buildinfo/` alone is not enough.
Found by bisecting against stock ubi-micro's filesystem. The image now carries the builder's file
filtered to the target architecture's two BaseOS sets (binary and source), at both paths, as
ubi-micro does; the build asserts exactly two. `image_layer_index: 0` is accurate: layer 0 holds the
rpm database and both copies. Grype did not need the file.

**Measured 2026-11-16, amd64 and arm64:** Trivy redhat 10.3, 4 packages + 3 keys, 0 vulnerabilities,
0 secrets; Grype redhat 10.3, 0 matches; no shell, empty `/usr/bin`; 118 CA certificates; the only
dangling link in an export is `etc/mtab`, which Docker adds when it creates a container.

**Local traps:** `docker top <c> -eo uid` errors ("Couldn't find PID field"); it needs `-eo pid,uid`.
A relative `GOROOT` breaks once `go` changes directory. Pulling a second platform of a digest
already in the local store fails ("cannot overwrite digest"). The Docker VM filled (59 GB) during
this work; the owner approved removing this branch's images and pruning the build cache.

**Carried forward:** `demo/full-plan.html` still showed `golang:1.25` after #105. Fixed here.
**Not done:** TM-8's text; the change is a ledger row for the owner.

**Next:** S1-9 (port `build-sign-publish.yml`) with S1-10. Dual-publish, Docker Hub and ECR (owner
decision 2026-11-16); the ECR repository and publisher role are sparc-iac#856, and the Docker Hub
repository `risksentinel/sparc-horizon` does not exist yet.

---

## 2026-11-16 — #105 — `feature/105_go_1_27`

**In flight:** nothing unpushed.

**The #56 decision reopened because its premise expired.** #56 left the Go line on 1.25 with "no
security pressure either way". On 2026-11-16 go.dev lists 1.27.4 and 1.26.11 as the supported
releases, so 1.25 receives no further fixes. Dependabot #99 (`x/text` v0.43.0, which declares
`go 1.26.0`) failed `ci.yml`'s toolchain assertion, as designed.

**Rejected: 1.26.** It satisfies `x/text`, but leaves support when 1.28 ships, about three months
out. 1.27 also matches `container-build-sign`'s Go 1.27.3.

**golangci-lint had to move with it.** v2.6.2 built with go1.27.4 cannot read the 1.27 standard
library's export data ("export data version 5 is greater than maximum supported version 2"), so
every package fails typecheck. Moved to v2.15.0, the latest. **Rejected: an intermediate lint
version chosen to avoid the new findings** — that is pinning to quiet a report, which
`issue_rules.md` counts as a suppression.

**v2.15.0 found four issues already on `main`** (they reproduce with `main`'s `go.mod`). All four
fixed, none suppressed: two `noctx` in `cmd/mockserver` tests (`NewRequestWithContext`), a `G404`
on `math/rand` in `TestBuildIsOrderIndependent` (now every rotation and every reversed rotation,
which is deterministic and covers more orders), and a `G705` taint finding on `serve`. The `G705`
is not exploitable — every path segment is regex-checked and the files are JSON fixtures served as
`application/json` — but the fix costs nothing: the golden is decoded into `json.RawMessage` and
re-encoded, so only well-formed JSON leaves the server.

**Local trap:** with a second Go installed, an inherited `GOROOT` makes go1.27.4 drive go1.26's
compiler ("compile: version go1.26.11 does not match go tool version go1.27.4"). Set `GOROOT` to
the toolchain being tested.

**Next:** Dependabot rebases #99 after merge; it should pass.

---

## 2026-09-28 — S1-13 for #84 — `fix/84_require_sca_checks`

**In flight:** nothing. **Stacked on #89**: merge #89 first, because both add a top entry to this
file.

**The ruleset was changed before this PR, which records it.** Five contexts were added; 13 are
required now. The ruleset was diffed before and after: only the required-check list moved. #89
was open when the change landed, and all 13 reported and passed on it, so no required check sits
waiting on a name that never arrives.

**Rejected: requiring only the two asserting jobs.** GitHub treats a skipped required check as a
pass. With only `SCA gate` required, a failing SBOM job skips the gate and the merge goes green
over a scan that never ran. The rule now in `issue_rules.md` is to require every job in the
chain.

**Next (owner):** `CBS_READ_TOKEN`, or #342, before the Monday 07:30 drift run. Then S1 continues:
S1-5 `govulncheck`; S1-3 CodeQL (default setup is already running since the repo went public, and
is unrecorded); S1-8 Dockerfile + S1-9 build-sign-publish port.

---

## 2026-09-28 — #86 — `fix/86_pin_check_ls_remote`

**In flight:** nothing unpushed.

**Root cause, measured:** the `aquasecurity` org has an IP allow list. It refuses an
**authenticated** API request from a runner IP (403) and serves the same repository to an
anonymous request (200). The pin was right all along: `ed142fd` is `v0.36.0`.

**The worse defect was the early exit.** One unresolvable repository ended the loop, so the two
pins sorted after it (`aws-actions/configure-aws-credentials`, `trufflesecurity/trufflehog`) went
unchecked on `main`, and the issue-filing step never ran. A red scheduled job with no issue is the
state #57 was built to prevent.

**A trap the local test could not show:** `actions/checkout` persists the job token as an
`http.extraheader` for github.com, so `git ls-remote` inside the checkout would have authenticated
anyway and hit the same 403. `persist-credentials: false` removes it. It was verified by
dispatching the branch's workflow on a runner, not locally, because a local checkout carries no
such header.

**Rejected: keep the API and retry anonymously on 403.** That is two code paths where one works,
and the anonymous REST API is rate-limited at 60 requests an hour per IP on shared runner IPs.
`ls-remote` has no REST rate limit and returns peeled commits for annotated tags directly.

**Next:** S1-13, making `SCA gate / Scan + reconcile` and `SCA fixture detection (proves scanner
works)` required.

---

## 2026-09-28 — #87 — `fix/87_remove_mockserver_binary`

**In flight:** nothing unpushed.

**How it was found:** the first `main` emit of the new SCA lane (#85) carried 13 findings, all
against Go stdlib `go1.26.3`. `go.mod` targets 1.25, so no source in the tree could have
produced them. The BOM traced them to a 9 MB `mockserver` binary tracked at the root since
`0de70ec` (#79). The SCA scan did its job on its first day: it saw a component nobody had
reviewed.

**Checked before removing:** nothing uses it. Both docs run the server with
`go run ./cmd/mockserver`. No workflow, script or test executes the file. It is a macOS arm64
build, so it could never have run on a CI runner.

**Rejected: rewriting history.** The binary stays in `0de70ec`. Rewriting a public `main` breaks
every clone and fork, and the object is a stale build of reviewed source, not a secret. Untracking
it, plus an ignore rule, is proportionate.

**Next:** the first `sca-source` emit after merge should carry no `stdlib` component and 0 Grype
findings. Read it back rather than trusting the green job. Then #86 (pin check), then S1-13
(require the SCA contexts).

---

## 2026-09-28 — #84 — `feature/84_sbom_sca_port`

**In flight:** nothing unpushed. The PR is open. S1-6 is not required yet: it becomes a
required check only after it has been observed reporting on `main`, and the context names are
then read from the forge.

**Why a port, and what it cost.** #83 made this repository public, and the S1-6 plan was to
*call* `container-build-sign`'s reusables, which an internal repository no longer allows. The
owner chose to port rather than wait for `container-build-sign#342`. Six files plus two Python
helpers, copied from CBS `main` at `bf60405` **through the API**: the local sibling checkout was
on a feature branch, and copying the working tree would have ported unmerged code.

**Three edits the port could not avoid**, each marked `PORT(sparc-horizon)`:
- four composite-action references made local;
- `sca-emit-source.yml` defaulted its `bucket` input to the bucket's **name**. In a public
  repository that is a resource identifier, so it became a secret input;
- five `A && B || true` lines rewritten as `if` statements, because our pinned shellcheck
  reports SC2015 where upstream's lint does not. **Rejected: an actionlint ignore rule.** That
  is a suppression and needs owner approval; the rewrite behaves identically, because neither
  step runs under `set -e`.

**The canary was tightened after measuring it.** A floor of "2 CRITICAL" would have passed
with only x/crypto visible: v0.30.0 alone matches eight CRITICAL advisories. The assertion is
now a CRITICAL **per planted package**, read from the Grype report.

**The drift check cannot see upstream yet.** CBS is internal and the default token cannot read
it. Without a `CBS_READ_TOKEN` secret, the first scheduled run files an *unverifiable* issue.
That is deliberate, not a bug.

**Found, not fixed: a compiled `mockserver` binary (9 MB) is tracked at the repository root**,
committed in `0de70ec` (#79). Local Grype attributes 19 HIGH and 8 MEDIUM Go-stdlib advisories to
it, and none at CRITICAL, so it does not gate. The SCA evidence will carry them. It is out of
scope here, and the owner decides.

**Next:** watch the first `main` run of `SBOM + SCA`, then read back
`risk-sentinel/<date>/sparc-horizon/sca-source/` before calling S1-6 done. Then S1-13: add the
reported context names. S1-9 (the build-sign-publish port) goes with S1-8.

---

## 2026-09-28 — #42 — `fix/42_public_visibility`

**In flight:** nothing unpushed. The settings changes in this PR were applied to the repository
**before** it was written, by the owner and at the owner's direction; the PR records them.

**The line ceiling was measured per repository, not assumed.** Read-only through the SonarCloud
Web API, largest branch per project: private projects totalled **49,880**, and the 24 public ones
(about 253,000 lines) count for nothing. So the ceiling is a private-code budget the estate shares,
and a subscription increase would have bought headroom that the next repository to grow spends.

**Rejected: the larger subscription the last session chose, and excluding `demo/**`.** Both leave
the budget shared and finite. The owner's reasoning replaced them: Horizon is to be open-sourced
off SPARC, so nothing here needed to be private. Public on GitHub and in SonarCloud took the
private total to **40,791**. The two are separate switches — the GitHub flip alone left the Sonar
project private and still counted.

**Checked before the flip:** full history carries no account identifiers (one `us-east-1`
fallback default); no self-hosted runners; no `pull_request_target` or `workflow_run`; the emit
role trusts `ref:refs/heads/main` only (`sparc-iac/AWS/IAM/sparc_horizon_emit.tf`); the Sonar PR
job already skips fork PRs; no required check needs a secret. Two unfiled upstream defect reports
in `docs/dev/` became public with it — neither is a security defect.

**A consequence found after the flip, not before:** `container-build-sign` is internal, and a
public repository cannot call its reusable workflows. Nothing calls them yet; S1-6 and S1-9 will.
`container-build-sign#342` was filed for the line budget and is now blocking for that reason too.
It should have been on the pre-flight list — **a visibility change is checked against every
reusable workflow the repository calls, and every one it plans to.**

**Upstream checked 2026-09-28:** `dev-sec-ops-baseline` is public, so `secret-scan-hdf-emit.yml`
still resolves.

**Next:** this PR's merge is the first push to `main` since the Sonar project went public. If
SonarCloud analyses it and `SonarQube HDF emit` goes green, read the landed object back before
calling #42 item 5 closed. Item 4, coverage, stays open behind S1-4.

---

## 2026-09-24 — #42 — `fix/42_sonar_configuration`

**In flight:** nothing. Last of the stack, branched from #57. Merge order: #79, #57, #42.

**Three of #42's four tasks were already done** — the exclusions landed in #43 and
`sonar-project.properties` carries them. Checked before writing anything, rather than redoing
work. What remained was item 4 (coverage, which needs CI-based analysis, S1-4) and item 5 (the
cancelling analysis).

**Item 5's root cause is measured, and it has recurred.** The Compute Engine task for `main` says:
*"This analysis will make your organization 'risk-sentinel' reach the maximum allowed lines limit
of 50000. Current LOC usage is: 40718. LOC count in this analysis: 9553."* — `40718 + 9553 = 50271`,
**over by 271**. Same ceiling recorded on this issue on 2026-09-20, hit again as the code grew.
`main` has not been analysed since **02:44** and two merges are unanalysed.

**The in-repo levers were measured and rejected by the owner.** Excluding `demo/**` (1641 web
lines) would fit at 48,630; excluding workflows (1010 yaml) would fit at 49,261 but Sonar genuinely
checks those. Owner chose to raise the organization subscription instead, so
`sonar-project.properties` is untouched — the ceiling is an org setting every repo competes for,
and excluding real source to fit under it buys weeks, not a fix.

**The finding that mattered was not the one I went looking for.** The status row read
*"HDF evidence emitted: **0 artifacts**, blocked on the `risk-sentinel/*/sparc-horizon/*` role
(`sparc-iac#715`)"*. That issue **closed on 2026-09-19**, and `secret-scan-hdf-emit.yml` has landed
a dated object plus the `latest/` alias on **every merge since at least 2026-09-22** —
`upload: … s3://…/risk-sentinel/2026-09-24/sparc-horizon/trufflehog/`. The row had understated the
estate by five days.

That is the SR-3 defect from #48 in mirror image: a claim that no longer matched reality, this time
by claiming **less**. Worth naming, because an understated row is easy to leave — nobody is
embarrassed by it — and it is the same failure of the record either way. The row now says which
half of the evidence stream is live and which is stalled, and CA-7 says so too.

**The Sonar emit is failing correctly.** It refuses to stamp a new commit onto 02:44's findings
rather than back-date them, which is #13's guard doing exactly its job. The gap is visible
*because* it refuses.

**Documented for #63's finding**: SonarCloud applies a reduced rule set to test sources, so
`go:S1192` never fires in a `_test.go` file while `go:S3776` does. Recorded in
`sonar-project.properties` rather than left to be rediscovered — the classification is right, and
a green report over test code should not be read as the full rule set having run.

**Still open on #42 after this:** item 4, coverage, which needs the move to CI-based analysis
(S1-4) and is blocked behind analysis working at all.

---

## 2026-09-24 — #57 — `fix/57_verify_pinned_shas`

**In flight:** nothing. Second of the stack, branched from #79. Merge order: #79, #57, #42.

**All five pins are currently correct** — measured before writing anything, by resolving each SHA
through the GitHub API. So the check passes on today's state, which means it proves nothing until
it is shown to fail. Five mutations do that, and the first is #56's actual defect: `setup-go`
labelled `v6.0.0` while the SHA is `v7.0.0`. Also caught: a comment removed entirely, a major alias
(`v7`) in place of a specific version, a SHA no tag points at, and the matcher ceasing to match.

**The count floor is the one that matters.** The obvious implementation greps, loops and reports
success over an empty list the first time a file is renamed or the `uses:` spelling changes — the
same failure `ci.yml`'s `MIN_TESTED_PACKAGES` exists to defeat. It asserts at least five pins and
says so when it finds fewer.

**Scheduled, not required, and that is a trade rather than a preference.** Resolving a SHA means
calling `api.github.com` about somebody else's repository. Requiring it would make every pull
request here depend on an external service, which is exactly what #68 refused for
`vendored-contract-freshness.yml`. The cost is that drift is caught shortly after a merge rather
than before it. That is the right way round: a stale comment is a legibility defect, not a live
vulnerability, and blocking every merge on GitHub's API availability to catch it an hour sooner is
the worse failure. It runs on merges touching workflows, weekly, and on demand — twenty minutes
after the vendored-contract check so two scheduled jobs are not competing for one rate limit.

**An API error must not read as a pass.** A failed `gh api` call exits the job rather than being
treated as "no tags found", which would have reported a mislabelled pin as an unfindable one.

**SA-10 now cites the check.** The row claimed actions are pinned by SHA "so a bumped pin is a
reviewed diff", and that rests entirely on the comment being true — which nothing verified. Same
shape as SR-3 in #48, caught before it became an overclaim rather than after.

**Next in the stack:** #42 — Sonar configuration, which #63 added a finding to: `_test.go` files
are held to a reduced rule set.

---

## 2026-09-24 — #79 — `feature/79_mockserver_authz`

**In flight:** nothing. First of a stack — #57 branches from here and #42 from that, so each branch
carries its predecessors and the last PR holds the whole chain. Merge in order: #79, #57, #42.

**The mock decided refusals from a file.** `newServer` flattened each persona's committed
`tree.json` into a visibility map, so if the generator and `internal/authz` ever disagreed, the mock
sided with the generator — and `GET /v1/tree` returned bytes, which cannot demonstrate the one
thing the endpoint exists to show. It now builds the tree from `fixtures/oscal/ssp-*.json` and
answers both from `internal/authz`, the packages the service will use.

**#76 left this undone deliberately, and collecting on that debt was the point.** While the mock
walked goldens and `internal/authz` computed, the two could disagree observably. That check does
not disappear — `TestSubtreeMatchesTheFrozenPersonaGoldens` still pins the computed subtree to the
frozen goldens on every run. What goes away is a second, weaker implementation of the same rule.

**Two mutations exposed real gaps in what the tests proved, and both are now closed.**

*One.* Deleting the visibility check in `s.node()` failed **nothing**. The reason is precise rather
than alarming: each persona has its own `api/<persona>/heat/` directory, so a foreign node 404s
because the file is absent, not because authorization refused. The endpoint where authorization is
genuinely load-bearing is `chain`, whose goldens are **shared** across personas — and neutralising
*that* check does fail, with "a chain outside the caller's tree returned 200, want 404". Worth
knowing which of the two is actually protecting the response.

*Two.* Making `/v1/tree` serve the golden again also failed nothing, because the computed tree and
the golden agree — which is the whole point, so equality cannot distinguish them. `TestTreeIsComputedNotRead`
closes it by serving a filesystem with `api/<persona>/tree.json` **hidden**: if the handler still
answers correctly, it cannot have read it. That mutation now fails with "returned 404 with the
golden hidden — it is being read, not computed".

**The existing six tests needed two edits, both mechanical** — a `s.visible[id][node]` premise check
and a chain selector became `s.authz.Visible(party, node)`. Same assertions, asked of the
implementation instead of a map. The issue said an edit here would be a signal worth reading; it
read as "these tests assert the contract, not the mechanism", which is what they should do.

**The server now refuses to start without the OSCAL fixtures.** Starting anyway would make every
node invisible and every response a 404 — indistinguishable from a healthy mock that simply denies
you, which is the worst available failure.

**Next in the stack:** #57 — nothing checks that a pinned SHA is the version its comment claims.

---

## 2026-09-24 — #48 — `fix/48_npx_in_required_checks`

**In flight:** nothing. Chosen over more P1 code because P1's unblocked work is thin — the client
waits on `sparc#1181` and the mapping documents on `sparc#1154` — and because this one was not
merely a hotspot.

**SR-3 claimed something that was not true of this repository.** The row in
`nist-sp800-53-rev5-mapping.md` said Horizon installs with `--ignore-scripts` and calls binaries
directly "in place of `npx`". That was true of `sonarqube-hdf-emit.yml` and **false of
`contracts.yml`**, which ran five tools through `npx` inside two *required* status checks — 17
registry resolutions per run of a gate that decides whether a pull request can merge. A pin
constrains which package is fetched, not what its install lifecycle scripts do, so the pins that
were there were necessary and not sufficient. The overclaim is recorded in the mapping rather than
quietly corrected.

**The fix was already written, in the same file.** `fixture-props` carried the pattern with its
reasoning; the other five call sites had simply never been converted. One install per job replaces
one resolution per call.

**Verified by running it, not by reading it.** Installed both tool sets locally with
`--ignore-scripts`, confirmed the binaries `@redocly/cli` actually ships (`redocly`, `openapi`,
`js-yaml`) rather than assuming the names, and re-ran the namespace-schema job's assertions
through the direct binary: **17 passed, 0 failed**, the same numbers CI asserts. `js-yaml` reports
the same 11 paths.

**The guard is the part worth keeping.** The fix is one line from being undone by whoever adds the
next tool, and it would be undone inside a required check — so a step now fails the build if any
workflow invokes `npx`. Matching prose would have been worse than nothing: the step's own name and
error message mention npx, and a guard that trips on its explanation is one somebody disables. It
matches only where a command can begin, and is mutation-checked four ways — a bare call, a
`$(npx …)` substitution (the shape line 38 actually had), one after a pipe, all caught; a
commented-out one correctly ignored.

**I deleted a required check and every other check went green.** Rewriting the guard step used
`s[:start] + new`, which truncated everything after it — taking the `duplication` job
("Duplicated copies agree") with it. `gh pr checks` then reported **10 of 10 passing** and said
nothing about a required context that had stopped existing. Caught by noticing the count was 10
where previous PRs had 11, not by any check.

**Branch protection is what would actually have stopped it.** "Duplicated copies agree" is one of
the seven required contexts, and a required check that never reports blocks the merge, so the PR
could not have landed. The safety net held. What did *not* hold is the signal a reviewer looks at:
an all-green check list is **not** evidence that every required check ran, and nothing local says
otherwise.

No new guard was added for it. The protection ruleset already covers it, and an assertion pinning
the job set would fail on every legitimate removal — a check that cries wolf gets deleted. The
lesson is about the edit, not the pipeline: **a slice-and-replace on a config file needs the tail
put back, and the cheapest proof is comparing the parsed job set against `main`**, which is what
found it and what confirmed the restore.

**Next:** P1's unblocked remainder is thin. `cmd/mockserver` could be rewired onto
`internal/authz` — deliberately left out of #76 so the mock and the implementation can disagree
once, observably — or #57 (nothing verifies a pinned SHA matches its comment) and #42 (Sonar
configuration). Both upstream asks were checked today and are unmoved: `sparc#1154` since
2026-09-22, `sparc#1181` since 2026-09-23.

---

## 2026-09-24 — #76 — `feature/76_node_authz`

**In flight:** nothing. Second P1 slice; `internal/authz` decides visibility over #74's tree.

**Building the consumer found two defects in #74, which is the whole argument for building it.**
Both were invisible to #74's own tests and both were caught by the persona goldens frozen in #61 —
written before either package existed.

*One.* **The system tier was keyed on the wrong OSCAL element.** #74 built system nodes from
`inventory-items`, justified by the count: 20 items against 20 documented systems. The count was
right and the identity was wrong — the frozen goldens identify a system by its **component** uuid
and title. The rule that actually holds is better than either reading: **a system is a component
that has an inventory record.** That uses both halves of what `docs/03-data-model.md` names, gives
component identity, gives exactly 20, and excludes the inherited AWS component for the right
reason — it has no inventory record because it is not Horizon's system to inventory, which is what
makes it not a node, rather than a special case.

*Two.* **Sorting the system tier reordered it away from the contract.** `sortTree` sorted every
tier by name. Organizations and boundaries are assembled across documents and need an ordering, or
they follow the filesystem. Systems come from **one** document and already carry its declaration
order, which is both stable and meaningful. Sorting them cost nothing structurally and made the
tree disagree with the API it exists to serve.

**`Node.roles` in a response is the CALLER'S roles, not every role bound there.** The goldens
settle it — `so-ods-portal`'s boundary carries only `system-owner`, although an ISSO is bound there
too. Right twice over: the HUD asks "what may I do here", and listing every holder would disclose
an organization's staffing to anyone who can see the node. `internal/tree` keeps the full set
because the documents declare it and the recompute audit needs it; they are different questions.

**#74 threw away information it had.** `Node` is the frozen contract shape,
`additionalProperties: false`, so it cannot carry a party uuid — and the binding's party was simply
dropped after the role was attached. It is unrecoverable downstream, because a party bound at an
organization need not appear in any document beneath it. `tree.Result` now carries `Bindings`
beside the tree.

**Three things the design does not specify, recorded rather than assumed** (`docs/10-risks-decisions.md`):
how an OIDC subject maps to a party uuid — asserted by `docs/07-security.md`, specified nowhere,
and not expressible against fixtures whose parties carry no `external-ids`, props or emails;
sibling order in `children`, which the contract leaves open while the P0 goldens encode
`internal/fixtures`' own table order, determined by no document; and what a party bound at two
disjoint nodes should be shown, when `/v1/tree` returns exactly one `Node`.

**Mutation-checked.** Making visibility by mention rather than by position turns all three persona
goldens red plus the inheritance test; making an absent node answer differently from an
unauthorized one turns the refusal test red on all three of its assertions. The second is the
disclosure TM-1 is about, and it is the reason there is no `Exists` method to call.

**Next:** P1's remaining unblocked task is control-id normalisation against SPARC mapping documents
— the mappings are `sparc#1154` part 2, so only the local half is reachable. TM-1's other two
requirements need a signed bundle and the ledger (P2). `internal/sparc` stays blocked on
`sparc#1181`.

---

## 2026-09-24 — #74 — `feature/74_node_tree`

**In flight:** nothing. First P1 slice; `internal/tree` builds and tests against the OSCAL
fixtures, so nothing here waits on SPARC.

**The frozen contract decided the slice, not me.** `Node` in `api/openapi.yaml` makes `roles`
required, so a tree built without them is invalid by construction and splitting "tree" from
"roles" would have produced a package whose output no handler could serve. Tasks 3, 4 (partly)
and 5 of #16 therefore land together, and both of that epic's exit criteria are met.

**Role placement comes from the tier table in `docs/03-data-model.md`, and it had to.** Every role
holder in the fixtures is `member-of` the **organization** — AO, system owner and ISSO alike — so
membership cannot distinguish them. The rule is by role: AO binds at the organization, SO and ISO
at the boundary, and the system tier reads component `responsible-roles` through the inventory
item's `implemented-components`, because an inventory item carries no responsible-parties of its
own. Measured before writing any of it.

**`inventory-items` are the system tier, not `components`.** `CLAUDE.md` says
"`components`/`inventory-items`", which is ambiguous, and the counts settle it: 20 inventory items
against the federation's documented 20 systems, while the 27 components include the inherited AWS
platform. Building from components would have produced a 27-node tier that passes every structural
test and describes something that is not the federation.

**Bindings, not effective roles.** The contract calls the field "role bindings" and
`docs/07-security.md` says roles inherit downward — so inheritance is an authorization question
evaluated against a request, not something baked into the tree. Pre-expanding it would make the
tree lossy about where a role was *declared*, which is what the recompute audit asks. Owner
confirmed this reading before implementation.

**A divergence from the architecture doc, resolved in the doc rather than in silence.**
`docs/02-architecture.md` assigned "responsible-parties to node-scoped roles" to `internal/authz`,
and the contract forces bindings into `tree`. The line now reads: `tree` carries what each node
declares, `authz` turns it into a decision. `CLAUDE.md` is explicit that code contradicting a
design doc is a bug in one of them, never an accepted divergence.

**Five mutations, all caught.** A no-op `note()` turns the five finding tests red; binding AO at
the boundary names the exact wrong placement; building systems from components trips the count
test at 27 against 20; leaving `Roles` nil fails the frozen schema. That last one is the value of
compiling `Node` out of `api/openapi.yaml` in the test rather than restating its enums in Go —
restated enums would agree with whatever the builder believed.

**Two lint findings fixed rather than suppressed.** `.golangci.yml` keeps an empty gosec exclusion
set on purpose. G304 on `os.ReadFile` over a glob was answered by reading through an `fs.FS` rooted
at the fixture directory, so nothing outside it is reachable by construction — the property the
rule is actually about — and revive's unused parameter by deleting it.

**Left alone deliberately:** no NIST mapping row moves off `planned`. This slice *derives* the
bindings; it enforces nothing, and `docs/compliance/README.md` is explicit that a row with no
evidence stays planned. AC-2, AC-3 and AC-6 move when `internal/authz` can refuse something.

**Noticed, not fixed:** the status snapshot's "NIST control coverage: **0 documented**" row is
stale — `docs/compliance/` has existed since S0. Out of scope here; flagged rather than quietly
corrected or quietly ignored.

**Next:** `internal/authz` — OIDC subjects, downward inheritance and the node-scoped 404 over this
tree, which is TM-1's third requirement and needs nothing from SPARC either. `internal/sparc`
stays blocked on `sparc#1181`.

---

## 2026-09-24 — #72 — `fix/72_sonar_closed_findings`

**In flight:** nothing. This branches from `main`, not from #70's branch, so only one workflow PR
is open at a time — #71 is open and green but touches no workflow. **On merge, this entry and
#70's will both want the top of this file**; #70's is dated 2026-09-23 and belongs below this one.

**The PR-findings workflow reported a finding that had already been fixed.** PR #71 carried one
`go:S3776`, commit `3b61177` fixed it, and the next run still said `Reported 1 result(s)`. The
cause is that `issues/search` returns CLOSED issues unless told not to, and the count query never
said `resolved=false`. Measured on PR #71 after the fix landed: the query as written returned
`total=1` with `status: "CLOSED"`; with `resolved=false` it returned `0`.

**`hdf fetch` does not filter either**, so fixing only the count would still render stale findings
whenever something else was open. OHDF distinguishes them, and this was measured across two real
artifacts rather than assumed — PR #67's planted finding (Sonar OPEN) is `status: "failed"`, and
the same rule on #71 after the fix is `status: "passed"`. So the summary now counts and renders
`failed` only, and says out loud how many resolved results it left out.

**Found by using the thing.** #63 shipped with a scratch PR proving the reporting path on a planted
finding, which exercised the mechanism but not this: a finding going from open to closed *inside*
one pull request. The plant was never fixed, so the state that breaks it never arose. A proof built
from a fixture covers the path that fixture walks, and the first real use walked a different one.

**Why this matters more than the size of the diff.** The workflow exists so the report can be
believed without opening the dashboard. One listing of already-fixed findings teaches the reader to
check the dashboard anyway, which is the habit #63 removed. It is also #13's failure — stale data
attributed to current code — arriving from the opposite direction.

**Next:** **P1** (#16), `internal/tree` over the OSCAL fixtures. The client task waits on
`sparc#1181`; the tree builder and role mapping need nothing from SPARC.

---

## 2026-09-23 — #70 — `feature/70_correct_sparc_fixtures`

**In flight:** nothing.

**P1 was about to be built on a contract that does not exist.** `fixtures/sparc/` is P1's test
oracle, and `fixtures/README.md` already warned it was written from SPARC's API *documentation*.
Re-reading the documentation proves nothing, because that is where the fixtures came from — so
this was measured against `risk-sentinel/sparc` `origin/main` (`bb82c75f`), reading controllers
and serializers. Four things were wrong, and every one of them would have passed Horizon's tests:
the envelope (`{data, meta}`, not `{collection, endpoint, note, count, data}`), **no pagination at
all**, the route name (`authorization_boundary_memberships`), and an invented `oscal_party_uuid`.

**The invented field is the one that mattered.** `Organization#uuid` is `gen_random_uuid()` — the
model calls it "the stable audit identifier" — and the only `party_uuid` in SPARC's schema is on
`ssp_leveraged_authorizations`. The fixtures had encoded the assumption that SPARC hands Horizon
the join key relationally. It does not, and it should not: `ssp_documents[].uuid` is the single
OSCAL identifier in the whole relational half, and everything else the tree needs is inside the
document. That is `docs/03-data-model.md`'s architecture, now written down there explicitly so P1
does not rediscover it.

**Two corrections I made to myself, both from the same root cause.** I read
`render json: JSON.parse(json_data)` in the SSP controller and concluded the API returns OSCAL;
following the call through, `SspDocument#to_json_data` is `{document_name, controls}` — SPARC's
internal shape. The note already in `sparcapi.go` had this right. Then the owner pointed at the
API docs and Postman collection, which showed `?format=oscal` on `cdef_documents` — a parameter I
had not looked for at all, and which narrowed the upstream ask from "build OSCAL export" to
"extend a pattern that already works". **Inferring from one line instead of following the call is
the same mistake as inferring a tool's flags from a call site**, which this log already records
once. Twice now.

**Filed `sparc#1181`** — SSP, SAP, SAR and POA&M have OSCAL export services and `download_oscal`
web routes, but no `/api/v1` surface; the web routes need FIDO2/PIV session auth a service account
cannot hold, and party UUIDs are built *during* export rather than stored, so they cannot be
assembled from other endpoints. `sparc#895` is the accepted precedent for the same shape of gap.
Recorded as X-13.

**P1 is not blocked by it.** The OSCAL SSP fixtures carry the federation and organization parties
with `member-of-organizations`, and `responsible-parties` for AO, system owner and ISSO — exactly
P1's exit criterion. `internal/tree` and `internal/authz` can be built and tested locally; only the
*client* waits on `sparc#1181`. That is the slice to take next, and it was worth establishing
before writing any of it.

**The fixtures are now captured at `?items=5`.** SPARC's real defaults are 25, and 50 for
organizations, which nothing in this federation reaches — so fixtures at the default would be
single-page, and a client that ignored `meta` would pass all of them while truncating a real
federation. Same reasoning as the planted scanner fixtures: a check that cannot fail is not a
check. Three collections now span two pages, and `readPages` in the contract test walks them the
way a client must, asserting the meta adds up rather than trusting it.

**Mutation-checked, both new assertions.** Emitting page 1 only turns the join test red
(`5 rows across pages, meta.count says 7`); re-adding `oscal_party_uuid` turns the new
invented-field test red. The old `TestSPARCRowsCarryTheOSCALUUIDs` asserted the *wrong*
architecture — that boundary rows carry `oscal_ssp_uuid` — so it became
`TestSPARCRowsJoinToTheDocuments`, which asserts the join SPARC can actually serve.

**Next:** **P1** (#16), starting with `internal/tree` over the OSCAL fixtures — the tree builder and
the role mapping, both of which need nothing from SPARC. The client task waits on `sparc#1181`.

---

## 2026-09-23 — #68 — `feature/68_revendor_key_grammar`

**In flight:** nothing.

**SPARC accepted the `family-id` challenge, and Horizon did not notice for a day.** `sparc#1175`
merged as `1cb999b1`: `vocabulary-normalisers` is keyed by vocabulary **and** identifier kind, so
an opaque family is carried as issued. The contract gained two vectors holding
`b9691843-…` and `f2a38fbf-…` — **exactly the identifiers `internal/keys` already derived**, so the
divergence is closed rather than re-specified, and no UUID moved anywhere.
`internal/canonical.FamilyID` needed **no change**: it validated `^[A-Za-z]{2,3}$` then lowercased,
which is equivalent to the contract's "validate `^[a-z]{2,3}$` after lowercasing". Measured, not
assumed — a probe over `AC`/`ac`/`Ac`/`ACM`/`acm` under both vocabularies.

**The real finding is that nothing here could have noticed.**
`TestFamilyIDNormalisationDivergesFromTheContract` kept passing after the disagreement was
settled, because it asserts against the **vendored** copy. Its own failure message anticipated
this — *"either the rule changed here, or the disagreement is resolved and
`docs/dev/sparc-family-id-normalisation.md` is stale"* — and it was the second case, silently.
`TestVendoredContractMatchesItsProvenance` recomputes the digest, so nobody can edit the copy to
make a test pass; that proves it is **unmodified**, not **current**, and the two are easy to
conflate. It surfaced only because I read `sparc` by hand, which is not a process.

**The fix is a scheduled job, deliberately not a required check.** The contract is vendored so the
conformance suite needs no network; putting freshness in the gate would make every PR depend on a
sibling repository being reachable, which is the opposite of the reason for vendoring. So
`vendored-contract-freshness.yml` runs weekly, compares the vendored digest against upstream's
default branch, and **files an issue** — a scheduled job that only fails is one nobody sees. It
dedupes on a marker in the body, because a weekly duplicate trains everyone to ignore it. `sparc`
is **public**, so this needs no credential beyond the default token, used only to open an issue in
*this* repository; nothing writes to a sibling repo. It compares the **file digest, not the
commit**, so unrelated upstream commits do not cry wolf — verified live: upstream `main` has moved
to `bb82c75f` since `1cb999b1` without touching the file, and the check reports current.

**Rejected:** a `shellcheck disable=SC2016` for the markdown backticks in the issue body. The
suppression bar in `issue_rules.md` is high and this did not need to reach it — the body moved to
`.github/issue-templates/vendored-contract-stale.md` and is rendered with `sed`, so there are no
backticks in shell at all, plus an assertion that no `@PLACEHOLDER@` survived rendering. A
template that silently failed to render would file an issue full of placeholders, which reads as
a broken job rather than a real finding.

**Mutation-checked rather than assumed.** Restoring the pre-`1175` behaviour — unconditional
lowercase on an opaque family — turns **three** tests red across two packages, and the one that
catches it in `TestContractVectorsReproduce` is the new `cell-for-foreign-family` vector. Before
the re-vendor every vector used a NIST family, where lowercasing and the scoped rule agree, so
that mutation would have passed the whole vector set. That is the concrete value of re-vendoring,
and it is also exactly how the defect got into the shared contract in the first place.

**Added a floor, not just a non-empty check.** `TestContractVectorsReproduce` asserted only that
the contract carried *some* vectors, so a re-vendor that silently pulled a shorter set would still
report green against whatever remained — the same shape as `ci.yml`'s `MIN_TESTED_PACKAGES`. It
now requires at least 28.

**Next:** **P1** (#16) — SPARC client and tree builder, first Go code, carries S1's scanners, and
inherits TM-11 and #49's measured `go-oscal` limitation. It reads this grammar, which is why this
went first. Otherwise the cleanups: #48 (five `npx` call sites in two required checks), #57 (pin
comments nothing verifies), #42 (Sonar configuration — #63 added that `_test.go` files are held to
a reduced rule set).

---

## 2026-09-22/23 — #63 — `feature/63_sonar_pr_findings`

**In flight:** nothing.

**`hdf fetch` scopes to a pull request, which I had wrongly inferred it could not.** I read the
emit workflow's invocation, saw only `--url --project-key --format --organization`, and concluded
the tool was project-scoped. The owner said otherwise; downloading the pinned binary and running
`--help` showed **both** `--branch` and `--pull-request`. Inference from a call site is not
measurement of a tool, and the cost of the error was proposing a worse design — raw issue JSON
for the development loop instead of the OHDF the question actually asked for.

**`--pull-request`, not `--branch`.** SonarCloud runs *pull request* analysis for these, so a
branch-scoped fetch would look for an analysis that may not exist for a short-lived branch — and
an absent analysis returns an empty result that converts into a clean-looking report, which is
the failure this estate already knows by heart.

**The trap that would have made this quietly useless:** on a `pull_request` event `GITHUB_SHA` is
the **merge commit**, which SonarCloud never analysed. A wait keyed on it times out on every run,
and the tempting fix for a wait that always times out is to delete the wait — which reintroduces
#13. It waits on `pull_request.head.sha`.

**The workflow's first run failed, and both causes were real.** It is its own first exercise, and
that is the only verification that counts for it. What it caught:

*One.* `api/project_analyses/search?…&pullRequest=<n>` **silently ignores the `pullRequest`
parameter** and answers about the default branch. The wait polled for PR #66's head and was handed
`f753a1f` — main's merge of #65. Not an error, not an empty result: a confident answer to a
different question. Had the match been any looser it would have fetched **main's** findings and
filed them as this PR's, which is #13 wearing a new hat. The endpoint that actually reports
per-PR analyses is `api/project_pull_requests/list`, which carries `commit.sha` and
`analysisDate`; it was checked against the live API before being trusted this time.

The date-only fallback went with it. A PR entry exists from its first analysis onward, so matching
on the date alone would have accepted an analysis of an *earlier commit on this same PR*. There is
now no fallback: if the API stops reporting `commit.sha` the job fails loudly rather than
attributing findings to code they were not derived from.

*Two.* **`hdf fetch sonarqube` exits 1 on a clean scan** — `invalid SonarQube structure: missing
or invalid issues field`, when the field is present and simply empty. Reproduced on the pinned
`v3.5.1` and on `v3.7.0`, so it is not a regression. Measured side by side on this project: PR #62
(6 issues) converts, PR #60 and #66 (0 issues) both fail. So the tool cannot be run
unconditionally in CI, which is the only place it earns its keep, and the obvious workaround
(`|| true`) would suppress auth failures and wrong project keys along with the good news. Written
up in [`hdf-cli-empty-sonarqube-result.md`](hdf-cli-empty-sonarqube-result.md); **not filed** —
third party, owner's call, same standing as the `go-oscal` report. The report also carries a
confirmed second defect found in the same runs: rule enrichment 400s because `rules/show` is
called without the `organization` parameter SonarCloud requires, although `--organization` was
supplied.

**Proving the reporting path cost a third measurement.** PR #66 is clean, so its own run
exercises only the zero-finding path. Scratch PR #67 planted a `go:S1192` finding — and the first
attempt reported nothing, because the plant went into a `_test.go` file to protect the coverage
floor. `new_lines` was 18, so the file *was* analysed; `new_violations` was 0. This repository's
`sonar-project.properties` sets `sonar.test.inclusions=**/*_test.go`, and SonarCloud applies a
**reduced rule set** to test sources. Worth knowing for **#42**: test code is held to a smaller
rule set than production code, so a finding class can be absent from `_test.go` without anything
being wrong. Moved to a production file with a test covering it, the full path ran — fetch, one
result rendered, artifact uploaded, and the download parses as OHDF. #67 is closed and deleted.

The workaround is a skip guarded by a count read from `issues/search` directly, marked in the
workflow for removal when the pin can move. That count is not only a guard: it is a **second,
independent source for the number**, and the job now fails if the API reports findings while the
OHDF carries none. The failure this workflow most needs to defeat is an empty result that reads as
a clean report, and until now it had only one place to read that number from.

**Reported, never gated.** The count is printed and never asserted: a PR with no findings is the
normal case, and asserting a non-zero count would make the job fail on good news. What *is*
asserted is that an analysis existed before the fetch. Whether maintainability findings should
fail a PR is a quality-gate change in the console and stays open deliberately.

**Kept off the evidence path.** A separate workflow rather than a `pull_request` trigger on the
emit, with no `id-token` and no bucket. The emit's own header gives two reasons it never runs on
PRs and both still hold; adding a trigger there would put a PR-scoped scan one edit from the
evidence bucket.

**Next:** the remaining cleanups — #48 (five `npx` call sites in two required checks), #57 (pin
comments nothing verifies), #42 (Sonar configuration) — or **P1** (#16), which carries S1's
scanners and inherits TM-11 and #49's measured `go-oscal` limitation as requirements.

---

## 2026-09-22 — #64 — `feature/64_p0_exit_checkpoint`

**In flight:** nothing. **P0's exit checkpoint.** r4 issued, superseding r3.

**The ledger r3 introduced had stopped being kept.** Five firings between r3 and this checkpoint
went unlogged — #37 and #36 on the key grammar, #49 on the trust boundary, #54 on peer
verification and deduplication, #61 as a judgement call — while the table read *"No firing is
currently outstanding."* They were reconstructed from `git log --merges`, which is exactly the
work the ledger exists to avoid. #31 chose checkpointing over per-merge re-attestation **on the
condition** that interim staleness stayed auditable, and that condition was not met.

**An empty ledger and an unmaintained one read identically.** That is the part worth keeping: the
failure is recorded in the ledger rather than corrected quietly, the ledger is now a step-8
obligation in `issue_rules.md`, and a checkpoint reconstructs from the log regardless rather than
trusting the table.

**Two findings added, both measured rather than reasoned.** TM-10 — two *conforming*
implementations derive different identifiers for one object, neither erroring; every one of the
26 shared vectors agreed and the divergence was in a type rule no vector exercises. TM-11 — a
trusted library drops content and validation passes **before and after**, so a pipeline that
validates at both ends sees green twice. Neither was reachable by thinking about the design; both
came from running something against it.

**The trust table gained two rows it should always have had**: the OSCAL type layer and SPARC's
shared key-grammar contract. A threat model that does not name what it trusts is a list of
someone else's problems, and these two were trusted silently.

**A defect of mine surfaced while writing the record.** #54's namespace adoption replaced the
namespace *string* through `docs/compliance/` and never recomputed the *derived identifiers*, so
`compliance/README.md` paired the registered URI with the provisional UUID, and every cdef
identifier still derived from the placeholder. Regenerating them needed the natural keys — and
**the keys had never been written down**. Nine of eighteen fell out of the documented convention
by brute force; the rest had to be named afresh. They are now a table in that README, because a
deterministic identifier whose key exists only in someone's memory is not reproducible, which is
the one property it is for.

**Attestations r1–r3 are left exactly as issued**, under the placeholder namespace. They were
correct when written, and a record edited after the fact is not evidence. Only the current
record's hash binding matches the document, which is how a reader tells which one is current
without consulting the table.

**Next:** P0's exit criteria are all that remain — `sparc-validate` against the fixtures
(`sparc#1154`, upstream and silent since 2026-09-19) and the OpenAPI review by both owners.
Neither is closable from here.

---

## 2026-09-22 — #61 — `feature/61_freeze_api_v0`

**In flight:** nothing. **P0's last task.** Every task in #15 is now done; what remains are the
phase's exit criteria, one of which is upstream.

**The spec was not reviewable, which is why "reviewed by both owners" had never happened.** It
was 120 lines with most responses reading `"200": { description: Ranked controls }`. Freezing
meant writing the contract: schemas for all eleven paths, bodies for the four writes, a shared
error shape, and the refusal rule.

**A refusal is a 404, never a 403.** `docs/07-security.md` already said every node-scoped call
authorizes against the node rather than the endpoint; it never said what the refusal looks like.
A 403 confirms a boundary exists, is called something particular, and by inference who owns it —
across organizations not meant to see each other. The cost, that a mistyped node id reads the
same, is accepted and written down rather than left to be rediscovered as a bug.

**`internal/project` is seeded rather than copied.** `docs/05` gives `StateAt` and `Roll` as
source, and the golden generator needs exactly them. A private copy inside the generator would
have put two implementations of one documented algorithm in the repository — the divergence the
key grammar exists to prevent, one layer up. The package doc names what is P2's and absent,
because that boundary will be under pressure.

**The goldens are built by parsing the OSCAL the same run emitted**, not from the generator's
state. That is the cheap version of the audit claim: if a response cannot be recomputed from
exported documents, it does not belong in the contract either. It also caught a real contract
bug — the `800-53` axis was rendering AWS Security Hub families beside NIST ones, which claims a
crosswalk this repository does not own (`sparc#1103`). They are off the axis now, and the
fixtures still carry them so the distinction stays exercised.

**The check that makes the freeze mean something**: 108 goldens validated against the schema each
path declares, in both directions — the contract cannot declare an endpoint the mock cannot
answer, and the mock cannot serve a shape the contract does not describe. It earned its keep
immediately, failing when the generated README appeared as an unmapped file.

**The mock enforces the 404 rule rather than describing it**, and that is tested through the
router as HTTP responses: an unseen node and an absent one return the same status *and the same
body*, because a difference in either is the leak in another form. A client written against a
lenient mock is a client that breaks on the real service.

**Surfaced, not invented:** `docs/05` weights rollups by FIPS 199 and never gives the weights.
`FIPSWeight` carries a documented default so the mock is reproducible, and `docs/10` now records
it as P2's to settle with users, because the weighting decides which boundary a person is told to
look at first.

**Next:** the **P0 exit checkpoint**. Two criteria left and one is upstream — `sparc-validate`
against the fixtures (`sparc#1154`, no response since 2026-09-19) and the OpenAPI review by both
owners. #31's threat-model staleness ledger folds in at the same point.

---

## 2026-09-22 — #59 — `feature/59_record_upstream_filings`

**In flight:** nothing. **Merge note:** #56 merged first, so both entries sit at the top of this
file; kept in date order per the rule above, this one newer because it records filings made after
that consolidation.

**Three filed upstream, and one of them existed because this table was wrong.**
`sparc#1175` carries the `family-id` disagreement; `sparc-iac#753` carries Horizon's ECS Fargate
runtime; `sparc#1154` got a comment saying the namespace schema it points at moved under it in
#55, and that `fixtures/sparc/` now gives its API-confirmation part something concrete to check.

**`sparc-iac#715` carried two asks and closed on one.** It covered the evidence boundary *and*
the Fargate deployment. The boundary was delivered and proven, the issue closed, and S2-3 went
with it — untracked for three days while the cross-repo table said in bold that nothing was
waiting on an unfiled ask. Nothing was blocked, because there is no image to deploy until S1.
The defect is the assertion, not the delay.

**The pattern worth keeping: a closed issue that carried more than one ask.** The closure is
legitimate, the remainder is invisible, and nothing in the row records that it ever had two
halves. Re-verifying against live issue state rather than against the table is what found it,
and that is now what the claim says it rests on.

**`sparc#1154` has had no response since 2026-09-19.** Not blocking — P0 closed without it — but
its three parts are what P1's client and the axis swap need, so it is watched rather than
assumed.

**Still unfiled, deliberately:** the `go-oscal` report. Third-party, owner's call, unchanged.

**Next:** unchanged — **freeze API v0 and stand up the mock server**, the last P0 task, then the
P0-exit checkpoint that #31 defers the threat-model staleness ledger to.

---

## 2026-09-22 — #56 — `feature/56_dependabot_consolidation`

**In flight:** nothing.

**Three Dependabot PRs consolidated into one, and one of them cannot be taken.**
`golang.org/x/text` v0.42.0 declares `go 1.26.0`; this module pins 1.25.0, `ci.yml` installs
1.25.x and `docs/08` ships `golang:1.25`. Taking it moves the module's Go line, the CI toolchain
and the shipped image together, which is a deployment decision. Closed with that reason and
**no `ignore:` entry** — Dependabot re-raising it weekly is honest, because the bump really is
available and really is blocked on a decision nobody has made, and an ignore entry would hide it
at the moment the Go line finally moves. No security pressure behind it either way: 1.25.13
already carries the fixes #49 found missing in 1.25.0.

**The pin comment beside `setup-go` had been wrong, and Dependabot would have propagated it.**
The SHA labelled `# v6.0.0` is v6.5.0. Dependabot resolves the SHA rather than reading the
comment — its title said "from 6.5.0" — and its diff then carried our wrong comment onto the
v7.0.0 SHA, so merging it unchanged would have pinned v7 while claiming v6.0.0. The comment is
the only human-readable half of a SHA pin, and SA-10's claim that "a bumped pin is a reviewed
diff" rests on it. Audited all five pinned actions: this was the only one lying. Guard filed as
**#57** rather than built here — it needs a token and API calls, which is more than a dependency
PR should carry.

**Next:** unchanged — **freeze API v0 and stand up the mock server**, the last P0 task, then the
P0-exit checkpoint. #55 (the namespace adoption) is open and waiting on review.

---

## 2026-09-22 — #54 — `feature/54_registered_namespace`

**In flight:** nothing.

**`sparc#1155` and `sparc#1161` both landed, and the namespace is not the one we asked about.**
The issue asked SPARC to confirm Horizon's placeholder or name the real one; the answer was
neither. SPARC had already registered `https://sparc.risk-sentinel.org/ns` in its own #1106 —
different host *and* path — so the change belonged here. The federation UUID
`9f434272-f796-589b-b972-954790395630` is **derived** from that URI rather than random, which is
the same construction `ProvisionalNamespace()` used, so adopting it was a constant rather than a
rework.

**The conformance check passed before any of this was written.** Our Go, pointed at the
registered namespace, reproduced all 26 of SPARC's regenerated vectors. That was worth running
first: it meant the reconciliation below was about rules, not about arithmetic.

**Reading their type rules found five divergences that no vector catches.** Four are acceptance
mismatches — period forms, decision dates, control-id prefix length and enhancement depth,
family-id length — and fail loudly. The fifth does not: the contract lowercases `family-id`
unconditionally, so `ACM` under an opaque vocabulary derives one identifier there and another
here, with neither side erroring. **UUID agreement over a fixed corpus is a weak check**; it
only exercises what somebody thought to write a vector for. The conformance test now drives the
contract's own regexes against our canonicalisers instead.

**Four adopted, one held.** We are no longer stricter than the shared grammar, because being
stricter means refusing to ingest an object a peer has already derived an identifier for — which
is why `DecisionDate` now accepts `2026-13-01`, matching a contract that types the field as
`^\d{4}-\d{2}-\d{2}$` and nothing more. The held one is `family-id`: lowercasing a foreign
authority's family is the defect #37 removed from control ids, and
[`sparc-family-id-normalisation.md`](sparc-family-id-normalisation.md) is written and waiting on
the owner, with the looseness above raised as a second, minor point.

**I had the divergence UUIDs wrong in the issue and in the first draft of that document** —
computed under the provisional namespace, before the adoption they were describing. Running the
reproducer rather than trusting what I had written caught it; #54 carries the correction. The
lesson is the one the `go-oscal` report already applied: a quoted value that was never executed
is a guess with good formatting.

**Every identifier in `fixtures/` changed** — 0 of 61 UUIDs in `ssp-ods-portal.json` survived,
which is the check worth running, because a survivor would have meant something was not deriving
under the namespace at all. The 18 AO decisions also moved off the quarter onto the day they
were decided, which is why this could not be split into "adopt the namespace" and "reconcile
later": freezing first would have frozen identifiers the contract calls malformed.

**Attestations were deliberately left alone.** They are dated records bound to a hash, so the
namespace change is a staleness trigger rather than an edit — #31 folds it into the P0-exit
checkpoint, which is now the next thing after the API freeze.

**Next:** **freeze API v0 and stand up the mock server**, the last P0 task. Then the P0-exit
checkpoint: the exit criterion is reachable for the first time, since the identifiers are final.

---

## 2026-09-21 — #49 — `feature/49_oscal_roundtrip_probe`

**In flight:** nothing.

**The re-test found something, which is the argument for having rescoped it.** #15 carried the
#26 obligation as "re-run the probe against the fixture federation". That would have been
circular — `fixtures/oscal/` was written by `go-oscal`, so it contains only fields `go-oscal`
models, and neither thing the probe detects can occur against its own emitter. A green result
there would have been recorded as the measurement that cleared P1. Rescoped to eight published
NIST documents covering all seven models, and filed as #49.

**`go-oscal` collapses four OSCAL assemblies into one Go type, and my first report of it was
too narrow.** OSCAL defines `local-definitions` four times with four different shapes and gives
three of them the same schema title, "Local Definitions". `go-oscal` derives type names from
that title, so the three become one struct carrying the assessment-plan shape. The fourth is a
named `$ref`, which is why `PlanOfActionAndMilestonesLocalDefinitions` exists and the others do
not — the generator's parent-prefix disambiguation only has something to prefix with when the
parent is a named definition.

Two consequences, both now pinned by tests over an authored schema-valid document:
**reading**, a result loses `tasks` *and* `assessment-assets`; **writing**, the same struct
accepts `components`, `inventory-items` and `users` on an assessment-results document, where
OSCAL forbids them — the types produce a document `go-oscal`'s own validator rejects. The
second direction is the one a probe over other people's documents cannot find, because it is
about what Horizon could emit.

A scan of all 41 inline assembly names in the schema found **three** with more than one shape:
`entries` and `status` disambiguate correctly because OSCAL titles them differently;
`local-definitions` is the only collapse. Identical in the OSCAL 1.2.3 schema and in
`go-oscal`'s unreleased 1.2.3 types, so no version bump resolves it.

**The upstream report is written and not filed** —
[`go-oscal-local-definitions.md`](go-oscal-local-definitions.md), with a standalone reproducer
that was run as written rather than retyped into the document. Filing it is the owner's call,
it being a third-party repository. The sharpest line in it is the one found last: the
re-serialised document **still validates**, so a pipeline that schema-validates at both ends
sees green twice and has lost the assessment activities and assets a result recorded.

**The baseline is recorded, not asserted.** `internal/oscal/testdata/measurements.json` holds
every document against every supported version, regenerated with `-update` and reviewed as a
diff. A test written to a guess either fails on a true finding or hides one; this fails when
the measurement *changes*, which is the event worth a person's attention. The one known loss
is additionally pinned by name, so a second gap cannot be absorbed into an updated baseline.

**Cross-version decoding turned out to be a non-issue for this corpus** — every document
decodes identically under all four type packages, so the gap is a missing assembly rather than
version skew. That is a result about this corpus and not a guarantee, which is why
`internal/oscal` still rejects a version it has no types for instead of reaching for the
nearest.

**One of my own tests caught one of my own bugs.** `Model()` was returning whatever single
top-level key a document had, because that is what `go-oscal`'s helper does — right for a
generic tool, wrong for a consumer that acts on the answer. It now rejects a root that is not
an OSCAL model.

**The gate caught a regression I shipped in #36.** `govulncheck` reported three standard-library
vulnerabilities, reachable from this module. Cause: `x/text` v0.41.0 requires Go 1.25.0, so
`go mod tidy` rewrote the directive from `go 1.25` to `go 1.25.0` — and `setup-go` with
`go-version-file: go.mod` and `check-latest: false` then installed **exactly 1.25.0** instead of
the newest patch on the line. Pinning a Go patch pins its known defects, and nothing here would
ever have bumped it: Dependabot does not update a toolchain version in a workflow. `ci.yml` now
pins the **minor** and takes the newest patch, which also matches `golang:1.25` in
`docs/08-build-deploy.md` more closely than the old pin did. Verified: `go1.25.0` reports three
vulnerabilities, `go1.25.13` reports none, and the whole suite — including the fixture
regeneration check — passes under both 1.25.13 and 1.26.3.

**Nothing in CI would have found that.** `govulncheck` is in the verification gate and not in a
workflow; a person running the gate is the only reason it surfaced. That is the argument for
S1's `govulncheck` job, recorded here rather than acted on, because S1 owns it.

**Next:** **freeze API v0 and stand up the mock server** — the last P0 task, unblocked and
needing no decision. Then the P0-exit checkpoint that #31 defers the threat-model staleness
ledger to. `sparc#1155` remains the only thing between the fixtures and the exit criterion.

---

## 2026-09-20 — #36 — `feature/36_fixture_federation`

**In flight:** nothing.

**`sparc#1155` checked 2026-09-20: still open.** The fixtures were generated anyway, under a
namespace derived from the placeholder URI rather than an invented constant —
`uuidv5(url-namespace, "https://risk-sentinel.org/ns/sparc")` — so any implementation in any
language reaches the same provisional value from the same published string. When the real
namespace lands it is one line, a regeneration, and a re-measurement of anything stated against
the old identifiers. **The P0 exit criterion is not closed by this PR**: the regeneration check
measures stability, not finality, and `sparc-validate` has not run against the tree.

**Generating the fixtures forced a resolution rule that the grammar did not state.** `source-uuid`
resolves to the UUID of the back-matter resource a `source` names — but back-matter resource
UUIDs are otherwise arbitrary, so a fresh one per citing document would give the same catalog a
different qualifier in every SSP that referenced it. That is the opposite of what the qualifier
is for. The convention adopted, and now written into `docs/03`: **a resource naming an external
catalog or profile carries that document's own UUID.** It is a clarification within v1, not a
field-list change, so no v2 and no grammar bump.

**The `Key` return type was a design choice, not an accident.** Every entry point returns the
canonical field list alongside the UUID. The ports in `sparc#1161` will disagree with this
implementation eventually; a bare UUID says only *that* they diverged, and the field list says
*where*. It is also what makes `fixtures/key-vectors.v1.json` — 26 vectors, 10 assertions, 11
rejections, 2 join cases — recomputable rather than a recording of what the generator happened
to emit.

**Rejected: `math/rand` with a documented seed.** It would have needed a `gosec` exclusion
(G404) against `.golangci.yml`'s stated empty-exclusion steady state, and "seed 11" does not mean
the same sequence in Go, Ruby and Python. A ten-line splitmix64 does. The same reasoning settled
the one conversion `gosec` flagged (G115): a bound check that provably cannot fire, rather than a
`nolint` comment — the check is the argument, written where a reader needs it.

**Rejected: one evidence artifact per observation.** 112 files whose only purpose is to be
hashed. One scan bundle and one attestation per boundary is what a real continuous-monitoring
run produces anyway, and the digests are of bytes the same run actually wrote — so the chain
resource → observation → finding → risk → POA&M item can be walked rather than trusted.

**Not done, and deliberately:** no Sonar exclusion for the generated fixture JSON. #42 is open
and owns that surface; adding one here would be a suppression without the record
`issue_rules.md` requires.

**Sonar had opinions, and one of them was right.** The quality gate failed on Security Rating,
from two `npx` findings in the new `fixture-props` job — and `npx` is the exact thing SR-3 in
`docs/compliance/nist-sp800-53-rev5-mapping.md` already claims this repository does not do.
The job now installs with `--ignore-scripts` and calls the binary directly, matching
`sonarqube-hdf-emit.yml`. **The other jobs in `contracts.yml` still use `npx` and predate this
PR** — five call sites, two inside loops that resolve 17 packages per run of a required check.
**Filed as #48**, not folded into #42: that issue is suppression-shaped and lands as
`sonar-project.properties`, while #48 is a true positive with a code fix. A fixtures PR is not
where required checks get rewritten.

**Open, and needing the owner:** the third security finding is
`http://aws.amazon.com/ns/oscal` in `internal/fixtures/federation.go`, read as a cleartext
protocol. It is an OSCAL prop namespace — an identifier nothing dereferences — and rewriting
it to `https` produces a namespace AWS never issues, which breaks pass-through preservation.
Nothing was suppressed: the rationale is in the constant's doc comment and in PR #47, and the
disposition is the owner's to make in Sonar, where the platform records who decided.

**Next:** P0 has two tasks left — freeze API v0 with a mock server (unblocked, needs no
decision), and re-run the #26 round-trip probe against these fixtures before P1 builds
`internal/oscal`. The probe is now unblocked: SSP, profile and POA&M exist, which are exactly
the three models the spike could not exercise.

---

## 2026-09-20 — #37 — `feature/37_catalog_qualifier`

**In flight:** nothing.

**The grammar now partitions by catalog authority.** `source-uuid` — the UUID of the resolving
catalog or profile — is added to seven of the nine field lists, before `control-id`. Owner's
decision, provisional until a use case breaks it. Resolution is `control-implementation.source`
→ back-matter resource → **its UUID**, never the document-local `#fragment`, which would not
federate. Fallback when `source` is absent is the SSP's `import-profile`: component definitions
are component-scoped, while the profile holds the resolved control set and the ODP and org
statements.

**Amended v1 rather than bumping to v2**, against the document's own rule, on a verified fact:
nothing anywhere derives from v1's field lists, because the derivation needs the federation
namespace UUID and `sparc#1155` has not registered it. Recorded in the document as a one-time
exception, not a precedent.

**Corrected a claim I had made twice.** #37 item 3 and #42 both said the namespace schema
"rejects a spec-legal prop" because `ns` is required while OSCAL makes it optional. **That was
wrong**, and acting on it would have introduced a real weakness: the schema is a *selective*
validator applied only to props already in the sparc namespace, so relaxing `required: ns` would
let `{"name":"node-type","value":"boundary"}` validate as a sparc prop when an absent `ns` means
the NIST default. That is the spoofing the CI fixture guards against, in another form. The
constraint stays; the application rule is now stated in the schema description and in `docs/03`
so nobody applies it indiscriminately. 17/0 assertions unchanged.

**Canonicalisation is now scoped to a vocabulary.** `ACM.1` must not become `acm.1` — it would
still validate, still derive a UUID, and name nothing. `source-uuid` is what makes the vocabulary
decidable.

**Next:** #36's generator is unblocked. `sparc#1155` still blocks *freezing* the fixtures.

---

## 2026-09-20 — #13 follow-up — `fix/13_commit_time_without_checkout`

**In flight:** nothing.

**I broke the emit on `main` with #44 and this fixes it.** The wait step read the commit
timestamp with `git show -s`, and the `SonarQube -> HDF` job **has no checkout** — it talks to
SonarCloud and S3 and never needs the source. Every run failed with
`fatal: not a git repository`, exit 128, before reaching the wait logic at all.

**Why the PR could not catch it:** this workflow never runs on `pull_request` by design, so #44's
only real exercise was post-merge. That was stated in its own post-merge section, and the check
found the defect immediately — the process worked, the change was wrong.

**What I should have checked:** the job's own steps. The comment directly above them says the
project key is derived from `GITHUB_REPOSITORY` "rather than `github.event.repository.name`,
which is not populated on `schedule` runs" — a job that careful about context availability was
signalling a minimal footprint, and I assumed a checkout into it anyway.

**Fix:** read the commit timestamp from the GitHub API rather than git. Not from
`github.event.head_commit.timestamp` either, which is unpopulated on `schedule` runs — the same
trap the existing comment warns about. Verified by dispatch:
`committed 2026-09-20T14:34:42Z` resolves and the poll loop runs.

---

## 2026-09-20 — #13 — `fix/13_sonar_emit_race`

**In flight:** nothing. The emit workflow waits for the analysis of the current commit before
fetching.

**#13 was a race, not a shape mismatch.** That question had been open all day and is now settled
by experiment: the emit fails on push and **succeeds unchanged when re-run minutes later**. On
the #43 merge the analysis ran 14:19:54–14:20:10 while the job fetched at 14:20:00 and failed at
14:20:09 — one second early. `hdf-cli` was never wrong about the API shape; it was rejecting an
empty response.

**The evidence path is proven end to end.** A dispatched re-run emitted OHDF with **12 rule
types and 103 failed results** — 95 in `demo/`, 8 in `.github/workflows/` — schema-valid, with
commit and run provenance stamped on, to both the dated and `latest` bucket paths.

**Two flaws found while fixing it, both in my own work:**

- Waiting for the Sonar queue to drain is **not sufficient**. An empty queue can mean *not queued
  yet* rather than *finished*, if the push webhook has not been processed — so the first version
  of the fix would have read the previous commit's analysis and failed on a false negative. The
  condition is "does an analysis of THIS commit exist", polled, not "is the queue empty".
- A stale analysis is worse than no analysis. The Label step stamps the **current** commit onto
  whatever was fetched, so an older analysis produces evidence that is well-formed, schema-valid
  and attributed to code it was not derived from.

**The old guard could not have caught either.** `Resolve and verify` calls `api/components/show`,
which proves the project **exists** — a project that has never been analysed passes it. Confirmed
by dispatching against this branch: the new assertion fired with exactly that case.

**shellcheck earned itself immediately.** It caught a stray quote that a Python `.rstrip()` had
eaten out of the new step — a genuine syntax error, on the first bundle where shellcheck was
available locally.

**Next:** #37's qualifier shape still gates #36. The API v0 freeze remains unblocked.

---

## 2026-09-20 — #42 — `feature/42_sonar_exclusions`

**In flight:** nothing. `sonar-project.properties` added; #42 stays open for the analysis-method
decision and the post-limit re-test.

**Root cause of the Sonar failures, found from the console rather than the repo:** the
organization exceeds its SonarCloud line-of-code limit, so **every** internal project's analysis
fails regardless of size. Horizon is ~1,800 tracked lines, about **0.1%** of the counted total.
Filed upstream as `sparc-validate#410`: 89.5% of that repository's tracked lines are
`benchmarks/` XCCDF data (714K) and `.oscal-cache/` NIST catalogs (255K), neither of which is
source.

**Correction worth not repeating:** a first pass at those numbers counted the **working tree**
and blamed `overlays/` (215M) and `profiles/` (116M). Both are almost entirely **untracked**, so
they never reach a CI checkout. Count with `git ls-files` when the question is what CI analyses.

**Why this landed before analysis works:** the exclusions protect against findings nothing is
currently producing, which makes them look premature. They are not. The moment the org limit
clears, the first successful run reports the planted canaries in `tests/` and the CI-enforced
duplication in `demo/` as real findings, and someone resolves one.

**Deliberately not set:** `sonar.go.coverage.reportPaths`. Correct setting, but Automatic
Analysis does not run in the pipeline and can never read `coverage.out`. Setting it would imply
coverage is reported when it is not. Recorded as a comment in the file so the absence reads as a
decision rather than an oversight.

**Next:** #37's qualifier shape still gates #36. The API v0 freeze remains unblocked.

---

## 2026-09-20 — #40 — `feature/40_pin_shellcheck`

**In flight:** nothing. `contracts.yml` pins shellcheck; the collision plan's pin table replaces
the narrower §2.4b.

**Environment change worth not rediscovering: `shellcheck` is now installed on this machine.**
Every bundle before this one recorded workflow lint as "schema and expressions only — CI measures
the shellcheck half". **That is no longer true.** The canary fires locally and all workflows lint
with the integration active.

Two versions, because **v0.9.0 has no `darwin.aarch64` build**: 0.10.0 native at
`~/.local/bin/shellcheck`, and 0.9.0 (`darwin.x86_64`, Rosetta) at `~/.local/bin/shellcheck-0.9.0`
for parity with CI. Installed from release tarballs, not `brew`.

**Found while installing it:** CI's shellcheck was **unpinned** — whatever `ubuntu-latest`
shipped. Neither existing guard caught that: the presence check passes because some shellcheck is
there, and the canary passes because `SC2012` is stable. The lint's meaning could change between
two runs of identical code with every signal green. The job's own error text had anticipated it
("add a pinned shellcheck install to this job") without acting on it.

**Decided:** pin to **0.10.0** rather than to 0.9.0, the version CI happened to be running.
Pinning to an older release we would immediately want to leave is ceremony. Verified first that
the bump is behaviour-neutral here — both versions lint all six workflows at exit 0 and both fire
the canary — so this is a pin, not a silent upgrade.

**Next:** #37's qualifier shape is still with the owner, and gates #36. Unblocked: freezing API
v0 and the mock server, and #37 item 3.

---

## 2026-09-20 — #38 — `feature/38_go_toolchain_ci`

**In flight:** nothing. The Go toolchain, `ci.yml`, and `internal/canonical` are complete and
the gate passes locally.

**Found the hard way, and now encoded in the workflow:** `gofmt -l` **exits 0 while listing
unformatted files**. A `gofmt -l . && echo clean` reported success over a file gofmt was
actively rejecting — the exact failure the fixture and canary guards exist to prevent, committed
by the check itself. `ci.yml` asserts the list is empty rather than trusting the exit status, and
says why in a comment.

**Tooling installed outside the repo:** `golangci-lint` v2.6.2 and `actionlint` v1.7.12 via
`go install` — not `brew`, which is a hard guardrail. `golangci-lint` v2 uses a different config
schema from v1: `version: "2"`, `linters.default`, `linters.settings`, `formatters`, and
`excludes` must be `[]` rather than an empty key. `config verify` catches it.

**Still no shellcheck on this machine**, so actionlint's shellcheck integration is inactive
locally and CI measures that half. Unchanged from previous bundles.

**Decided:** the seed package is `internal/canonical` rather than a placeholder. CI asserting a
coverage floor over zero packages would be theatre, and the module needs a real package for the
assertion to mean anything. It carries only what #37 cannot change — separator rejection, period
and UUID forms, NFC — and deliberately **excludes control-id canonicalisation**, because that
rule is valid only within a vocabulary and #37 has not scoped it yet.

**Next:** #37's qualifier shape is with the owner. #36's derivation and generator wait on it.
Unblocked meanwhile: freezing API v0 and the mock server, and #37's item 3 (the schema
accepting an absent `ns`).

---

## 2026-09-20 — #31 — `feature/31_attestation_cadence`

**In flight:** nothing. Working tree clean at the point this entry was written; the bundle is
the cadence rule, r3, and the step 8 updates.

**Decided:** the cadence is **checkpoint at phase exit** while a contract-defining phase is
open — triggers unchanged, interim firings logged, a firing that contradicts a finding
re-issues at once. Options 2 and 3 from #31 were rejected: narrowing the triggers swaps a
bright line for a judgement call made by whoever would rather not re-attest, and re-issuing
per change erodes review quality within a week.

**Found while doing it, and worth not rediscovering:** resolving #31 *forced* an r3 whichever
option was chosen. The cadence rule is written in the Freshness section of the attested
document, and the current record's back-matter binds to that file's SHA-256, so recording any
cadence changes the hash and requires a new record. The rule that reduces re-attestation could
not be adopted without one more re-attestation. The expiry deliberately does **not** reset:
2027-03-18 is 180 days from the 2026-09-19 substantive review, and resetting on each revision
would make a bounded interval perpetual.

Also recovered by brute force, because it was written down nowhere: attestation UUIDs derive as
`uuidv5(uuidv5(URL, "https://risk-sentinel.org/ns/sparc"), "<kind>:threat-model-<review-date>")`,
with `resource:superseded-attestation-threat-model-<date>` for the supersession link. The
subject and process-of-record resource UUIDs are stable across revisions and were reused
verbatim; their keys are still unknown and were not needed.

**Upstream checked (2026-09-20):** unchanged from the entry below — `sparc#1155` and
`sparc#1161` both open.

**Next:** #31 stays **open** until the P0-exit checkpoint folds in anything further. The next
P0 slice is the fixture federation generator, which gates the #26 round-trip probe.

---

## 2026-09-20 — #33 — `feature/33_session_log`

**In flight:** this file, plus the step 8 bullet, the `CLAUDE.md` pointer, and the
`Developer_Collision_Avoidance_Plan.md` 2.4 extension. Nothing pushed yet.

**Decided:** a local [beads](https://github.com/steveyegge/beads) board was considered as a
second tracker and rejected. It has no GitHub Issues integration — its `git+https://` remote
stores Dolt's own history and never reads or writes issues — so hybridising means hand-maintained
dual entry. Its state is local, so CI cannot gate the drift the way `Duplicated copies agree`
gates the three existing axes. Six bindings keep issues on GitHub regardless: PR auto-close,
branch protection, cross-repo filing into sibling repositories, the org project board, the phase
milestones, and assessor visibility. Recorded here rather than in #33 only because the reasoning
is as useful as the conclusion. A local scratch layer below the issue grain remains available as
a separate decision, and would never mirror closed GitHub state.

**Next:** #31 (attestation cadence) or the fixture federation generator. See the entry below.

---

## 2026-09-19 — S0 close-out and the first three P0 slices — reconstructed

**This entry is reconstructed from git history, merged PRs and issue state, not written
contemporaneously.** Every merge below landed on 2026-09-19, so the session boundaries within
that day are not recoverable and have not been invented. It exists to give the rolling window a
floor, and it is the only entry in the file that was not written by the session it describes.

**Landed:** #5, #3, #7, #9 (S0 pipeline work), #14 (S0 close-out), #27 (#26 — OSCAL type layer),
#29 (#28 — threat model r2), #32 (#30 — UUIDv5 key grammar). `main` at `97685ca`.

**Position:** S0 complete. P0 three tasks done — the namespace schema landed early as S0-7, the
key grammar is normative, and the OSCAL type layer is decided. Three remain, tracked on #15.

**Decided, and not otherwise written down:** the Go reference implementation of the key grammar
was deferred to P1 rather than written in P0, because the first `.go` file in the repository
pulls S1's `go.mod`, CI and coverage obligations with it, and those should arrive with S1 rather
than ahead of it. Spike code ran in a scratch module outside the repository for the same reason.

**Open decision:** #31 — the threat model attestation tripped its own staleness triggers twice in
one day. **r2 is stale and is not to be read as current.** Recommendation on the issue is to
checkpoint at P0 exit.

**Upstream checked (2026-09-20):** `sparc#1155` open — the federation namespace UUID is
unregistered, so fixture UUIDs cannot be frozen, though the generator is buildable now.
`sparc#1161` open — Ruby and Python ports of the key grammar plus the shared test vectors.

**Next:** #31 closes the only currently-stale artifact and is cheap. The fixture federation
generator is the critical path to P1 — it gates the #26 round-trip probe, which exercised only 3
of 7 OSCAL models and never touched SSP, profile or POA&M, and SSP is the model Horizon leans on
hardest. Freezing the API and standing up the mock server is unblocked but off that path.
