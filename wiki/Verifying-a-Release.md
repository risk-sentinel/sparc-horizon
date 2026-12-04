# Verifying a Release

Every release is signed with [Sigstore](https://www.sigstore.dev/), keyless: there is no key to download or trust.
A signature is valid only if it was made by **this repository's release workflow, running for a `v*` tag**. Each
check below asks cosign for exactly that identity.

You need [cosign](https://docs.sigstore.dev/cosign/system_config/installation/) (v3 or later). Set the identity once:

```bash
id='^https://github\.com/risk-sentinel/sparc-horizon/\.github/workflows/build-sign-publish\.yml@refs/tags/v'
iss=https://token.actions.githubusercontent.com
```

## The container image

```bash
cosign verify --certificate-identity-regexp "$id" --certificate-oidc-issuer "$iss" risksentinel/sparc-horizon:v0.1.1
cosign verify-attestation --type cyclonedx \
  --certificate-identity-regexp "$id" --certificate-oidc-issuer "$iss" risksentinel/sparc-horizon:v0.1.1
```

| Check | What it proves |
|---|---|
| `verify` | The image was published by the release workflow for a version tag, and not changed since |
| `verify-attestation --type cyclonedx` | A CycloneDX SBOM, signed by the same workflow, describes this exact image |

The same works for the Amazon ECR copy (`<registry>/sparc-horizon:v0.1.1`) after you log in to ECR. Both
registries hold the same digest.

To pin what you run, use the digest the release notes and `cosign verify` report, for example
`risksentinel/sparc-horizon@sha256:…`, instead of the tag.

## A command-line tool

Download your binary, `SHA256SUMS` and `SHA256SUMS.sigstore.json` from the release.

```bash
# 1. The checksum file is genuine
cosign verify-blob --bundle SHA256SUMS.sigstore.json \
  --certificate-identity-regexp "$id" --certificate-oidc-issuer "$iss" SHA256SUMS

# 2. The binary matches it
sha256sum -c --ignore-missing SHA256SUMS          # Linux
shasum -a 256 -c --ignore-missing SHA256SUMS      # macOS

# 3. It runs with FIPS 140-3 mode on
./sparcpull-linux-amd64 -version
```

Instead of steps 1 and 2, a single binary can be checked against its own bundle:

```bash
cosign verify-blob --bundle sparcpull-linux-amd64.sigstore.json \
  --certificate-identity-regexp "$id" --certificate-oidc-issuer "$iss" sparcpull-linux-amd64
```

`-version` prints the release, the commit it was built from, the Go version and the FIPS module. The last line must
read `fips140 mode: enabled`.

### Windows

```powershell
cosign verify-blob --bundle SHA256SUMS.sigstore.json --certificate-identity-regexp $id --certificate-oidc-issuer $iss SHA256SUMS
Get-FileHash -Algorithm SHA256 sparcpull-windows-amd64.exe   # compare with its line in SHA256SUMS
.\sparcpull-windows-amd64.exe -version
```

### macOS

The binaries are signed with Sigstore only, not notarized by Apple, so macOS quarantines a downloaded one. After
verifying it:

```bash
xattr -d com.apple.quarantine sparcpull-darwin-arm64
```

## What a release contains

| Asset | Purpose |
|---|---|
| `sparc-horizon-vX.Y.Z.cdx.json` | The image's SBOM (also attested to the image) |
| `sparcpull-<os>-<arch>`, `treereport-<os>-<arch>` | The tools, five platforms each |
| `<binary>.cdx.json` | Each binary's SBOM |
| `<binary>.sigstore.json` | Each binary's signature bundle |
| `SHA256SUMS`, `SHA256SUMS.sigstore.json` | Checksums over the binaries and their SBOMs, and its signature |

Before a release can be approved, its image and binaries are built, run, checked for FIPS mode, and scanned with no
CRITICAL or HIGH finding allowed. See [Security and Compliance](Security-and-Compliance).
