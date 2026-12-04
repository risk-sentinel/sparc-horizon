# Scanner Findings Audit

**Last reviewed:** 2026-12-04 (first audit, S1-14 in #18)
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

Measured on `main` at `cfe9c68`, 2026-12-04.

| Class | Scanner (pinned) | Suppressions | Threshold | Proven able to fail |
|---|---|---|---|---|
| Secrets (gate) | TruffleHog 3.100.1, verified only | 1 path: `tests/trufflehog-fixture/` in `.trufflehog-exclude-paths`, the planted canary itself | any verified secret | **Every run:** the fixture job requires the planted credential to be found |
| Secrets (evidence) | dev-sec-ops-baseline `secret-scan-hdf.yml` v0.12.1 | 0 | n/a (records the run) | A clean run still emits a one-control HDF; on `main` `cfe9c68` it validated and uploaded |
| SAST (Go) | golangci-lint 2.15.0 with gosec | 0: no `//nolint`, no `#nosec`, `gosec.excludes: []`. Two lint-wide presets (`comments`, `std-error-handling`) and `errcheck` off in `_test.go` | any issue | CI asserts gosec is enabled. On real code it has fired G304, G306, G404 and G705, each fixed rather than suppressed (`session-log.md`). **No planted canary** |
| SAST (web) | ESLint, `tsc --strict` | 0: no `eslint-disable`, no `@ts-ignore` / `@ts-expect-error` / `@ts-nocheck` | any error | Floors on files compiled and linted (`web.yml`); each gate shown failing on a planted defect in #122 |
| Static analysis (service) | SonarCloud, automatic analysis | 1 "Won't fix" (below); `sonar.exclusions=tests/**`, `sonar.cpd.exclusions=demo/**` | quality gate on new code | Project resolves, and Go `ncloc` (12,759) equals the tree's count (S1-4). Reports 41 open findings (below), so it is evidently awake |
| Code scanning | CodeQL default setup: `actions`, `go`, `javascript-typescript`, `ruby` | 0 open, 0 dismissed | default rule set | Language list read from the forge (S1-3). **No planted canary** |
| Dependency (Go) | govulncheck v1.10.0 | none possible (no ignore mechanism) | any symbol-level finding | **Every run:** `govulncheck (canary)` requires the reachable GO-2022-1059 in `tests/govulncheck-fixture/` |
| Dependency (forge) | Dependabot alerts | 0 open, 0 dismissed | n/a | n/a: a transitive advisory gets no alert, which is why govulncheck runs |
| SBOM | Syft → CycloneDX, `sbom-source.yml` (ported) | n/a | component count > 0 | Asserted every run |
| SCA | Grype v0.118.0 + Trivy v0.72.0 `fs`, `sca-scan.yml` (ported) | 0: `.security/sca-allowlist.yaml` is `cves: []` | CRITICAL | **Every run:** `sca-fixture.yml` requires a CRITICAL per planted package in `tests/sca-fixture/` |
| Container | Trivy v0.72.0 image, `build-sign-publish.yml` | 0: `container-baseline.yml` is `findings: []` | CRITICAL + HIGH, and any secret | Asserts the scan inventoried the image (OS `redhat`, OS packages ≥ 1, Go modules ≥ 1). **No planted vulnerable image** |
| Dockerfile | hadolint v2.14.0 | 0 inline ignores, no `.hadolint.yaml` | any finding | **No planted canary** |
| Workflows | actionlint 1.7.12 with shellcheck 0.12.0 | 0 `shellcheck disable` | any finding | **Every run:** the SC2012 canary in `tests/actionlint-fixture/` must be reported |

**Net state:** one suppression is in force in the whole repository, and it is a SonarCloud "Won't fix" on a namespace
URI. The only other exclusion is the secrets canary's own path. Every allow-list and baseline is empty.

## Image scan, 2026-12-04

The image as `docker build` makes it from `main` (`cfe9c68`), scanned locally:

| Scanner | OS | OS packages | Go modules | CRITICAL | HIGH | Secrets |
|---|---|---|---|---|---|---|
| Trivy 0.74.0 (CI pins v0.72.0) | redhat 10.3 | 7 | 7 | 0 | 0 | 0 |
| Grype 0.114.0 | redhat 10.3 | | | 0 | 0 | |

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
  - **Gap:** `issue_rules.md` prefers an in-code suppression to a dashboard click, because the click is lost if the
    project is re-created. The rationale is in code; the suppression is not. This entry is the in-repository record
    until the owner decides whether to move it to `// NOSONAR` on that line.
- **Open: 41 findings, all in `demo/`** (38 `demo/hud.html`, 2 `demo/full-plan.html`, 1 `demo/planner.html`). All
  code smells: nested ternaries, cognitive complexity, single-statement loops, `| 0` truncation. One is rated BLOCKER
  (`javascript:S3516`, a function that always returns the same value) and five HIGH. The demos are throwaway
  prototypes that P3's HUD replaces, and their packed style is deliberate (`CLAUDE.md`). They are reported here, not
  suppressed. Excluding `demo/**` from analysis would itself be a suppression under `issue_rules.md`, so it waits
  for the owner.
- **Exclusions:** `tests/**`, so the planted canaries are never "fixed" by someone clearing a finding (#42).
  `demo/**` from copy-paste detection only, because `Duplicated copies agree` *requires* the demo duplication.

### Secrets

- `.trufflehog-exclude-paths` holds one line, `tests/trufflehog-fixture/`, so the planted credential does not fail
  the full-history scan. The fixture job scans that path on its own and requires the finding.
- **Evidence path, partly masked:** Horizon's own emits fail when their role cannot be assumed (TM-7, #18). The
  secret-scan emit runs dev-sec-ops-baseline's reusable workflow, whose credential step still carries
  `continue-on-error`. For that path, read the `upload: … to s3://` line, not the job's colour.

### Container

- The gate is `go run ./cmd/baseline` (validates `container-baseline.yml`, fails on an entry past its review date,
  and writes `.trivyignore` from it) followed by Trivy and a gate step that requires a non-empty inventory.
- Entries are never deleted: a finding that stops appearing is flipped to `remediated`, which suppresses nothing, so
  a regression fails again.

### Classes with no planted canary

Four scanners are trusted on weaker evidence than a planted input that must fail on every run:

| Scanner | What stands in for a canary today | What a canary would take |
|---|---|---|
| gosec | It is asserted enabled, and has fired on real code four times | A `tests/` package with a known G-rule hit, linted on its own and required to fail |
| CodeQL | The forge's configured language list | Default setup cannot be pointed at a fixture; it would need an advanced-setup workflow |
| Container Trivy | The inventory assertion: an image Trivy cannot read fails | A known-vulnerable image scanned with the same flags, requiring a CRITICAL |
| hadolint | None | A planted Dockerfile under `tests/` with a known DL rule, required to fail |

The S1 exit criterion asks for every class to have been shown failing on a known-dirty input. These four are the
remaining gap.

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
  `sonar-project.properties`
- `docs/compliance/nist-sp800-53-rev5-mapping.md`: RA-5 and SI-2 are evidenced by this pipeline
- `docs/compliance/threat-model.md`: TM-7, a stalled pipeline as a silent denial of evidence
