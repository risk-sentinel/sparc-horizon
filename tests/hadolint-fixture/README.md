# hadolint canary

`canary.Dockerfile` is a **deliberately defective** Dockerfile: `FROM alpine:latest`, which hadolint reports as
**DL3007**. It is never built.

## Why

`Dockerfile lint` passing on the real `Dockerfile` cannot, on its own, tell apart a clean Dockerfile and a
hadolint that checks nothing. The canary must be reported on every run.

## How it is used

`container.yml`'s `Dockerfile lint` job runs the pinned hadolint image over this file after the real one, and
fails unless hadolint exits non-zero **and** reports DL3007.

## Why it is invisible to everything else

It is not named `Dockerfile`, so nothing builds it, and Dependabot's `docker` ecosystem does not watch `tests/`.
SonarCloud excludes `tests/**`. Do not "fix" it.
