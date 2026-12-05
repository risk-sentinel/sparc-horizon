# Security and Compliance

Horizon asserts other systems' compliance posture, so its own has to hold up to the same reading. This page
summarises what each release is built with and what it claims. The records of account are in the repository, linked
below.

## FIPS 140-3

The service and both command-line tools are built with **Go's FIPS 140-3 cryptographic module**, `GOFIPS140=v1.0.0`
(Go 1.27.4 builds it as `v1.0.0-c2097c7c`), and run in FIPS mode by default. Every binary reports it:

```text
$ sparcpull -version
…
fips140 module: v1.0.0-c2097c7c
fips140 mode: enabled
```

CI fails any pull request whose image, and any release whose image or binary, does not report the pinned module with
FIPS mode enabled.

| Setting | Supported | Why |
|---|---|---|
| Default (`fips140=on`) | **Yes**, and tested | Approved algorithms are used for all cryptography |
| `GODEBUG=fips140=only` | **No** | Horizon's identifiers are deterministic UUIDv5, which RFC 9562 defines over SHA-1; `only` refuses SHA-1 even where it derives a name and protects nothing |
| `GODEBUG=fips140=off` | Possible, not recommended | Turns FIPS mode off; `-version` then says so |

The module's CMVP certificate is to be confirmed at NIST before Horizon's SC-13 claim leaves `partial`.

## Supply chain

| Property | How |
|---|---|
| **Signed** | Image and every binary, with Sigstore, keyless, by the release workflow at a version tag. See [Verifying a Release](Verifying-a-Release) |
| **Described** | A CycloneDX SBOM attested to the image, and one per binary |
| **Built once, shipped as tested** | The image and binaries are built and checked **before** the release approval; after it, those exact bytes are published and signed, never rebuilt |
| **Pinned** | Base images by digest, third-party actions by commit, tools by version with checksums |
| **Minimal** | The image is a UBI 10 root filesystem of four Red Hat packages: no shell, no package manager, running as uid 1001 |
| **Approved** | Publishing needs a reviewer's approval on the `production` environment, which accepts only version tags |

## Scanning, and proving the scanners work

No CRITICAL or HIGH finding is allowed into a release: the image is scanned by Trivy and Grype, the binaries by Trivy,
the source by Grype and Trivy, Go reachability by govulncheck, code by CodeQL, gosec and SonarCloud, secrets by
TruffleHog, the Dockerfile by hadolint and the workflows by actionlint.

A scanner that finds nothing because the code is clean, and one that finds nothing because it stopped working, look
the same. So **every gating scanner runs against a planted defect on every build and must report it**, or the build
fails.

Every suppression in the repository, and why, is listed in the
[scanner findings audit](https://github.com/risk-sentinel/sparc-horizon/blob/main/docs/security/SCANNER_FINDINGS_AUDIT.md),
re-measured for each release.

## Answers you can recompute

Every answer Horizon gives must follow from the OSCAL it exports, and from nothing else: no held
state, no default, no document it read and did not export. On every pull request the image is
started over the fixtures and over NIST's example set, and an audit downloads every exported
document, recomputes every heat map, cell, next action and evidence chain from those bytes alone,
and fails on any difference. You can run it against your own deployment:
`go run ./cmd/recomputeaudit -url <server>`.

## The records

| Record | What it holds |
|---|---|
| [NIST SP 800-53 mapping](https://github.com/risk-sentinel/sparc-horizon/blob/main/docs/compliance/nist-sp800-53-rev5-mapping.md) | Each control Horizon implements or plans, its status, evidence and code |
| [OSCAL component definition](https://github.com/risk-sentinel/sparc-horizon/blob/main/docs/compliance/oscal/cdefs/sparc-horizon.oscal.json) | The same, machine-readable |
| [Threat model](https://github.com/risk-sentinel/sparc-horizon/blob/main/docs/compliance/threat-model.md) | Findings, decisions, and the staleness ledger |
| [Security design](https://github.com/risk-sentinel/sparc-horizon/blob/main/docs/07-security.md) | Authorization from documents, what-if isolation, signing |
| [Build and deploy](https://github.com/risk-sentinel/sparc-horizon/blob/main/docs/08-build-deploy.md) | The image, the release pipeline, configuration |

Found a vulnerability? Please report it privately through the repository's **Security** tab rather than in an issue.
