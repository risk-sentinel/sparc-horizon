#!/usr/bin/env bash
# Trivy image canary: proves the container gate's Trivy still detects.
#
#   canary.sh build <tag>      build the planted image (FROM scratch, no pull)
#   canary.sh check <report>   require Trivy's JSON report to show the plant
#
# The image is two files: an Alpine 3.14 release file and an apk database
# listing apk-tools 2.12.5-r1, which carries CVE-2021-36159 (CRITICAL). Both
# are stored under names no cataloger looks for, and assembled only here, so
# the source SBOM and the SCA gate never see a vulnerable package. See README.md.
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
want_cve="CVE-2021-36159"

case "${1:-}" in
  build)
    tag="${2:?usage: canary.sh build <tag>}"
    ctx="$(mktemp -d)"
    trap 'rm -rf "${ctx}"' EXIT
    cp "${here}/alpine-release" "${ctx}/alpine-release"
    cp "${here}/apk-installed" "${ctx}/installed"
    printf 'FROM scratch\nCOPY alpine-release /etc/alpine-release\nCOPY installed /lib/apk/db/installed\n' \
      > "${ctx}/Dockerfile"
    docker build -q -t "${tag}" "${ctx}" >/dev/null
    echo "Built the Trivy canary image ${tag}."
    ;;
  check)
    report="${2:?usage: canary.sh check <report>}"
    os="$(jq -r '.Metadata.OS.Family // empty' "${report}")"
    hits="$(jq --arg id "${want_cve}" \
      '[.Results[]?.Vulnerabilities[]? | select(.VulnerabilityID == $id and .Severity == "CRITICAL")] | length' \
      "${report}")"
    echo "Trivy canary: os=${os:-none}, ${want_cve} CRITICAL matches=${hits}"
    if [[ "${os}" != "alpine" ]]; then
      echo "::error::Trivy did not identify the canary image's OS (got '${os:-none}'). The container gate cannot be trusted."
      exit 1
    fi
    if [[ "${hits}" -lt 1 ]]; then
      echo "::error::Trivy did not report the planted ${want_cve} (CRITICAL) in apk-tools 2.12.5-r1. The container gate cannot be trusted."
      exit 1
    fi
    echo "PASS — Trivy detects the planted CRITICAL."
    ;;
  *)
    echo "usage: canary.sh build <tag> | check <report>" >&2
    exit 2
    ;;
esac
