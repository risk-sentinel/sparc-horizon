# syntax=docker/dockerfile:1
# SPARC Horizon: API v0 over the fixture federation, the HUD at /, and the
# static design demos at /demo/.
# The binary is cmd/horizon. Its default command is `horizon mock` over the
# fixtures; `horizon serve` answers from a ledger (docs/08-build-deploy.md).
#
# Base images are pinned by digest only (Sonar docker:S6596). Bump deliberately
# and re-measure with the scanners.
#   golang 1.27.5    (the Go of sparc-ci-runner v0.13.0, which ci.yml tests on)
#   ubi10/ubi 10.3   (builder for the runtime root filesystem, never shipped)
# Node for the web/ build (never shipped) is the nodejs.org release tarball on
# the UBI builder, sha256-pinned per architecture in the web stage (SI-7).
# NODE_VERSION must equal web/.node-version, the Node CI tests on; contracts.yml
# fails the PR otherwise. Move it, and both checksums, with that pin;
# tests/node/verify-release.sh proves the checksums are the ones Node signed.
ARG NODE_VERSION=26.15.0
ARG GO_IMAGE=golang@sha256:69a66737734b5ce5a8fd0d5f4a6f2cfa052d4c5771d9617947b0603680551deb
# Go's FIPS 140-3 module (#165). THE pin: build-sign-publish.yml's binaries job
# reads this line rather than repeating it, so the image and the CLI binaries
# cannot disagree. v1.0.0 is the CMVP-certified module (Go 1.27.5 resolves it to
# v1.0.0-c2097c7c); write the version, never the `certified` alias, which moves
# with the toolchain. FIPS mode is then on by default (fips140=on); `only` is not
# used because UUIDv5 (RFC 9562) is defined over SHA-1.
ARG GOFIPS140=v1.0.0
ARG UBI_BUILDER=registry.access.redhat.com/ubi10/ubi@sha256:73ea54bfbfb586075bd3d45df6483a7f68875233c8cc7cebcf9b2bb42306c308

# The HUD (#122): static files, so built once on the build platform. The lockfile
# is the whole dependency set and install scripts never run (web/.npmrc).
FROM --platform=$BUILDPLATFORM ${UBI_BUILDER} AS web
ARG BUILDARCH
ARG NODE_VERSION
# libatomic is the one library the upstream Linux build needs that the UBI
# builder lacks. The checksums are nodejs.org's SHASUMS256.txt for this release;
# extracting with --no-same-owner keeps the tarball's uid 1001 entries
# root-owned, and the version checks fail the build on any other Node or npm.
RUN case "${BUILDARCH}" in \
      amd64) nodearch=x64;   sha=a531f5c08156828506cb0db029ef0ed4c4411482a2961763bcb1408ff2dbc0c0 ;; \
      arm64) nodearch=arm64; sha=7fee839b2ac4e5f1ed4cf56c2e484b317e9ca8e06b7829fa10ba465a98251e67 ;; \
      *) echo "unsupported BUILDARCH ${BUILDARCH}" >&2; exit 1 ;; \
    esac \
    && dnf --setopt=install_weak_deps=False --setopt=tsflags=nodocs -y install libatomic-14.4.1-5.el10_3 \
    && dnf clean all \
    && rm -rf /var/cache/dnf \
    && curl --proto '=https' --proto-redir '=https' --tlsv1.2 -fsSL -o /tmp/node.tar.gz \
      "https://nodejs.org/dist/v${NODE_VERSION}/node-v${NODE_VERSION}-linux-${nodearch}.tar.gz" \
    && printf '%s  %s\n' "${sha}" /tmp/node.tar.gz > /tmp/node.sha256 \
    && sha256sum -c /tmp/node.sha256 \
    && mkdir -p /opt/node \
    && tar -xzf /tmp/node.tar.gz --no-same-owner -C /opt/node --strip-components=1 \
    && rm -f /tmp/node.tar.gz /tmp/node.sha256 \
    && test "$(/opt/node/bin/node --version)" = "v${NODE_VERSION}" \
    && test "$(PATH=/opt/node/bin:${PATH} npm --version)" = "11.21.3"
# The build runs as uid 1001 with a home of its own for npm's cache, as the
# UBI Node images set it up.
ENV PATH=/opt/node/bin:${PATH} HOME=/opt/app-root
RUN mkdir -p /opt/app-root/src && chown -R 1001:0 /opt/app-root
USER 1001
WORKDIR /opt/app-root/src
COPY --chown=1001:0 web/package.json web/package-lock.json web/.npmrc ./
RUN npm ci --ignore-scripts --no-audit --no-fund
COPY --chown=1001:0 web/ ./
RUN npm run build

