# govulncheck → HDF: plan (draft, local, not committed)

Written 2026-11-16, after #111 / PR #112 put `govulncheck` in CI as a gate. Nothing here is built yet, and none of
it is decided. It records what was measured, so the work can start without re-deriving it.

## Why

`govulncheck` answers a question no other scanner in the pipeline answers: is a vulnerable **function** reachable
from this code? Grype and Trivy match on version, so they report every advisory against every module in `go.mod`,
reachable or not. Today the govulncheck result only gates the PR and is kept as a workflow artifact. It reaches no
evidence store, and the SCA evidence carries no reachability context.

Two outcomes are wanted:

1. **Reachability context on the SCA evidence:** a Grype or Trivy finding that govulncheck shows is never called
   should say so, with govulncheck as the evidence and an expiry date.
2. **govulncheck's own results as HDF:** reachable findings recorded as evidence in their own right, with call traces.

## What govulncheck emits (v1.9.0, measured on the canary)

Formats: `text`, `json`, `sarif`, `openvex`.

- **`json`** is a stream of messages: `config` (scanner version, database), `progress`, `SBOM` (modules, package
  roots), `osv` (full advisory records, 193 for the canary) and `finding` (one per match).
- **Identifiers** are Go's (`GO-2022-1059`). The CVE and GHSA IDs are `aliases` on the `osv` record.
- **No severity.** `osv.severity` is `null`; the Go database doesn't carry CVSS. The severity lives in the GitHub
  advisory database under the GHSA alias: GHSA-69ch-w2m2-3vjp is high, CVSS 7.5, CWE-772.
- **Reachability is the finding level.** A `finding` whose `trace[0].function` is set is symbol level (your code
  calls it), and the trace runs down to file and line (`ParseAcceptLanguage` `parse.go:158` ← `main` `main.go:18`).
  Without a function it is package level (imported, not called) or module level (required, package unused).

## The three routes, measured

| Route | What hdf-cli 3.7.2 produces | Verdict |
|---|---|---|
| `-format sarif` → `hdf convert --from sarif` | A valid v3 **results** document: 3 requirements, CVE/GHSA in tags, NIST/CCI tags | **Not for evidence.** All 3 come out `failed`, including the 2 unreachable ones, and impact comes from the SARIF level (`error` 0.7, `note` 0.3), not from CVSS. It would assert findings that govulncheck itself says don't apply |
| `-format openvex` → `hdf convert --from openvex` | A valid v3 **amendments** document: 2 overrides, one per `not_affected` statement, each `status: passed`, `justification: vulnerable_code_not_present`, evidence = the VEX document's hash, `expiresAt` +1 year. The reachable (`affected`) advisory produces no override | **The right shape for outcome 1**, with two gaps (below) |
| A native `govulncheck` source in hdf-libs | Doesn't exist | **The right shape for outcome 2.** Upstream work |

### The two gaps in the OpenVEX route

1. **The override is keyed by the Go ID.** `requirementId: GO-2026-5970`. Grype and Trivy HDF key the same advisory
   by CVE or GHSA; grype's converter writes `Grype/CVE-2026-56852` (`Grype-Ignored-Match/<CVE>` when ignored). The VEX statement carries `aliases: ["CVE-2026-56852"]`, but the converter
   drops them, so the amendments match **nothing** in the SCA evidence as produced.
2. **`type: falsePositive`.** The finding isn't false: the vulnerable code exists in the module, it just isn't called.
   The amendment vocabulary should say "not affected" or "not reachable", or an assessor reading the POA&M is
   misled.

## Plan

### Phase 1: reachability amendments over the SCA evidence (this repo)

1. **Emit:** in `govulncheck.yml`, also run `govulncheck -format openvex ./...` on the `module` row. Upload it, and on
   `main` emit it to the evidence store next to the SCA HDF (`<boundary>/<date|latest>/sparc-horizon/govulncheck/`).
2. **Convert:** `hdf convert --from openvex` → amendments.
3. **Re-key, until upstream fixes gap 1:** write one override per alias (CVE and GHSA) by reading the aliases back
   from the VEX, in each converter's requirement-ID form (`Grype/<CVE>`; read Trivy's from a real HDF first), so
   each matches the Grype/Trivy requirement IDs. This is a small script, and it must assert that
   every override matched a requirement, so a silent zero-match fails loudly.
