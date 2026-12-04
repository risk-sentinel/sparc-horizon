# Scanner Findings Audit

**Last reviewed:** 2026-12-04, **release review for v0.1.0** on `main` at `37e90fa` (first audit earlier the same day, S1-14 in #18; canaries for gosec, hadolint, container Trivy and CodeQL added in #176; FIPS 140-3 and the signed CLIs in #165)
**Cadence:** every release PR, and any PR that adds a suppression. See [Re-evaluation cadence](#re-evaluation-cadence).

This is the one place that answers two questions for an assessor or a pen tester:

1. **What does each scanner suppress, and why?** Every suppression in the repository, wherever its scanner
   keeps it, with its rationale and its review date.
2. **Would each scanner notice if it stopped working?** A scanner that finds nothing because the code is clean and
   one that finds nothing because it never ran leave the same artifact unless something tells them apart
   (`docs/dev/issue_rules.md`, "Security pipeline requirements"). The canary column says what does.

The bar for adding a suppression is in `issue_rules.md`, "Suppressing scanner findings". This document records
the result; it does not lower the bar.

## Summary

Measured on `main` at `37e90fa`, 2026-12-04, for the v0.1.0 release review. Unchanged from the first audit except where noted.

| Class | Scanner (pinned) | Suppressions | Threshold | Proven able to fail |
|---|---|---|---|---|
| Secrets (gate) | TruffleHog 3.100.1, verified only | 1 path: `tests/trufflehog-fixture/` in `.trufflehog-exclude-paths`, the planted canary itself | any verified secret | **Every run:** the fixture job requires the planted credential to be found |
| Secrets (evidence) | dev-sec-ops-baseline `secret-scan-hdf.yml` v0.12.1 | 0 | n/a (records the run) | A clean run still emits a one-control HDF; on `main` `cfe9c68` it validated and uploaded |
| SAST (Go) | golangci-lint 2.15.0 with gosec | 0: no `//nolint`, no `#nosec`, `gosec.excludes: []`. Two lint-wide presets (`comments`, `std-error-handling`) and `errcheck` off in `_test.go` | any issue | **Every run:** the G306 planted in `tests/gosec-fixture/` must be reported under this repository's `.golangci.yml`. CI also asserts gosec is enabled, and on real code it has fired G304, G306, G404 and G705, each fixed rather than suppressed |
| SAST (web) | ESLint, `tsc --strict` | 0: no `eslint-disable`, no `@ts-ignore` / `@ts-expect-error` / `@ts-nocheck` | any error | Floors on files compiled and linted (`web.yml`); each gate shown failing on a planted defect in #122 |
| Static analysis (service) | SonarCloud, automatic analysis | 1 "Won't fix" and `demo/**` excluded (below); `tests/**` excluded for the canaries | quality gate on new code | Project resolves, and Go `ncloc` (12,759) equals the tree's count (S1-4). It reported 41 real findings in `demo/` before the exclusion, so it is evidently awake |
| Code scanning | CodeQL default setup: `actions`, `go`, `javascript-typescript`, `ruby` | 0 open, 0 dismissed | default rule set | **Every run:** `codeql-canary.yml` runs the CodeQL action over `tests/codeql-fixture/` with `upload: never` and requires `js/incomplete-sanitization`. Default setup's own runs are the required `Analyze (…)` checks |
| Dependency (Go) | govulncheck v1.10.0 | none possible (no ignore mechanism) | any symbol-level finding | **Every run:** `govulncheck (canary)` requires the reachable GO-2022-1059 in `tests/govulncheck-fixture/` |
| Dependency (forge) | Dependabot alerts | 0 open, 0 dismissed | n/a | n/a: a transitive advisory gets no alert, which is why govulncheck runs |
| SBOM | Syft → CycloneDX, `sbom-source.yml` (ported) | n/a | component count > 0 | Asserted every run |
| SCA | Grype v0.118.0 + Trivy v0.72.0 `fs`, `sca-scan.yml` (ported) | 0: `.security/sca-allowlist.yaml` is `cves: []` | CRITICAL | **Every run:** `sca-fixture.yml` requires a CRITICAL per planted package in `tests/sca-fixture/` |
| Container | Trivy v0.72.0 image, `build-sign-publish.yml` | 0: `container-baseline.yml` is `findings: []` | CRITICAL + HIGH, and any secret | **Every run:** a planted image from `tests/trivy-image-fixture/` (Alpine 3.14, apk-tools 2.12.5-r1) must report CVE-2021-36159 CRITICAL, on every PR (`Build and smoke the image`) and in each release `Verify` job with that job's ignore list. The real scan must also inventory the image (OS `redhat`, OS packages ≥ 1, Go modules ≥ 1) |
| Dockerfile | hadolint v2.14.0 | 0 inline ignores, no `.hadolint.yaml` | any finding | **Every run:** the DL3007 planted in `tests/hadolint-fixture/canary.Dockerfile` must be reported |
| Workflows | actionlint 1.7.12 with shellcheck 0.12.0 | 0 `shellcheck disable` | any finding | **Every run:** the SC2012 canary in `tests/actionlint-fixture/` must be reported |

**Net state:** every scanner that gates a merge or a release has a planted canary. SonarCloud is proven by its line
count and the real findings it reported, and the SBOM by its component count. Two suppressions are in force in the whole repository, both in SonarCloud: a "Won't fix" on a
namespace URI, and the throwaway demos excluded from analysis. The other exclusions keep the planted canaries out of
the way of the scanners they do not test. Every allow-list and baseline is empty.

## Image scan, 2026-12-04

The image as `docker build` makes it from `main`, scanned locally. `37e90fa` is the release candidate for v0.1.0, the
first build with Go's FIPS 140-3 module (#165):

| Commit | Scanner | OS | OS packages | Go modules | CRITICAL | HIGH | Secrets |
|---|---|---|---|---|---|---|---|
| `cfe9c68` | Trivy 0.74.0 (CI pins v0.72.0) | redhat 10.3 | 7 | 7 | 0 | 0 | 0 |
| `cfe9c68` | Grype 0.114.0 | redhat 10.3 | | | 0 | 0 | |
| `37e90fa` | Trivy 0.74.0 (CI pins v0.72.0) | redhat 10.3 | 7 | 7 | 0 | 0 | 0 |
| `37e90fa` | Grype 0.114.0 | redhat 10.3 | | | 0 | 0 | |

`37e90fa`'s image reports `fips140 module: v1.0.0-c2097c7c` and `fips140 mode: enabled`. The ten operator CLIs are
scanned in the release itself (`binaries` job): #177's dry run inventoried all ten with 0 CRITICAL/HIGH.

**Release review, v0.1.0:** every suppression count above was re-measured on `37e90fa` and is unchanged
(`//nolint`, `#nosec`, `eslint-disable`, `@ts-*`, `shellcheck disable`, hadolint ignores and `NOSONAR` in code: 0).
CodeQL and Dependabot: 0 open, 0 dismissed. SonarCloud on `main` (`37e90fa`, analysed 19:01 UTC): 0 open, 1 "Won't
fix" (below), 0 hotspots. `container-baseline.yml` and `.security/sca-allowlist.yaml` hold no entries, so no review
date can be stale.

Grype reported no matches at any severity. `container-baseline.yml` therefore stays empty, and S1-10 closes with the
first release, when the gate runs on the image that is published. The PR that added this document re-ran the release
pipeline as a dry run, with the pinned Trivy, on both architectures.

## Per-scanner detail

### SonarCloud

- **Suppression: `go:S5332` on `internal/fixtures/federation.go:32`, resolved "Won't fix" in the SonarCloud UI on
  2026-09-21 ("namespace intentional").** The line is `NamespaceAWS = "http://aws.amazon.com/ns/oscal"`, a namespace
  URI that AWS emits verbatim. It is an identifier, never dereferenced, and changing it to `https` would break the
  pass-through `docs/03-data-model.md` requires. The comment above the line says so. The rule is right to ask, and
  the answer is that this is a URI, not a URL.
  - SonarCloud dispositions are made in the UI with a reason, never with `// NOSONAR` (`issue_rules.md`, "How to
    record one"). This entry is the in-repository record, so the decision survives a re-created project.
- **Suppression: `demo/**` excluded from analysis** (owner, 2026-12-04). Before the exclusion it carried 41 open
  findings, all code smells (38 `demo/hud.html`, 2 `demo/full-plan.html`, 1 `demo/planner.html`): nested ternaries,
  cognitive complexity, single-statement loops, `| 0` truncation. One was rated BLOCKER (`javascript:S3516`, a
  function that always returns the same value) and five HIGH. The demos are throwaway prototypes that P3's HUD
  replaces, and their packed style is deliberate (`CLAUDE.md`). **Review:** lift the exclusion if a demo is kept
  past P3, and retire it when `demo/` is deleted.
- **Exclusion: `tests/**`**, so the planted canaries are never "fixed" by someone clearing a finding (#42).
- **Correction, 2026-12-04:** none of these settings applied until #18's canary PR. They sat in
  `sonar-project.properties`, which automatic analysis ignores; it reads `.sonarcloud.properties`. The evidence:
  `main`'s analysis counted 28 lines of Ruby, which exist only in `tests/sparc-namespace-rule/`, and the canary
  `tests/hadolint-fixture/canary.Dockerfile` failed the PR's quality gate. S1-4's line-count match was therefore
  measured with `_test.go` files counted as source, and is re-measured once `main` is analysed with the renamed file.

### Secrets

- `.trufflehog-exclude-paths` holds one line, `tests/trufflehog-fixture/`, so the planted credential does not fail
  the full-history scan. The fixture job scans that path on its own and requires the finding.
- **Evidence path, partly masked:** Horizon's own emits fail when their role cannot be assumed (TM-7, #18). The
  secret-scan emit runs dev-sec-ops-baseline's reusable workflow, whose credential step still carries
  `continue-on-error` (dev-sec-ops-baseline#102). For that path, read the `upload: … to s3://` line, not the job's colour.

### Container

- **The operator CLIs (#165)** are scanned by the same Trivy in the release's `binaries` job: `rootfs` over all ten
  binaries, which must all be inventoried, failing on any CRITICAL or HIGH. No baseline applies to them; a finding
  is fixed, not dispositioned, until the owner decides otherwise.
- The gate is `go run ./cmd/baseline` (validates `container-baseline.yml`, fails on an entry past its review date,
  and writes `.trivyignore` from it) followed by Trivy and a gate step that requires a non-empty inventory.
- Entries are never deleted: a finding that stops appearing is flipped to `remediated`, which suppresses nothing, so
  a regression fails again.

### Canaries

Every gating scanner now has a planted input it must report on every run (#18, 2026-12-04). SonarCloud and the SBOM
are the two classes proven another way: a line count equal to the tree's and real findings reported, and a
component count above zero. Each fixture lives under `tests/`, is excluded from SonarCloud, and is stored so the scanners it does not
test never see it:

| Fixture | Scanner it proves | Kept from the others by |
|---|---|---|
| `tests/trufflehog-fixture/` | TruffleHog | `.trufflehog-exclude-paths` |
| `tests/actionlint-fixture/` | actionlint's shellcheck | Not under `.github/workflows/` |
| `tests/govulncheck-fixture/` | govulncheck | `canary.mod`, not `go.mod`; assembled at run time |
| `tests/sca-fixture/` | Grype and Trivy `fs` through the SCA gate | Fed in as a planted SBOM, not cataloged from the tree |
| `tests/gosec-fixture/` | gosec | `testdata/`, which `./...` skips; `go.mod` written at run time |
| `tests/hadolint-fixture/` | hadolint | `canary.Dockerfile`, which nothing builds |
| `tests/trivy-image-fixture/` | Trivy against an image | `apk-installed`, not `lib/apk/db/installed`; assembled at run time |
| `tests/codeql-fixture/` | CodeQL engine and query pack | `.txt`, so default setup never extracts it; never uploaded |

Measured when the last four were added: `trivy fs` and `grype dir:` over `tests/` report 0 packages and 0 matches.

**Removing a canary**, or the assertion that reads it, needs a replacement recorded here in the same PR.

## Re-evaluation cadence

- **Every release PR** (a PR that prepares a `v*` tag): re-run every scanner above, update the Summary counts and the
  image scan table, and confirm that no entry in `container-baseline.yml` or `.security/sca-allowlist.yaml` has a
  `next_review_date` in the past or more than 90 days after its `last_reviewed`. Update **Last reviewed**.
- **Every PR that adds a suppression**, in any scanner: the suppression carries its rationale where it lives, the
  PR body calls it out, and a row is added here in the same PR.
- **Every PR that removes a canary or a count assertion**: say what replaces it here, in the same PR.

## Ownership

Adding a suppression needs the owner's explicit approval (`issue_rules.md`, "Suppressing scanner findings"). Any
maintainer may remove one, or retire a baseline entry as `remediated`.

## Cross-references

- `docs/dev/issue_rules.md`: "Suppressing scanner findings", "Security pipeline requirements"
- `container-baseline.yml`, `.security/sca-allowlist.yaml`, `.trufflehog-exclude-paths`, `.golangci.yml`,
  `.sonarcloud.properties`
- `docs/compliance/nist-sp800-53-rev5-mapping.md`: RA-5 and SI-2 are evidenced by this pipeline
- `docs/compliance/threat-model.md`: TM-7, a stalled pipeline as a silent denial of evidence
