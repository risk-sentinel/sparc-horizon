#!/usr/bin/env bash
# Proves the Dockerfile's Node checksums are the ones a Node releaser signed (#203).
#
#   verify-release.sh [Dockerfile]
#
# The web stage installs the nodejs.org release tarball and checks it against a
# SHA-256 the Dockerfile pins per architecture. That pin holds the bytes, but it
# was copied from nodejs.org, so on its own it proves nothing about who made
# them. This script closes that gap:
#
#   1. read NODE_VERSION and the x64 and arm64 checksums from the Dockerfile;
#   2. download that release's SHASUMS256.txt and its detached signature;
#   3. require the signer's primary key to be listed in nodejs/release-keys at
#      the commit pinned below, import that key from the same commit, and
#      require a valid signature from it;
#   4. require both pinned checksums to appear in the signed file against the
#      exact tarball names the Dockerfile downloads.
#
# The trust anchor is RELEASE_KEYS_COMMIT. Move it when a release is signed by a
# releaser added after it; the script then fails with the signer it did not find.
set -euo pipefail

RELEASE_KEYS_COMMIT=55afc97b126f104b8d265b4501f0b945230a33f0  # nodejs/release-keys, 2026-12-09

fail() { echo "::error::$*" >&2; exit 1; }

# signed_by <issuer> <gpg --status-fd output>: succeeds only when the status
# says the signature is good, by a key neither revoked nor expired, and made by
# <issuer>'s primary key. VALIDSIG alone is not enough: gpg emits it beside
# REVKEYSIG and EXPKEYSIG too, for a signature that checks out mathematically.
signed_by() {
  local issuer="$1" status="$2" primary
  if grep -qE '^\[GNUPG:\] (BADSIG|ERRSIG|EXPSIG|EXPKEYSIG|REVKEYSIG|KEYREVOKED|KEYEXPIRED)( |$)' <<<"${status}"; then
    return 1
  fi
  [[ "$(grep -c '^\[GNUPG:\] GOODSIG ' <<<"${status}")" -eq 1 ]] || return 1
  [[ "$(grep -c '^\[GNUPG:\] VALIDSIG ' <<<"${status}")" -eq 1 ]] || return 1
  # VALIDSIG's last field is the primary key's fingerprint.
  primary="$(awk '$2 == "VALIDSIG" { print $NF }' <<<"${status}")"
  [[ "${primary}" == "${issuer}" ]]
}

# Sourced by verify-release_test.sh for signed_by alone.
if [[ "${BASH_SOURCE[0]}" != "$0" ]]; then
  return 0
fi

dockerfile="${1:-$(cd "$(dirname "$0")/../.." && pwd)/Dockerfile}"
fetch() { curl --proto '=https' --proto-redir '=https' --tlsv1.2 -fsSL -o "$2" "$1"; }

version="$(sed -n 's/^ARG NODE_VERSION=\(.*\)$/\1/p' "${dockerfile}")"
[[ -n "${version}" ]] || fail "No 'ARG NODE_VERSION=' line in ${dockerfile}."
sha_for() {
  sed -n "s/^ *$1) nodearch=$2; *sha=\([0-9a-f]\{64\}\) ;;.*$/\1/p" "${dockerfile}"
}
sha_x64="$(sha_for amd64 x64)"
sha_arm64="$(sha_for arm64 arm64)"
[[ -n "${sha_x64}" && -n "${sha_arm64}" ]] \
  || fail "The Dockerfile's web stage needs an amd64/x64 and an arm64/arm64 checksum line."

work="$(mktemp -d)"
trap 'rm -rf "${work}"' EXIT
export GNUPGHOME="${work}/gnupg"
mkdir -m 700 "${GNUPGHOME}"

dist="https://nodejs.org/dist/v${version}"
fetch "${dist}/SHASUMS256.txt" "${work}/SHASUMS256.txt"
fetch "${dist}/SHASUMS256.txt.sig" "${work}/SHASUMS256.txt.sig"

keys="https://raw.githubusercontent.com/nodejs/release-keys/${RELEASE_KEYS_COMMIT}"
fetch "${keys}/keys.list" "${work}/keys.list"

# The signature names its issuer; only a key the pinned list carries is fetched.
issuer="$(gpg --list-packets "${work}/SHASUMS256.txt.sig" 2>/dev/null \
  | sed -n 's/.*issuer fpr v[0-9] \([0-9A-F]\{40\}\).*/\1/p' | head -n1)"
[[ -n "${issuer}" ]] || fail "The signature over SHASUMS256.txt for v${version} names no issuer fingerprint."
grep -qx "${issuer}" "${work}/keys.list" \
  || fail "v${version} is signed by ${issuer}, which nodejs/release-keys does not list at ${RELEASE_KEYS_COMMIT}."
fetch "${keys}/keys/${issuer}.asc" "${work}/signer.asc"
gpg --batch --quiet --import "${work}/signer.asc" 2>/dev/null

status="$(gpg --batch --status-fd 1 --verify "${work}/SHASUMS256.txt.sig" "${work}/SHASUMS256.txt" 2>/dev/null || true)"
signed_by "${issuer}" "${status}" \
  || fail "SHASUMS256.txt for v${version} has no valid signature from ${issuer}."

for pair in "${sha_x64}:x64" "${sha_arm64}:arm64"; do
  sha="${pair%%:*}"; arch="${pair##*:}"
  grep -qx "${sha}  node-v${version}-linux-${arch}.tar.gz" "${work}/SHASUMS256.txt" \
    || fail "The Dockerfile's ${arch} checksum ${sha} is not the signed checksum of node-v${version}-linux-${arch}.tar.gz."
done

echo "PASS — Node v${version}: both pinned checksums are in SHASUMS256.txt, signed by ${issuer} (nodejs/release-keys at ${RELEASE_KEYS_COMMIT:0:12})."
