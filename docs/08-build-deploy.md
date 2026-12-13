# 08 Build and deploy

## Container

```dockerfile
FROM registry.access.redhat.com/ubi10/ubi AS web
# Node from the nodejs.org release tarball; NODE_SHA256 is pinned per architecture (see below)
RUN curl -fsSL -o node.tar.gz https://nodejs.org/dist/v${NODE_VERSION}/node-v${NODE_VERSION}-linux-x64.tar.gz \
    && printf '%s  node.tar.gz\n' "${NODE_SHA256}" > node.sha256 && sha256sum -c node.sha256 \
    && tar -xzf node.tar.gz -C /opt/node --strip-components=1
WORKDIR /opt/app-root/src
COPY web/ .
RUN npm ci --ignore-scripts && npm run build

FROM golang:1.27 AS build
WORKDIR /src
COPY . .
COPY --from=web /opt/app-root/src/dist ./web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /horizon ./cmd/horizon

FROM registry.access.redhat.com/ubi10/ubi AS rootfs
RUN dnf --installroot=/rootfs --releasever=10 --setopt=install_weak_deps=False \
      --setopt=tsflags=nodocs,noscripts -y install filesystem redhat-release setup tzdata \
    && dnf --installroot=/rootfs --releasever=10 clean all
# plus the CA bundle and the BaseOS content sets, copied as files

FROM scratch
COPY --from=rootfs /rootfs/ /
COPY --from=build /horizon /usr/local/bin/horizon
USER 1001:1001
ENTRYPOINT ["/usr/local/bin/horizon", "serve"]
```

The root filesystem is built from Red Hat's signed UBI 10 packages, the same lineage as `sparc`'s image, and
holds only four of them: `filesystem`, `redhat-release`, `setup` and `tzdata`. There is no shell, no utility
and no shared library, so the service is the only program in the image, and it runs as uid 1001. The rpm
database lists exactly those four packages, so a scanner reports only what is present. Two files are copied
in rather than installed:

- the CA bundle, because the `ca-certificates` package would pull in `bash`, `coreutils` and 35 more;
- the content sets (`/usr/share/buildinfo/content-sets.json`): the two BaseOS repositories for the image's
  architecture, which scanners use to map the packages to Red Hat advisories. Without it Trivy fails with "unable to find CPE indices".

