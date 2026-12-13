#!/usr/bin/env bash
# Tests verify-release.sh's signature verdict (signed_by) on real gpg output.
#
# Each case makes a throwaway key, signs a file, puts the key in the state the
# case names, and hands `gpg --status-fd` output from a real verification to
# signed_by. Nothing is faked by hand: the status lines are gpg's own.
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
# shellcheck source=tests/node/verify-release.sh
source "${here}/verify-release.sh"

pass=0
failed=0
work="$(mktemp -d /tmp/vrt.XXXXXX)"
cleanup() {
  for home in "${work}"/*/; do
    GNUPGHOME="${home}" gpgconf --kill gpg-agent 2>/dev/null || true
  done
  rm -rf "${work}"
}
trap cleanup EXIT

# new_home <name>: an empty keyring for one case.
new_home() {
  export GNUPGHOME="${work}/$1"
  mkdir -m 700 "${GNUPGHOME}"
}
g() { gpg --batch --quiet --pinentry-mode loopback --passphrase '' "$@" 2>/dev/null; }
fpr_of() { gpg --batch --with-colons --list-keys 2>/dev/null | awk -F: '$1 == "fpr" { print $10; exit }'; }
status_of() { gpg --batch --status-fd 1 --verify "$1.sig" "$1" 2>/dev/null || true; }

# expect <accept|refuse> <case> <issuer> <status>
expect() {
  local want="$1" name="$2" got
  if signed_by "$3" "$4"; then got=accept; else got=refuse; fi
  if [[ "${got}" == "${want}" ]]; then
    echo "ok   ${name}: ${got}"
    pass=$((pass + 1))
  else
    echo "FAIL ${name}: want ${want}, got ${got}"
    while IFS= read -r line; do echo "       ${line}"; done <<<"$4"
    failed=$((failed + 1))
  fi
}

# A good signature from the issuer.
new_home good
g --quick-gen-key "good <good@example.invalid>" ed25519 sign never
fpr="$(fpr_of)"
echo "release" > "${work}/good.txt"
g -u "${fpr}" --detach-sign -o "${work}/good.txt.sig" "${work}/good.txt"
expect accept "good signature" "${fpr}" "$(status_of "${work}/good.txt")"

# The same good signature, judged against a different issuer.
expect refuse "signature by another key" "0000000000000000000000000000000000000000" \
  "$(status_of "${work}/good.txt")"

# A file altered after it was signed.
echo "altered" >> "${work}/good.txt"
expect refuse "bad signature" "${fpr}" "$(status_of "${work}/good.txt")"

# A key revoked after it signed. gpg writes a revocation certificate at key
# creation, with its armour line escaped by a leading colon.
new_home revoked
g --quick-gen-key "revoked <revoked@example.invalid>" ed25519 sign never
fpr="$(fpr_of)"
echo "release" > "${work}/revoked.txt"
g -u "${fpr}" --detach-sign -o "${work}/revoked.txt.sig" "${work}/revoked.txt"
sed 's/^:-----BEGIN/-----BEGIN/' "${GNUPGHOME}/openpgp-revocs.d/${fpr}.rev" > "${work}/revoke.asc"
g --import "${work}/revoke.asc"
expect refuse "revoked key" "${fpr}" "$(status_of "${work}/revoked.txt")"

# A key that expired after it signed: made and used in 2020, valid one day.
new_home expired
g --faked-system-time 20200101T000000 --quick-gen-key "expired <expired@example.invalid>" ed25519 sign 1d
fpr="$(fpr_of)"
echo "release" > "${work}/expired.txt"
g --faked-system-time 20200101T000100 -u "${fpr}" --detach-sign -o "${work}/expired.txt.sig" "${work}/expired.txt"
expect refuse "expired key" "${fpr}" "$(status_of "${work}/expired.txt")"

echo "signed_by: ${pass} passed, ${failed} failed (expected 5 passed, 0 failed)"
[[ "${pass}" -eq 5 && "${failed}" -eq 0 ]]
