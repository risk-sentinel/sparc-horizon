# NIST SP 800-53 rev 5 — control mapping

Horizon's own controls. Read [`README.md`](README.md) first: the layer definitions and
the rule that a claim is worth what its evidence says are there, not repeated here.

**Status values.** `implemented` — the control operates and an artifact proves it.
`partial` — it operates over part of its scope. `planned` — designed, not built; the
design reference is the only thing behind it. `inherited` — another repository's
control, recorded so the boundary is visible.

**Scope note.** Horizon is at the design and prototype-plan stage. There is now a little
application source — the identifier grammar and the fixture generator (#38, #36) — and
exactly one application-layer row has moved off `planned` because of it. Everything else
is still design. That ratio is expected to invert through phases P1–P3, and an application
row that reaches `implemented` without a code location is a defect in this table.

---

## Implemented — repository and pipeline

| Control | Title | Implementation | Evidence | Location |
|---|---|---|---|---|
| IA-5(7) | No embedded unencrypted static authenticators | TruffleHog in verified-only mode gates every push and PR. A planted synthetic credential under `tests/trufflehog-fixture/` must still be detected, so a regressed scanner is distinguishable from a clean repository — without it the two produce identical artifacts | `risk-sentinel/<date>/sparc-horizon/trufflehog/trufflehog-hdf.json`, and the `fixture-detection` job | `.github/workflows/secret-scan.yml`, `tests/trufflehog-fixture/` |
| SA-11 | Developer testing and evaluation | Scanning runs in the pipeline and its results are normalised to HDF and filed as evidence, rather than read off a green check | The emitted HDF, read back from the bucket | `.github/workflows/secret-scan-hdf-emit.yml` |
| SA-11(2) | Threat modeling and vulnerability analyses | A threat model and security architecture review of the design of record, recorded as a dated attestation with a 180-day expiry and six early-staleness triggers. **Eleven findings as of r4**, none marked mitigated — the correct result for a repository with no application code — each carried as a named requirement on the phase that builds the affected component. **Currency is checkpointed, not continuous:** while a phase whose deliverables are the contracts the model reasons about is open, a trigger firing is logged in the model's interim staleness ledger and folded in at phase exit rather than re-attested per merge. A firing that contradicts a finding re-issues immediately regardless, and the triggers themselves are not narrowed (#31). **The P0-exit checkpoint was performed 2026-09-22 and produced r4** (#64): five firings folded in, TM-10 and TM-11 added, and the inherited-trust table extended. It also found the interim ledger had not been maintained — the firings were reconstructed from the git log — so the ledger is now a step-8 obligation in `issue_rules.md`. **This row does not claim continuous currency**; it claims a checkpointed review whose gaps are countable | [`threat-model.md`](threat-model.md) and its current attestation record, which carries a native `expires` so the review is countable rather than merely filed. **The ledger is the evidence for the interim**, and says which areas read as stale and for how long — so this row is not read as claiming continuous currency | `docs/compliance/threat-model.md`, `docs/compliance/attestations/` |
| SA-11(7) | Verify scope of testing and evaluation | Four canaries assert the assessors are still assessing. The secret-scanning fixture proves detection is live; `tests/sca-fixture/` is an SBOM of two packages with published CRITICAL advisories, and the SCA gate must find a CRITICAL for **each** (#84); `tests/actionlint-fixture/` plants an `SC2012` defect that workflow lint must report, because `actionlint` exits 0 when `shellcheck` is absent — it skips the integration rather than reporting it; and `tests/govulncheck-fixture/` is a module, assembled at run time, that calls a symbol GO-2022-1059 names, which `govulncheck` must report at symbol level through the same gate as the real module (#111) | All three canary jobs fail the build when a plant stops being found | `tests/trufflehog-fixture/`, `tests/actionlint-fixture/`, `tests/sca-fixture/`, `tests/govulncheck-fixture/`, `.github/workflows/contracts.yml`, `.github/workflows/sca-fixture.yml`, `.github/workflows/govulncheck.yml` |
| CM-3 | Configuration change control | Every change goes through an issue, a branch, a plan approved before code, the verification gate, and a five-section PR. `pr-checklist.yml` fails on an unchecked box outside the test plan. **A release is a change too:** publishing the image needs the `production` environment's approval, given only after both architectures have been built, run and scanned (#113) | The PR record; the failing check when the template is not satisfied | `docs/dev/issue_rules.md`, `.github/PULL_REQUEST_TEMPLATE.md`, `.github/workflows/pr-checklist.yml`, `.github/workflows/build-sign-publish.yml` (`environment: production`) |
| CM-5 | Access restrictions for change | Branch protection ruleset on `main`, enforcement `active`: required reviews, required status checks with strict policy, and bypass limited to `pull_request` rather than `always`, so an administrator cannot push directly to the protected branch. **The repository is public**, so workflows from a fork PR run only after a maintainer approves them, for every external contributor; they receive no secrets, a read-only token, and no OIDC token, and the evidence role trusts `main` alone | Verified by attempting a direct push to `main` and reading the refusal — not by reading the ruleset back. The fork-PR approval policy is read back from `actions/permissions/fork-pr-contributor-approval` | Ruleset `main`; `.github/CODEOWNERS`; repository Actions settings |
| SA-10 | Developer configuration management | Third-party actions are pinned by commit SHA, not by tag. Tools are pinned by version and installed through checksum-verified paths: `actionlint` via the Go module proxy against `sum.golang.org`, `hdf-cli` by pinned release with checksum. **The version comment beside each SHA is verified against the tag it claims**, because that comment is the only part of a pin a reviewer reads and Dependabot carries a stale one across a bump rather than rewriting it | `action-pin-verification.yml` resolves every pinned SHA with anonymous `git ls-remote --tags` and fails on a mismatch, a missing comment, a major alias, or a SHA no tag points at. An upstream it **cannot resolve is a finding**, not an early exit, so one unreachable repository does not leave the rest unchecked (#86). It asserts the number of pins it checked (at least 15 since #113, which added the release pipeline's actions), so a matcher that stops matching cannot pass quietly. Since 2026-09-28 the forge also **refuses** any action not pinned to a full SHA (`sha_pinning_required`), so an unpinned `uses:` fails before it runs rather than being caught by review | `.github/workflows/`, `.github/workflows/action-pin-verification.yml` |
| SR-3 | Supply chain controls and processes | The same pinning, plus `npm install --ignore-scripts` with a direct binary call in place of `npx`, which would resolve a package from the registry on demand and run its install lifecycle scripts before the tool did anything. **A pin constrains which package is fetched, not what its install scripts do**, so both are required. Asserted rather than remembered: a check fails if any workflow invokes `npx` | The no-`npx` assertion in `contracts.yml`, which fails the build on a bare call, a `$(npx …)` substitution or one after a pipe (mutation-checked in #48) | `.github/workflows/contracts.yml`, `.github/workflows/sonarqube-hdf-emit.yml` |
| SR-11 | Component authenticity | Commits on `main` must be signed; the ruleset requires verified signatures | GitHub's signature verification on the branch | Ruleset `main` |
| AU-10 | Non-repudiation | Signed commits establish authorship of every change to the authorization-boundary record. Detached signatures over evidence are the application-layer half and are `planned` below | The signed history | Ruleset `main` |
| SI-2 | Flaw remediation | Dependabot opens PRs for `github-actions`, `gomod` (the service) and `gomod` under `tools/` (CI tool pins such as govulncheck). `govulncheck` fails any PR on which a vulnerable function is **reachable**, including through transitive modules no Dependabot PR names (#111). The image's CRITICAL/HIGH dispositions live in `container-baseline.yml`, each with a rationale, a NIST control, a reviewer and a review date; an acceptance past its review date fails validation instead of lapsing (#113). The baseline is empty: Trivy and Grype both report 0 on the image (2026-11-16) | Dependabot PR history; the `govulncheck (module)` check; `cmd/baseline` validating the baseline in every release | `.github/dependabot.yml`, `.github/workflows/govulncheck.yml`, `tools/go.mod`, `container-baseline.yml`, `internal/baseline/` |
| RA-5 | Vulnerability monitoring and scanning | **Partial.** Secret scanning is live and emits. Static analysis runs on both sides: findings for a pull request are fetched as OHDF before merge (`sonar-pr-findings.yml`, #63) and the default branch's are emitted as evidence after. SBOM and SCA (#84): Syft → CycloneDX, Grype + Trivy fs gating at CRITICAL, emitted from `main` to `risk-sentinel/<date>/sparc-horizon/sca-source/`. **`govulncheck`** gates every PR, `main` and a weekly run on reachable Go vulnerabilities, and fails a scan that analysed nothing (#111). **The image** is scanned by Trivy at CRITICAL/HIGH for each architecture before a release can be approved, against `container-baseline.yml`, and the gate fails if Trivy did not identify the OS or inventory packages (#113). Not yet emitted as HDF: govulncheck (no native hdf-cli source) and the image scan | The secret-scanning and SCA HDF; the govulncheck and verify job reports | `.github/workflows/`, `container-baseline.yml`, `docs/dev/Implementation_plan.md` phase S1 |
| CA-7 | Continuous monitoring | Scans run on push to `main` and on a weekly schedule, so evidence does not go stale between merges, and each run files a dated object plus a `latest/` alias | `risk-sentinel/<date>/…` and `risk-sentinel/latest/…`. **Half-live as of 2026-09-24**: the secret-scanning stream lands on every merge; the Sonar stream has not emitted since 02:44 because `main`'s analysis fails on an organization LOC ceiling (#42). The ceiling was cleared on 2026-09-28 by making the project public; the Sonar stream counts as live again only once an object from a new analysis has been read back. The gap is visible because the emit refuses rather than back-dating | `.github/workflows/secret-scan-hdf-emit.yml`, `.github/workflows/sonarqube-hdf-emit.yml` |
| SR-4 | Provenance | Emitted evidence is stamped with the scanner and its version, the repository, the commit, the ref, the run id, the scan mode and the finding count, so an artifact in the bucket can be tied back to the run that produced it | The HDF control tags in any emitted object | `dev-sec-ops-baseline` `tools/scan_receipt.py`, via the reusable |
| SR-4 | Provenance (consumed artifacts) | A vendored third-party contract records where it came from — upstream repository, path, commit and SHA-256 — and a test recomputes the digest, so a copy edited to make a test pass is a build failure. Because that proves the copy is *unmodified* rather than *current*, a scheduled job compares it against upstream and files an issue when they part | `TestVendoredContractMatchesItsProvenance` recomputes the digest on every run; the scheduled job's summary states the two digests and the upstream commit it compared | `internal/keys/testdata/PROVENANCE.json`, `internal/keys/conformance_test.go`, `.github/workflows/vendored-contract-freshness.yml` |
| SR-4 | Provenance (ported pipeline code) | The SBOM and SCA workflows and their composite actions are copied from `container-build-sign` (#84), with the upstream commit and each file's upstream SHA-256 recorded. **Weaker than the vendored contract, stated so:** the local copies carry marked edits, so nothing recomputes their digest — review of the `PORT(sparc-horizon)` markers is the control on the copy, and the scheduled drift check is the control on currency | The drift check's summary states current, stale or unverifiable, and files an issue on the last two | `.github/ported/PROVENANCE.json`, `.github/workflows/ported-workflow-drift.yml` |
| AC-6 | Least privilege | The emit role is scoped to this repository's prefix and deliberately not granted the `sparc/*` prefix the in-boundary producers hold, because Horizon sits above the SPARC authorization boundary. A write to the wrong boundary is refused rather than silently accepted | An attempted write outside the scoped prefix is denied | `.github/workflows/secret-scan-hdf-emit.yml`; role owned by `sparc-iac` |
| CM-7 | Least functionality | The image is a root filesystem of four Red Hat UBI 10 packages (`filesystem`, `redhat-release`, `setup`, `tzdata`) plus one static Go binary: no shell, no utilities, no shared libraries, no package manager. Built with `dnf --installroot`, so the rpm database lists exactly what is present (#108) | `tests/container-smoke/smoke.sh` asserts `/bin/sh` is absent, failing only for that reason, on every PR and in each architecture's pre-release verify | `Dockerfile`, `tests/container-smoke/smoke.sh`, `.github/workflows/container.yml` |
| AC-6 | Least privilege (container) | The image runs as uid 1001, and its smoke runs it with a read-only root filesystem, all capabilities dropped and `no-new-privileges` — the posture every deployment must keep, first the ECS task definition (sparc-iac#753) | `smoke.sh` asserts the image user is `1001:1001` and the running process uid is 1001 | `Dockerfile`, `tests/container-smoke/smoke.sh` |
| SI-7 | Software integrity (image) | **Partial: wired, not yet exercised.** Each release is signed with Sigstore keyless signing, with the identity constrained to this repository's `build-sign-publish.yml` at a `v*` tag, in Docker Hub and ECR; the signature and the CycloneDX attestation are verified in both registries before the release is created. The bytes published are the ones the verify jobs ran and scanned; nothing is rebuilt after approval (#113) | First produced by the first tagged release; until then this row is a design claim | `.github/workflows/build-sign-publish.yml` |
| CM-8 | System component inventory (image) | **Partial: wired, not yet exercised.** Each release attests a CycloneDX SBOM of the published image to both registries and attaches it to the GitHub Release; the run fails if the SBOM has no components (#113) | First produced by the first tagged release | `.github/workflows/build-sign-publish.yml` |
| IA-5 | Authenticator management | CI authenticates to AWS by OIDC federation and receives short-lived credentials. No static access key exists to rotate, leak or scan for | The workflow's `id-token: write` permission and role assumption | `.github/workflows/` |
| SC-28 | Protection of information at rest | Evidence uploads send `x-amz-server-side-encryption: aws:kms` on the request rather than relying on the bucket default, because the bucket policy tests the request header and default encryption does not populate the condition key (#10) | `ServerSideEncryption: aws:kms` on the landed object, read back with `head-object` | `.github/workflows/secret-scan-hdf-emit.yml`, `.github/workflows/sonarqube-hdf-emit.yml` |

> **SR-3 was wider than its evidence until #48.** The row claimed `--ignore-scripts` with a direct
> binary call for this repository; that was true of `sonarqube-hdf-emit.yml` and false of
> `contracts.yml`, which ran five tools through `npx` inside two **required** status checks — 17
> registry resolutions per run of a gate that decides whether a pull request can merge. The claim
> is now true of every workflow, and a check asserts it rather than a reader remembering it.
> Recorded here rather than corrected silently: a mapping that quietly widens and narrows is worth
> less than one that says when it was wrong.

## Partial — application layer

| Control | Title | Status | Implementation | Evidence | Location |
|---|---|---|---|---|---|
| SI-10 | Information input validation | `partial` | Every field an identifier is derived from is validated and canonicalised before it is hashed, and **rejected rather than repaired** when it does not conform: a value carrying the unit separator, a control identifier outside its issuing vocabulary, a malformed period, a component that is not a UUID, an unresolved `source-uuid`. Rejection is the design choice — a repaired identifier still validates, still derives a UUID, and may name the wrong object. **Document-level validation starts here too** (#49): `internal/oscal` reads the OSCAL version and model a document declares and **rejects both when unrecognised** — an unsupported version is refused rather than decoded with the nearest types, and a root that is not an OSCAL model is refused rather than named. **The mock now reads documents a tester supplies** (#120): `internal/view` reads only under `-dir` through an `os.Root`, caps each file at 64 MiB, applies the same version and model refusals, and reports every document that does not decode or link instead of repairing it. **What is still `planned`** is full schema validation on ingestion, which arrives with P1's adapters | Over seventy rejection cases across the `internal/canonical` and `internal/keys` tests — 76 at the time of writing, counted by hand — of which **11 are published** in `fixtures/key-vectors.v1.json`, so the Ruby and Python ports inherit the same refusals rather than re-deciding them | `internal/canonical/`, `internal/keys/`, `internal/oscal/`, `internal/view/`, `fixtures/key-vectors.v1.json` |
| SC-18 | Mobile code | `partial` | The browser runs only the HUD's own script. Every HUD response carries a Content-Security-Policy allowing script and style from its own origin, nothing inline, connections to its own origin only, and no framing; API responses carry `default-src 'none'`. The looser policy the throwaway demos need is confined to `/demo/`. **Partial** because the mock serves it; `cmd/horizon` and the S2 deployment must carry the same policy | CI fails on any violation Chrome raises, over every persona and two corpora; a planted inline style was shown to fail it (#122). `TestEachSurfaceCarriesItsOwnPolicy` fails without the policy | `cmd/mockserver/main.go` (`cspHUD`, `secureHeaders`), `web/e2e/hud.spec.ts`, `.github/workflows/container.yml` |
| SI-15 | Information output filtering | `partial` | Strings from OSCAL documents, which other parties author, reach the page only as text: every element is built through one helper that appends text nodes, and ESLint forbids `innerHTML`, `outerHTML` and `insertAdjacentHTML`. Route values from the URL are validated against fixed patterns and dropped when malformed; identifiers are percent-encoded into API paths. **Partial:** the HUD side only | A planted `innerHTML` fails the lint gate (#122); `model.test.ts` drops a malformed route; `api.test.ts` shows an id cannot reach another path | `web/src/dom.ts`, `web/eslint.config.js`, `web/src/model.ts` (`parseRoute`), `.github/workflows/web.yml` |
| SC-8 | Transmission confidentiality and integrity | `partial` | **The SPARC client (#124).** Every request to SPARC is HTTPS at TLS 1.2 or later, verified against the system trust roots. Plain http is refused on every host, loopback included, and the shipped code has no flag, variable or option that relaxes it or loads a CA of its own. A redirect to another scheme or host is refused. Owner decisions, 2026-11-19: no mTLS unless a FedRAMP requirement calls for it; no per-deployment CA file, with trust following SPARC's trust-store model (`sparc#1354`) when it lands. **Partial** because federation peers (P6) are not built and FIPS 140 mode for the TLS stack is not yet configured | Tests that refuse http on every host, an untrusted certificate, an off-host redirect, and assert the configured TLS floor; each shown failing on a planted defect | `internal/sparc/sparc.go`, `internal/sparc/sparc_test.go` |
| IA-5 | Authenticator management | `partial` | **The SPARC client's token (#124).** Read from a file, never a flag. A file group or others can read is refused, and so is a symlink, FIFO or other non-regular file, before it is opened. A token with whitespace or a control character is refused before it reaches a header, and the token never appears in a log or an error. **Partial** because issuance, rotation and secret-store custody belong to the deployment (S2) | Tests for each refusal, and one that a refused token is absent from the error; each shown failing on a planted defect | `cmd/sparcpull/main.go`, `cmd/sparcpull/main_test.go`, `cmd/sparcpull/fifo_test.go` |
| AC-3 | Access enforcement | `partial` | **Node authorization (#76).** `authz.Visible` decides against the node the request names; there is no variant that takes a path, a resource kind or a session. A node the caller holds nothing on and a node that does not exist return the same answer through the same call. The mock applies it on every read endpoint, including the OSCAL export and the documents it links (#117: the export had checked only that the persona existed). **Partial** because the caller is a party UUID chosen by the mock's persona switch: there is no authenticated subject until the OIDC mapping is decided (`docs/10-risks-decisions.md`) and `cmd/horizon` exists | Shown failing on a planted defect, a `Visible` that ignored the named node: `TestRefusalIsIndistinguishableFromAbsence` and `TestOrganizationsDoNotOverlap` in `internal/authz`, and four `cmd/mockserver` tests including `TestExportFollowsTheSameRule` and `TestUnseenNodeAndAbsentNodeAreIndistinguishable` (#153) | `internal/authz/decide.go` (`Visible`), `internal/authz/decide_test.go`, `cmd/mockserver/export_test.go` |
| AC-6 | Least privilege | `partial` | **Node authorization (#76).** A role binds to one node and inherits downward only: the check walks from the named node toward the root, so a binding never reaches a node above it, and a system owner cannot see the organization over its boundary. Effective roles are returned per node and per caller, so a response does not list other role holders. **Partial** for the same reason as AC-3: no authenticated subject yet | Shown failing on a planted defect, a binding that also granted its ancestors: `TestRefusalIsIndistinguishableFromAbsence` is the one test that catches it (#153) | `internal/authz/decide.go` (`holdsAtOrAbove`, `Roles`), `internal/authz/decide_test.go` |
| AC-2 | Account management | `partial` | **No Horizon accounts; roles follow the documents (#155, #156).** Identity comes from the agency IdP and roles from `responsible-parties`, so account state is a consequence of document edits. A signed-in user holds a role only through a party whose `external-ids` name their `(issuer, subject)`. `sparcpull` reports every grant a pull adds, removes, or repoints to another user, apart from content edits. **Partial** because no one signs in yet (`cmd/horizon`), and grant changes are logged, not yet recorded in the ledger (P2) | Shown failing on planted defects: an untrusted or normalised issuer, a contested subject kept, a drifted party kept, a repoint not reported (#156); grants keyed by role only, a pruned SSP not retired (#155) | `internal/tree/identity.go`, `internal/authz/decide.go` (`Party`), `internal/grants/grants.go`, `internal/sparc/pull.go` |
| IA-2, IA-8 | Identification and authentication | `partial` | **The identity join (#156).** A user is identified by the `(issuer, subject)` the IdP asserts, resolved to the party whose `external-ids` name it, under an issuer the operator configures (`-issuer`), matched exactly. An unknown subject, one two parties claim, and a party two SSPs declare differently resolve to no one; an email or name is never used instead. Non-organisational users take the same path. **Partial** because the OIDC login that calls it is `cmd/horizon`'s, which does not exist; the mock picks a party directly | `TestOnlyATrustedIssuerExactlyAsWrittenCounts`, `TestASubjectTwoPartiesClaimIdentifiesNeither`, `TestAPartyDeclaredDifferentlyInTwoSSPsKeepsNone`, `TestASubjectTwoPartiesClaimResolvesToNeither`, each shown failing on a planted defect (#156) | `internal/tree/identity.go`, `internal/authz/decide.go` (`Party`), `internal/tree/identity_test.go`, `internal/authz/subject_test.go` |

**Why this is one row and not three.** The same code is also the reason two federated peers
cannot mint different identifiers for one object, which is an integrity property rather than an
input-validation one. It is claimed once, here, under the control whose scope it actually sits
in; SI-7 stays `planned` until evidence resources are hashed and verified by running code rather
than by a fixture generator.

---

### One thing this table must keep saying out loud

Evidence for any row above is the artifact in the bucket, or the `upload: … to s3://` line in
the log — never the colour of the check. Every emit path in the estate carried
`continue-on-error: true` on the credential step, so a refused write left the workflow
**green** and the GitHub API reported the step as `success`. An estate-wide outage ran for
roughly forty minutes behind green checks on 2026-09-19 (`sparc-iac#719`).

Since #18's S1 close-out (2026-12-04), Horizon's own two emit paths fail when the role
cannot be assumed: `sonarqube-hdf-emit.yml` and `sca-emit-source.yml` (the latter a marked
`PORT(sparc-horizon)` edit until container-build-sign#417 is re-ported). **The secret-scan
emit still masks it**: it calls dev-sec-ops-baseline's reusable `secret-scan-hdf.yml`, whose
credential step keeps the flag (dev-sec-ops-baseline#102). For that path the log line is still the only evidence.

---

## Planned — application layer

No code exists for these yet. The design reference is the whole basis for the row, and
each becomes a step-9 obligation on the issue that implements it.

| Control | Title | Design | Reference |
|---|---|---|---|
| AU-2, AU-3 | Event logging, content of audit records | The ledger is append-only and records the decision, its inputs and its actor. Projections are materialised from it and rebuildable. **Its first event type is detected already:** `sparcpull` logs every role grant an SSP gains or loses, apart from content edits (#155, `internal/grants`). That is a log line, not an audit record, so these stay `planned` until the ledger keeps it | `docs/05-projection-engine.md` |
| AU-9 | Protection of audit information | The ledger is hash-chained; exports carry the chain head, so a truncated or edited export is detectable by recomputation rather than by trust | `docs/05-projection-engine.md`, `docs/07-security.md` |
| AU-10 | Non-repudiation | Detached signatures over JCS-canonical (RFC 8785) JSON, with `signed-by` recorded in the namespace props | `docs/06-attestation-workflow.md` |
| SC-8 | Transmission confidentiality and integrity | **Federation peers (P6)**: transport to peer SPARC instances over the existing federation trust fabric; bundles verified before ingestion. The SPARC client's half is `partial` above (#124) | `docs/07-security.md` |
| SC-12, SC-13 | Key establishment and management, cryptographic protection | Signing certificate and key referenced by `HORIZON_SIGNING_CERT`, held in the platform secret store — the store itself is inherited | `docs/08-build-deploy.md` |
| SI-7 | Software, firmware and information integrity | Evidence resources are hashed in back-matter; the chain from resource to observation to finding to risk to POA&M item is fixed and verifiable | `docs/06-attestation-workflow.md` |
| SI-10 | Information input validation | **Partial — see the row above.** What remains planned is validation of *documents* on ingestion; what exists is validation of the *fields* an identifier is derived from | `docs/03-data-model.md`, `schemas/` |
| CA-5 | Plan of action and milestones | POA&M items are first-class in the evidence chain, and an open milestone before the projection date is one of the three ways a control reads as down | `docs/05-projection-engine.md` |
| CA-7 | Continuous monitoring | The projection engine *is* the continuous-monitoring answer: state on date X, with expiry driven by the observation's native `expires` | `docs/05-projection-engine.md` |
| CM-2 | Baseline configuration | The container and env-var contract | `docs/08-build-deploy.md` |
| **What-if isolation** | *(no single 800-53 id)* | Overlays are copy-on-write, never persisted, and cannot write to the ledger or emit OSCAL or `saf attest` files. Stated as a security property, so the threat model (#12) has to show what **enforces** it rather than what intends it | `docs/06-attestation-workflow.md`, `docs/07-security.md` |

---

## Inherited — platform and pipeline

Recorded so the boundary is visible. Horizon claims none of these. The inherited rows are
per deployment (#168); the table below is the first, AWS (ECS Fargate in AWS commercial).
Another platform's deployment adds its own table.

| Area | Owner | AWS component | 800-53 attribution |
|---|---|---|---|
| ECS Fargate service, task definition, task role | `sparc-iac` | Amazon EC2 Container Service | Pending `sparc#1103` |
| Evidence bucket, its policy and default encryption | `sparc-iac` | Amazon Simple Storage Service | Pending `sparc#1103` |
| KMS key for evidence at rest | `sparc-iac` | AWS Key Management Service | Pending `sparc#1103` |
| Emit role, OIDC trust policy | `sparc-iac` | AWS Identity and Access Management, AWS Security Token Service | Pending `sparc#1103` |
| Secret store for the signing key and OIDC client secret | `sparc-iac` | AWS Secrets Manager | Pending `sparc#1103` |
| Load balancer terminating TLS | `sparc-iac` | Elastic Load Balancing v2 | Pending `sparc#1103` |
| Service logs | `sparc-iac` | Amazon CloudWatch Logs | Pending `sparc#1103` |
| Image registry | `container-build-sign` | Amazon Elastic Container Registry | Pending `sparc#1103` |
| Image build, scan, SBOM, signature | `container-build-sign` | — | CM-14, SR-4, SR-11 at that repository |

**Why "pending" rather than a control id.** The AWS component definitions imported by
`oscal/cdefs/sparc-horizon.oscal.json` carry control implementations keyed to **AWS
Security Hub control ids**, not to 800-53. Writing that crosswalk here would be Horizon
authoring a mapping, which belongs to `sparc` — and is unnecessary, because SPARC already
ships the Security Hub to 800-53 rev 5 converter and ingests the AWS Labs definitions at
runtime.

The blocker is upstream and specific: `sparc#1103` reports those definitions importing as
a document with zero controls, so the converter has nothing to map. These rows therefore
name the component and cite the issue. An assessor reads that as an open dependency with
an owner, which is what it is — not as a claim, and not as a missing capability.

---

## Coverage

| Layer | implemented | partial | planned | inherited |
|---|---|---|---|---|
| Repository and pipeline | 16 | 1 | 0 | — |
| Application | 0 | 9 | 10 | — |
| Platform | — | — | — | 9 |

Counts are maintained by hand and checked at review. The application row moving off zero
is the measure that matters.

**A defect class worth naming.** SA-11(2) was missing from this table until #28, even though
the attestation's `reviewed-controls` selected `sa-11.2` from the day it was written — the
OSCAL record claimed a control the Markdown did not carry. Nothing reconciles control ids
between this file and `oscal/cdefs/` or `attestations/`, so the two can disagree silently in
either direction. Worth automating when OSCAL validation is wired into CI; `go-oscal` ships a
`validate` command, and the reconciliation is a short script on top of it.