FROM --platform=$BUILDPLATFORM ${GO_IMAGE} AS build
ARG TARGETOS
ARG TARGETARCH
ARG GOFIPS140
# Stamped into `horizon -version`. A local `docker build` reports "dev".
ARG VERSION=dev
ARG COMMIT=
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
# Static binary: nothing to link against at runtime (CM-7, SI-7).
RUN pkg=github.com/risk-sentinel/sparc-horizon/internal/version \
    && CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} GOFIPS140=${GOFIPS140} \
    go build -trimpath \
      -ldflags="-s -w -X ${pkg}.Version=${VERSION} -X ${pkg}.Commit=${COMMIT}" \
      -o /out/horizon ./cmd/horizon
# The served tree, read-only for every user whatever modes the context carries.
COPY fixtures/ /out/srv/fixtures/
COPY demo/ /out/srv/demo/
COPY --from=web /opt/app-root/src/dist/ /out/srv/web/
RUN chmod -R u=rwX,go=rX /out/srv

# The runtime root filesystem, built from Red Hat's signed UBI 10 packages and
# nothing else: no shell, no utilities, no libraries (CM-7). Four packages, so the
# rpm database lists exactly what is in the image. The CA bundle is copied as a
# file: the ca-certificates package would pull in bash and coreutils. The content
# sets name the repositories the packages came from (BaseOS, target arch only),
# which is how scanners map them to Red Hat advisories.
# ---- Operator CLIs (#165) -----------------------------------------------------
# `docker buildx build --target cli --output type=local,dest=dist .` writes
# sparcpull and treereport for every platform an operator might run them on,
# built by the same pinned Go image, with the same GOFIPS140 and flags as the
# service binary above. Never part of the image: the default target is the
# last stage.
FROM --platform=$BUILDPLATFORM ${GO_IMAGE} AS cli-build
ARG GOFIPS140
ARG VERSION=dev
ARG COMMIT=
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
RUN set -eu; \
    pkg=github.com/risk-sentinel/sparc-horizon/internal/version; \
    for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64; do \
      os="${target%/*}"; arch="${target#*/}"; ext=""; \
      if [ "${os}" = "windows" ]; then ext=".exe"; fi; \
      for cmd in sparcpull treereport; do \
        CGO_ENABLED=0 GOOS="${os}" GOARCH="${arch}" GOFIPS140="${GOFIPS140}" \
          go build -trimpath \
            -ldflags="-s -w -X ${pkg}.Version=${VERSION} -X ${pkg}.Commit=${COMMIT}" \
            -o "/out/${cmd}-${os}-${arch}${ext}" "./cmd/${cmd}"; \
      done; \
    done

FROM scratch AS cli
COPY --from=cli-build /out/ /

FROM --platform=$BUILDPLATFORM ${UBI_BUILDER} AS rootfs
ARG TARGETARCH
RUN case "${TARGETARCH}" in \
      amd64) arch=x86_64 ;; \
      arm64) arch=aarch64 ;; \
      *) echo "unsupported TARGETARCH ${TARGETARCH}" >&2; exit 1 ;; \
    esac \
    && dnf --installroot=/rootfs --releasever=10 --forcearch="${arch}" \
      --setopt=install_weak_deps=False --setopt=tsflags=nodocs,noscripts -y \
      install filesystem-3.18-17.el10 redhat-release-10.3-15.el10 setup-2.14.5-7.el10 tzdata-2026f-1.el10_3 \
    && dnf --installroot=/rootfs --releasever=10 clean all \
    && rm -rf /rootfs/var/cache/dnf /rootfs/var/lib/dnf /rootfs/var/log/dnf* /rootfs/var/log/hawkey.log \
    && mkdir -p /rootfs/etc/pki/tls/certs /rootfs/usr/share/buildinfo /rootfs/root/buildinfo \
    && cp /etc/pki/ca-trust/extracted/pem/tls-ca-bundle.pem /rootfs/etc/pki/tls/certs/ca-bundle.crt \
    && python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); \
d["content_sets"]=[c for c in d["content_sets"] if "-for-" + sys.argv[3] + "-baseos-" in c]; \
assert len(d["content_sets"]) == 2, d["content_sets"]; \
json.dump(d, open(sys.argv[2], "w"), indent=2)' \
      /usr/share/buildinfo/content-sets.json /rootfs/usr/share/buildinfo/content-sets.json "${arch}" \
    && cp /rootfs/usr/share/buildinfo/content-sets.json /rootfs/root/buildinfo/content-sets.json

FROM scratch
COPY --from=rootfs /rootfs/ /
COPY --from=build /out/horizon /usr/local/bin/horizon
COPY --from=build /out/srv/ /srv/horizon/
# Non-root, and the served tree is read-only to the process (AC-6).
USER 1001:1001
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/horizon"]
# The fixtures' horizon, so docs/testing.md's outputs reproduce. Point -dir at
# your own OSCAL to see your own boundary.
CMD ["mock", "-addr", "0.0.0.0:8080", "-dir", "/srv/horizon/fixtures", "-static", "/srv/horizon/web", "-demo", "/srv/horizon/demo", "-horizon", "2026-10-15"]
