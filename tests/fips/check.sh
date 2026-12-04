#!/usr/bin/env bash
# FIPS 140-3 checks for Horizon's binaries and image (#165).
#
#   check.sh pin                      print the GOFIPS140 pin (the Dockerfile's ARG)
#   check.sh run  <cmd> [args...]     run "<cmd> [args...] -version" and require the
#                                     pinned module AND fips140 mode enabled at run time
#   check.sh meta <binary>            read the build metadata (`go version -m`) and
#                                     require GOFIPS140 = the pin and fips140=on; for
#                                     binaries this runner cannot execute
#
# `run` is the stronger check: only the running binary can say the module is
# active. `meta` covers the cross-compiled darwin and windows binaries.
set -euo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"

pin() {
  local v
  v="$(sed -n 's/^ARG GOFIPS140=\(.*\)$/\1/p' "${root}/Dockerfile")"
  if [[ -z "${v}" ]]; then
    echo "::error::No 'ARG GOFIPS140=' line in the Dockerfile; the FIPS pin is missing." >&2
    exit 1
  fi
  printf '%s\n' "${v}"
}

# A module "matches" the pin when it is the pin itself or the pin's resolved
# snapshot: Go 1.27.4 builds GOFIPS140=v1.0.0 as v1.0.0-c2097c7c.
matches() {
  [[ "$1" == "$2" || "$1" == "$2"-* ]]
}

case "${1:-}" in
  pin)
    pin
    ;;
  run)
    shift
    [[ $# -ge 1 ]] || { echo "usage: check.sh run <cmd> [args...]" >&2; exit 2; }
    want="$(pin)"
    out="$("$@" -version)"
    printf '%s\n' "${out}"
    module="$(sed -n 's/^fips140 module: //p' <<<"${out}")"
    mode="$(sed -n 's/^fips140 mode: //p' <<<"${out}")"
    if ! matches "${module}" "${want}"; then
      echo "::error::FIPS module is '${module:-missing}', want ${want} (the Dockerfile's GOFIPS140)." >&2
      exit 1
    fi
    if [[ "${mode}" != "enabled" ]]; then
      echo "::error::FIPS 140-3 mode is '${mode:-missing}' at run time, want enabled." >&2
      exit 1
    fi
    echo "PASS — FIPS 140-3 module ${module}, mode enabled."
    ;;
  meta)
    bin="${2:?usage: check.sh meta <binary>}"
    want="$(pin)"
    info="$(go version -m "${bin}")"
    module="$(sed -n 's/^[[:space:]]*build[[:space:]]*GOFIPS140=//p' <<<"${info}")"
    godebug="$(sed -n 's/^[[:space:]]*build[[:space:]]*DefaultGODEBUG=//p' <<<"${info}")"
    if ! matches "${module}" "${want}"; then
      echo "::error::${bin}: built with GOFIPS140='${module:-none}', want ${want}." >&2
      exit 1
    fi
    if [[ ",${godebug}," != *",fips140=on,"* ]]; then
      echo "::error::${bin}: DefaultGODEBUG is '${godebug}', want it to include fips140=on." >&2
      exit 1
    fi
    echo "PASS — ${bin##*/}: GOFIPS140=${module}, fips140=on."
    ;;
  *)
    echo "usage: check.sh pin | run <cmd> [args...] | meta <binary>" >&2
    exit 2
    ;;
esac