The repository's `Dockerfile` builds this shape today (#108), with the builders and package versions pinned. It
builds `cmd/horizon` (#19, P2-4), whose default command in the image is `horizon mock` over the fixtures, and copies
in the fixture federation, the HUD built from
`web/` (#122) and the static design demos, read-only for every user (`chmod -R u=rwX,go=rX` in the build stage)
whatever modes the build context carries: `cmd/genfixtures` writes new files `0600`, which uid 1001 could not read
(#117). The HUD's build stage is the UBI 10 builder with Node installed from the nodejs.org release tarball
(`ARG NODE_VERSION`, 26.15.0), checked against that release's SHA-256 for the build architecture, which the
`Dockerfile` pins, and with the Node and npm versions asserted. `tests/node/verify-release.sh`, run by `contracts.yml`, proves
those checksums are the ones Node signed: they must appear in the release's `SHASUMS256.txt`, with exactly one good
signature from a key `nodejs/release-keys` lists at the commit the script pins. A signature by a revoked or expired key,
or a bad signature, is refused even when the key is listed (a revocation counts once the pinned commit carries it);
`tests/node/verify-release_test.sh`, also a `contracts.yml` step, proves that verdict with real gpg and throwaway
keys (#206). It installs from the lockfile with install scripts
off, and it is never shipped, only its `dist/` is. A tarball rather than UBI's Node image, because the build must
use the Node CI tests on: `web/.node-version`, held to the CI runner's Node, and `contracts.yml` fails a PR whose
`NODE_VERSION` differs from it (owner, 2026-12-13, when UBI's Node 26 image was a patch behind the runner). `cmd/horizon` will embed `dist/` with `go:embed`; the
mock serves it from a directory instead.

```bash
docker build -t sparc-horizon:dev .
docker run --rm -p 8080:8080 sparc-horizon:dev
# HUD at http://localhost:8080/, demos at /demo/, API v0 at /v1/
# (persona header: X-Horizon-Persona, see fixtures/api/personas.json)
```

| Flag | Default in the image | What it serves |
|---|---|---|
| `-dir` | `/srv/horizon/fixtures` | The OSCAL documents every response is computed from. Mount your own read-only and point this at it |
| `-static` | `/srv/horizon/web` | The HUD, at `/` |
| `-demo` | `/srv/horizon/demo` | The static design demos, at `/demo/` |
| `-horizon` | `2026-10-15` | The default projection date; today when empty |
| `-role-alias` | none | Maps a document's role-id onto a contract role, repeatable |

Arguments after the image name replace the whole default command, so a `docker run` that adds `-dir` repeats
`-static` and `-demo` (the tester guide's commands do).

**Pulling the documents from SPARC (#124, #127).** `cmd/sparcpull` writes a SPARC instance's SSPs, assessment plans,
assessment results, POA&Ms and mapping collections into a folder that `-dir` reads. It is not in the image, which serves; it runs where
the token is (tester guide, section 8). How it reaches SPARC follows from what SPARC's `/api/v1` is and from owner
decisions on 2026-11-19, not from the original sketch here, which said "mTLS":

| Property | Rule | Why |
|---|---|---|
| Authentication | `Authorization: Bearer`: a `sparc_` service token or an OIDC JWT, read from `HORIZON_SPARC_TOKEN_FILE` | It is what SPARC's API accepts. No client certificate: mTLS is added only if a FedRAMP requirement calls for it |
| Transport | `https` only, TLS 1.2 or later, on every host including loopback | Plain http is not FedRAMP-compliant for a High system, so nothing relaxes it, for testing either |
| Trust | The system trust roots. No CA-file setting (`HORIZON_SPARC_CA` is withdrawn) | A per-deployment CA file is not the model. Trust follows SPARC's trust-store relationship model ([`sparc#1354`](https://github.com/risk-sentinel/sparc/issues/1354)) when it lands |
| What is fetched | `GET /api/v1/{ssp,sap,sar,poam}_documents/:id/export?format=oscal&validate=true`, and `GET /api/v1/control_mappings/:id/export` with the same parameters | Schema-validated OSCAL only. A document SPARC refuses (422) is reported, never re-requested unvalidated. Mappings go through the same export code in SPARC |
| What is checked | The body's only top-level key is the kind's OSCAL model: `system-security-plan`, `assessment-plan`, `assessment-results`, `plan-of-action-and-milestones` or `mapping-collection` | SPARC's field JSON, an error page or another model is never written as the document asked for |
| Caching | `If-None-Match` with each document's ETag, sent without a `W/` prefix; a 304 is answered from the cache after its digest is checked | SPARC's ETag digests the exported bytes, so a 304 means the bytes are unchanged. A gzipping proxy in front of SPARC weakens the ETag, and SPARC compares strongly (sparc#1416), so the weak marker is dropped (#142) |
| Redirects | Followed on the same scheme and host only | A response from elsewhere is never read as SPARC's |

**Content-Security-Policy, per surface (#122).** Every response carries one, with `nosniff` and
`Referrer-Policy: no-referrer`:

| Surface | Policy | Why |
|---|---|---|
| `/` the HUD | `default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'` | It draws strings from other parties' documents, so nothing inline runs and it talks only to its own origin. CI fails on any violation |
| `/v1/`, `/oscal/`, `/mock/`, `/healthz` | `default-src 'none'; frame-ancestors 'none'` | JSON no browser should execute or frame |
| `/demo/` | Allows inline script and style, and Google Fonts | The throwaway single-file demos need them; the looser policy never reaches `/` |

## Release

`.github/workflows/build-sign-publish.yml` publishes the image to Docker Hub (`risksentinel/sparc-horizon`) and
Amazon ECR (`sparc-horizon`), modelled on `sparc`'s pipeline (#113). Nothing reaches a registry until the exact bytes
that will ship have been built, run and scanned on both architectures and the release has been approved, so a
failure before the approval spends no tag.

```mermaid
flowchart LR
  T["push v* tag"] --> P["prepare<br/>version, latest, preflight"]
  P --> B1["build linux/amd64<br/>OCI archive"]
  P --> B2["build linux/arm64<br/>OCI archive"]
  P --> C["build CLIs, 5 platforms<br/>FIPS check + Trivy gate"]
  B1 --> V1["verify amd64<br/>smoke.sh + FIPS + Trivy gate"]
  B2 --> V2["verify arm64<br/>smoke.sh + FIPS + Trivy gate"]
  C --> CS["SBOM per binary"]
  V1 --> A{{"production<br/>approval"}}
  V2 --> A
  CS --> A
  A --> PR["promote the verified archives<br/>Docker Hub + ECR"]
  PR --> S["sign, attest SBOM, verify both registries;<br/>sign-blob every CLI + SHA256SUMS"]
  S --> R["GitHub Release"]
```

| Stage | What it proves |
|---|---|
| `prepare` | The version is `vX.Y.Z[-pre]`; a real release has its credentials, and the Docker Hub repository exists, before anything is built |
| `verify` (per arch) | The archive that will ship runs: `tests/container-smoke/smoke.sh`, the same checks as every PR. `horizon -version` reports the pinned FIPS 140-3 module with FIPS mode enabled. A planted image must make Trivy report a CRITICAL (the canary); then Trivy finds no CRITICAL or HIGH in the real image that `container-baseline.yml` hasn't dispositioned, and it identified the OS and inventoried packages |
| `binaries` | `sparcpull` and `treereport` for linux and darwin (amd64, arm64) and windows (amd64), built by the `Dockerfile`'s `cli` target with the image's Go, `GOFIPS140` and flags. All ten carry the FIPS module in their build metadata; the linux/amd64 pair also report it enabled at run time, and the release version. Trivy inventories all ten and finds no CRITICAL or HIGH |
| `binaries-sbom` | A CycloneDX SBOM per binary, by the same Syft as the image SBOM, each with at least one component |
| `production` | The single human approval. Everything before it is automatic; nothing after it rebuilds |
| promote | The verified bytes, not a rebuild, go up under transient `stage-` tags and are joined into the release tags. Docker Hub gets `vX.Y.Z`, `vX.Y`, `vX` and `latest` (see below); ECR gets `vX.Y.Z` only |
| sign | Sigstore keyless, identity limited to this workflow at a `v*` tag; a CycloneDX SBOM is attested. Both are verified in both registries. Every CLI binary and a `SHA256SUMS` over the binaries and their SBOMs get a Sigstore bundle, each verified before the release is created |

**One-time setup, before the first release** (all done by 2026-12-04):

- the ECR repository `sparc-horizon` and the `SPARC_HORIZON_PUBLISH_ARN` role (sparc-iac#856, closed). The ARN is an
  **org secret visible to this repository only**; a repository secret of the same name would shadow it. `prepare`
  reads it outside the `production` environment, so it cannot be an environment secret;
- the Docker Hub repository `risksentinel/sparc-horizon`, **created 2026-12-04**, public. The workflow's
  `DOCKERHUB_IMAGE` and the literal in `sign-verify-attest`'s `HUB_REF` both name it;
- the `production` environment, **created 2026-12-04**: deployments only from `v*` tags, one required reviewer.
  Before it existed, the first release would have created it unprotected, and the approval gate would have approved
  itself;
- optionally, the `HORIZON_LATEST_MAJOR` repository variable. `latest` moves only for the highest full release of
  that major line, and never while it is unset.

**Dry run:** every pull request that touches the release path (the workflow, `Dockerfile`, `container-baseline.yml`,
the baseline tool, the smoke script, or the FIPS and Trivy canary scripts) runs the whole pipeline up to the approval, and so does Actions → Build,
Sign & Publish → Run workflow. A dry run stops after the two verify jobs and the two CLI jobs: it needs no credentials and no approval.

**Release notes first.** Every release has `docs/releases/vX.Y.Z.md`, and a line in the wiki's
[`wiki/Changelog.md`](../wiki/Changelog.md) linking to it, merged to `main` before the tag: what changed,
what an operator must know, and what is known not to work, in `## ` sections. `prepare` fails a real release without
it, before anything is built, and the release body starts with it, followed by the generated image, verification
and CLI sections.

**Release:** push a signed tag, for example `git tag -s v0.1.0 -m v0.1.0 && git push origin v0.1.0`, then approve
the `production` deployment once both verify jobs are green.

**Verify a published image:**

```bash
cosign verify \
  --certificate-identity-regexp '^https://github\.com/risk-sentinel/sparc-horizon/\.github/workflows/build-sign-publish\.yml@refs/tags/v' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  risksentinel/sparc-horizon@sha256:<digest>
```

**Verify an operator CLI.** Download the binary for your platform, its `.sigstore.json` bundle, `SHA256SUMS` and
`SHA256SUMS.sigstore.json` from the release. The identity is the same as the image's:

```bash
id='^https://github\.com/risk-sentinel/sparc-horizon/\.github/workflows/build-sign-publish\.yml@refs/tags/v'
iss=https://token.actions.githubusercontent.com

# The checksums are genuine, then the binary matches them
cosign verify-blob --bundle SHA256SUMS.sigstore.json --certificate-identity-regexp "$id" --certificate-oidc-issuer "$iss" SHA256SUMS
sha256sum -c --ignore-missing SHA256SUMS        # Linux
shasum -a 256 -c --ignore-missing SHA256SUMS    # macOS

# Or verify one binary directly
cosign verify-blob --bundle sparcpull-linux-amd64.sigstore.json \
  --certificate-identity-regexp "$id" --certificate-oidc-issuer "$iss" sparcpull-linux-amd64

./sparcpull-linux-amd64 -version   # the last line must read: fips140 mode: enabled
```

On Windows, `cosign verify-blob` is the same command with `sparcpull-windows-amd64.exe`, and
`Get-FileHash -Algorithm SHA256` gives the digest to compare with `SHA256SUMS`. The binaries are signed with Sigstore
only: they are **not** Apple-notarized or Authenticode-signed, so macOS quarantines a downloaded binary
(`xattr -d com.apple.quarantine sparcpull-darwin-arm64` after verifying it) and Windows SmartScreen may warn.

**FIPS 140-3.** The service and the CLIs are built with Go's FIPS 140-3 module, pinned once as the `Dockerfile`'s
`ARG GOFIPS140` (`v1.0.0`, the certified module; Go 1.27.5 builds it as `v1.0.0-c2097c7c`, measured 2026-12-13). FIPS mode is on by
default in every binary. `GODEBUG=fips140=only` is not supported: Horizon's UUIDv5 identifiers are defined over
SHA-1 (RFC 9562), which `only` refuses. Setting `GODEBUG=fips140=off` at run time turns FIPS mode off, and
`-version` then says so.

A CRITICAL or HIGH finding that can't be fixed is recorded in `container-baseline.yml` with a rationale, a NIST
control, a reviewer and a review date. That is an owner decision (`docs/dev/issue_rules.md`, "Suppressing scanner
findings"), and an entry past its review date fails the release until it's re-reviewed.

## Configuration

| Variable | Default | Purpose |
|---|---|---|
| `HORIZON_SPARC_URL` | none | SPARC's base URL, `https://` only |
| `HORIZON_SPARC_TOKEN_FILE` | none | File holding the SPARC API token, owner-only |
| `HORIZON_OIDC_ISSUER` | none | Agency IdP issuer URL. Until sign-in lands (#191), `horizon serve` **refuses to start** with it set, rather than accept the persona header in its place |
| `HORIZON_LEDGER_DSN` | none | The ledger file (`horizon serve`, `rebuild`, `ingest`; `-ledger`). Append-only and hash-chained. Replaces `HORIZON_DB_DSN` (#19, P2-4) |
| `HORIZON_CACHE_DSN` | none | The stored-answer cache (`-cache`). **A file of its own, never the ledger's**: it can be deleted at any time, and `horizon rebuild` refills it |
| `HORIZON_DOCUMENTS_DIR` | none | The folder the ledger's documents are in (`-dir`): `sparcpull`'s output, or a folder `horizon ingest` recorded. A file whose bytes do not match the ledger's digest is refused |
| `HORIZON_EVIDENCE_URI` | none | Object store for evidence |
| `HORIZON_SIGNING_CERT` | none | PKI certificate and key reference |
| `HORIZON_BUCKETS` | `0,7,14,30` | Projection horizons in days |
| `HORIZON_NAMESPACE` | `https://sparc.risk-sentinel.org/ns` | Namespace contract |

## Terraform

```hcl
module "horizon" {
  source          = "./deploy/terraform/horizon"
  image           = "registry.example.gov/horizon:0.1.0"
  sparc_url       = var.sparc_url
  oidc_issuer     = var.oidc_issuer
  evidence_bucket = aws_s3_bucket.evidence.id
}
```

A Helm chart under `deploy/helm/` covers Kubernetes targets with the same variables.
