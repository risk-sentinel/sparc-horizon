# Trivy image canary

A **deliberately vulnerable** container image, assembled at run time from two files:

| File | Becomes | Why |
|---|---|---|
| `alpine-release` | `/etc/alpine-release` | Trivy identifies the OS as Alpine 3.14 |
| `apk-installed` | `/lib/apk/db/installed` | An apk database listing `apk-tools 2.12.5-r1`, which carries **CVE-2021-36159 (CRITICAL)** |

`canary.sh build` makes the image `FROM scratch`, so nothing is pulled. `canary.sh check` reads Trivy's JSON report
and fails unless the OS is `alpine` and CVE-2021-36159 is reported as CRITICAL.

## Why

The container gate's only self-check was that Trivy *inventoried* the image (OS `redhat`, packages and Go modules
present). That catches a Trivy that cannot read the image, but not one that reads it and matches nothing: an empty
or stale vulnerability database, a changed severity filter, a broken ignore list. Horizon's image has had no
CRITICAL or HIGH findings since it was first built, so a clean result has never been distinguishable from a blind
scanner.

## How it is used

With the pinned Trivy and the release gate's flags (`--severity CRITICAL,HIGH`, JSON, exit code 0):

- `container.yml`, `Build and smoke the image`: on every pull request and push to `main`.
- `build-sign-publish.yml`, each `Verify` job: before the real scan, with the same generated `.trivyignore`, so
  every release run proves its own gate can fail.

## Why it is invisible to everything else

The two files are stored under names no cataloger looks for (`apk-installed`, not `lib/apk/db/installed`), so Syft's
source SBOM and the Grype and Trivy `fs` SCA gates never see a vulnerable package. SonarCloud excludes `tests/**`.
Do not "fix" the version.