4. **Apply:** `hdf amend` the re-keyed amendments to the Grype and Trivy HDF from `sca-scan.yml`. The SCA lanes are
   ported from container-build-sign, so the apply step belongs in a sparc-horizon caller step, not in the ported files
   (or upstream first, if container-build-sign wants it for every repo).
5. **Assert:**
   - the amended HDF validates (`hdf validate`, v3);
   - the count of findings now marked not-affected equals the count of overrides that matched;
   - a canary proves the path: an unreachable advisory in the fixture module becomes `passed` with the govulncheck
     evidence.
6. **Keep the gate as it is:** symbol-level findings still fail the PR. Amendments only annotate what doesn't apply.

**Open questions for phase 1:**

- Expiry: hdf-cli defaults to +1 year. Reachability changes with every commit, so a much shorter expiry, or
  re-emitting on every `main` run (amendments that are always fresh), is more honest.
- Whether the re-key belongs here, or as a container-build-sign helper shared by every Go repo (#380 makes that
  more useful).

### Phase 2: a native `govulncheck` source in mitre/hdf-libs (upstream)

File an issue (and offer a PR) for `hdf convert --from govulncheck` that reads the JSON stream. It should use hdf-libs'
existing **mapper schema** (`hdf-mappings`), the same way the other converters carve a native tool's output down to
NIST 800-53 and CCI, rather than inventing tags:

- **CWE → NIST 800-53:** `cwe.NISTControls(cweID)` (revision-aware: `NISTControlsForRevision`), as gosec-to-hdf
  does. govulncheck's OSV carries no CWE, but the GHSA alias does (GHSA-69ch-w2m2-3vjp → CWE-772), so the CWE
  comes in with the severity lookup.
- **NIST → CCI:** `cci.NISTToCCI(controls)`, the curated table grype-to-hdf uses, so every requirement carries both.
- **Fallback when no CWE resolves:** `shared.DefaultRemediationNIST` (SI-2, RA-5), the set for flaws that need
  patching, and `BuildNISTCCITags` for the tag map. A reachable vulnerable dependency is a remediation finding, so SI-2
  is right here.
- **Worth raising at the same time:** grype-to-hdf tags its matches with `DefaultStaticAnalysisNIST` (SA-11, RA-5),
  measured in the v3.3.2 source. For vulnerable packages, `DefaultRemediationNIST` (SI-2) looks like the better
  fit, and govulncheck and grype findings on the same CVE should land on the same controls.

Field mapping:

| govulncheck | HDF |
|---|---|
| one `osv` record that has a `finding` | one requirement, `id` = the Go ID, tags with CVE, GHSA and CWE aliases, `refs` from `references`; `nist` and `cci` tags from `hdf-mappings` as above |
| symbol-level `finding` | result `failed`; message = the call trace with file:line |
| package- or module-level `finding` only | result not applicable (or `passed`), message "imported, not called" / "required, not imported" |
| `fixed_version` | in the result message and a `fix` tag |
| severity | not in the Go database: map from the GHSA severity (or leave impact at a documented default and tag `severity: unknown`), never invent one |
| `config`, `SBOM` | target and scanner metadata: scanner version, database, module count |

The `hdf-converter-development` skill covers this workflow: confirm it isn't already supported, map the fields,
build a regression baseline from real output (the canary is one), and wire up the command.

Also worth raising with hdf-libs at the same time: the OpenVEX converter's gap 1 (emit an override per alias, or
carry aliases on the override) and gap 2 (the `falsePositive` type for `not_affected`).

## Not in scope

- SARIF to the GitHub Security tab. Useful for browsing, not evidence; separate decision.
- Changing the merge gate. #112's gate (symbol level fails) stays as it is.

## Measurements to re-check before starting

- hdf-libs mapper API: read from the local `~/GitHub/hdf-libs` checkout at `hdf-cli/v3.3.2`. Re-read at the release
  the converter would target.
- hdf-cli version: these were measured on 3.7.2. Re-run the OpenVEX conversion on whatever the image ships then;
  gaps 1 and 2 may be fixed upstream.
- govulncheck version: v1.9.0, from `tools/go.mod`.
- The canary: `tests/govulncheck-fixture/` (GO-2022-1059 reachable; GO-2026-5970 and GO-2026-6629 not), which gives
  both an `affected` and two `not_affected` statements to test against.
