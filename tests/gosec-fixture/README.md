# gosec canary

`testdata/canary.go` is a **deliberately defective** Go file: `os.WriteFile` with mode `0644`, which gosec
reports as **G306**. It is never built into Horizon.

## Why

`golangci-lint` reporting no issues cannot, on its own, tell apart code with no gosec findings and a gosec that
stopped running: a linter dropped from the enabled set, a config that no longer applies, a runner image whose
binary changed. `ci.yml` already asserts gosec is *enabled*. This proves it still *detects*.

## How it is used

The `Go build, vet, lint, test` job copies `canary.go` into a throwaway module under `$RUNNER_TEMP`, writes its
`go.mod` there, and runs the runner image's `golangci-lint` over it with **this repository's `.golangci.yml`**.
The step fails unless gosec reports G306.

## Why it is invisible to everything else

- `testdata/` is skipped by `go list ./...`, so the repository's own lint run, `go vet`, `go test`, govulncheck and
  CodeQL's Go extraction never see it.
- There is no `go.mod` here; it is written at run time, so no SBOM or dependency scanner catalogs a module.
- SonarCloud excludes `tests/**` (`sonar-project.properties`).

Do not "fix" the file. Fixing it is how the canary stops being one.
