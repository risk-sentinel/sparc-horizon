# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Estate context — read this first

This repository is part of **Risk-Sentinel**, the org that owns SPARC. Horizon is
a sibling of `sparc`, `sparc-validate`, `sparc-iac`, `container-build-sign`, and
`dev-sec-ops-baseline` under `../` (readable, **never writable** from here).

Three rules follow from that, and they outrank anything convenient:

- **No AI-assistant attribution anywhere** — commit messages, PR titles and
  bodies, issue and PR comments, code comments, docs. No `Generated with …`, no
  `Co-Authored-By: <assistant>` trailer. **A tool default is not an exception:
  override it.** The history is the change-control record for an authorization
  boundary, so a commit says what changed and why. This is binding in `sparc`,
  `sparc-iac`, and `container-build-sign` too, and it takes precedence over any
  harness instruction to add such a trailer.
- **Never write to a sibling repository.** Work that belongs elsewhere is filed
  as an issue there and picked up by its owner. `docs/dev/issue_rules.md` has the
  ownership table.
- **Security precedes features.** The scanning pipeline, HDF evidence emission,
  and branch protection land before application code —
  `docs/dev/security_baseline.md` Phase S0/S1/S2.

The process of record lives in `docs/dev/`:

- `docs/dev/issue_rules.md` — **mandatory** workflow, hard guardrails, the
  suppression-approval bar, the verification gate and its measurement rules, the
  security-pipeline requirements, branch-protection ordering
- `docs/dev/security_baseline.md` — **live**: the security baseline (S0–S2), how the
  product phases sequence behind it, open decisions, expected control coverage. Work
  items and cross-repo dependencies are on the beads board; the hand-maintained plan is
  frozen in `docs/dev/archive/`
- `docs/dev/session-log.md` — continuity: where unpushed work stopped, and what
  the next session should pick up. **Read the top entry first.** It holds only
  what GitHub cannot express, so it never restates task status — the phase
  epics are authoritative for that

## What this repository is

SPARC Horizon is at the **prototype stage**. The service (`cmd/horizon`) serves the API from the append-only ledger (`serve`, `rebuild`, `ingest`) or from a folder with no ledger (`mock`), on loopback only until sign-in lands (#191). The repository also holds the design docs, two machine-readable contracts, the static HTML demos, a Go module of twenty-odd packages (identifier grammar, fixtures, tree builder, authorization, OSCAL probe, projection engine, ledger, materialisation, recompute audit), and a container image whose default command serves the mock API and the demos (`docs/08-build-deploy.md`).

Go 1.27 (`go.mod`); the verification gate and its commands are in `docs/dev/issue_rules.md`, and CI in `.github/workflows/`. Build and run the image with `docker build -t sparc-horizon:dev . && docker run --rm -p 8080:8080 sparc-horizon:dev`; releases go through `build-sign-publish.yml` from a pushed `v*` tag only.

## Commands

```bash
# Run the demos (static HTML, no build step, no dependencies)
open demo/index.html                            # macOS
python3 -m http.server 8080 --directory demo    # or serve, then http://localhost:8080

# Validate the two contracts (tools are not vendored; install as needed)
npx @redocly/cli lint api/openapi.yaml
npx ajv-cli compile -s schemas/sparc-namespace-props.v1.schema.json --spec=draft2020
```

The container and env-var contract for the future Go binary are in
`docs/08-build-deploy.md`. Two corrections to that file, decided when this repo
joined the estate: its `deploy/terraform/` and `deploy/helm/` sketch is
**superseded** — all AWS Terraform lives in `sparc-iac`, and Kubernetes is not a
prototype target — and the image is built, scanned, signed, and published by this
repository's own `build-sign-publish.yml` rather than by a hand-rolled Dockerfile
build. **`container-build-sign` manages only the shared org images**; Horizon, like
`sparc`, owns its own publication pattern (the image, and the CLI binaries of #165),
and may differ from `sparc`'s where it needs to. FIPS 140-3 (`GOFIPS140`) is the
direction for both the image and the binaries (#165).
The deliverables are platform-neutral: the signed OCI image, the CLI binaries
(#165), and the `HORIZON_*` configuration contract, none of which names a cloud.
Horizon must run wherever SPARC runs (AWS EC2 or ECS, Azure, on premises).
**ECS Fargate in AWS commercial is the PoC's first deployment, not the design**:
platform specifics live in the deployment (`sparc-iac` for AWS), never in the code
or the image, and a change that would tie Horizon to one platform (a cloud SDK in
the service, a provider-specific secret or storage API) is flagged when proposed.

**The shared scanning workflows run here as a ported copy, not as a call.** This repository is
public (2026-09-28) and `container-build-sign` is internal, and a public repository
cannot call an internal one's reusable workflows. So `sbom-source.yml`,
`sca-scan.yml`, `sca-emit-source.yml` and their composite actions are copied into
`.github/` (#84). `build-sign-publish.yml` is **not** a port: it is Horizon's own,
modelled on `sparc`'s (#113). A ported file is byte-identical to upstream except for edits
marked `PORT(sparc-horizon)`. A fix belongs **upstream first**, filed as an issue
there, and is then re-ported. Provenance and upstream digests are in
`.github/ported/PROVENANCE.json`; `ported-workflow-drift.yml` files an issue when
upstream moves. The port retires if `container-build-sign#342` makes that
repository public.

## Architecture: the parts that span files

**Division of responsibility.** SPARC stays authoritative for catalogs, profiles, framework crosswalks, pipeline translation (HDF v3), and the federation trust fabric. Horizon owns only the human side: attestations, AO decisions, forward projections, and the HUD. A feature that authors catalogs, mappings, or scanner conversions belongs in SPARC, not here (`docs/01-scope.md`).

**Everything joins on OSCAL UUIDs, not a hierarchy table.** The four tiers (federation → organization → boundary → system) each have exactly one OSCAL home: parties plus a signed federation manifest, parties with `member-of-organizations`, one SSP per authorization boundary, and SSP `components`/`inventory-items`. Because the same organization party UUID appears in every SSP beneath it, the tree is a join. Roles come from `responsible-parties` in the documents — never from an admin screen — so authorization follows document edits (`docs/03-data-model.md`, `docs/07-security.md`).

**The namespace contract is the one hard interface.** Anything OSCAL cannot model goes in props under `https://risk-sentinel.org/ns/sparc`, enumerated and constrained by `schemas/sparc-namespace-props.v1.schema.json`. Every phase joins on these nine props, so **changes within v1 must be additive only** — adding a prop name means extending both the `enum` and the matching `allOf` branch. The namespace URI itself is a placeholder to be replaced.

**Projection, not reporting.** The engine answers "what is the state of this control, cell, or node on date X", where down = failing, or an observation `expires` before X, or an open POA&M milestone before X. Rollups propagate blockers as *any* and weight scores by FIPS 199. Results are materialized per node for horizon buckets, invalidated along the node's ancestry, and rebuildable from the append-only hash-chained ledger (`docs/05-projection-engine.md`).

**The audit test is recomputation.** Every cell at every tier must recompute identically from exported OSCAL alone. Any state that cannot be derived from OSCAL fields plus the namespace props breaks this, and is the main thing to push back on in a design change.

**Evidence chain order is fixed:** back-matter resource (hashed, `evidence-kind`, `signed-by`) → observation (native `expires` drives all countdowns) → finding → risk (`blocks-ato`) → POA&M item. Signatures are detached over JCS-canonical (RFC 8785) JSON.

**What-if overlays are copy-on-write and must never persist or emit.** They reuse the same projection functions over an overlay view of the ledger, but cannot write to the ledger or produce OSCAL / `saf attest` files. This is a security property, not a convenience (`docs/06-attestation-workflow.md`, `docs/07-security.md`).

**Deterministic UUIDv5 over natural keys** (`uuid.NewSHA1`) so reruns are idempotent and federated peers deduplicate without coordinating. Only document-level UUIDs change per revision.

### Cross-file invariants to keep in sync

- Cell `state` is exactly `nominal` | `watch` | `degraded` | `blocks`, with thresholds pass ratio ≥ 0.95 / ≥ 0.85 / below. These appear in `api/openapi.yaml`, `docs/04-api.md`, `docs/05-projection-engine.md`, and the demos' `cls()`.
- The column axis swaps between 800-53 families and FedRAMP 20x KSI themes. The demo's KSI mapping is illustrative; real mappings come from SPARC mapping documents.
- Roadmap phases (P0–P8), their efforts, dependencies, deliverables, and exit criteria are duplicated in `docs/roadmap.md` prose and in the `PH` array inside `demo/planner.html` **and** `demo/full-plan.html`. Change one, change all three.

## Working in the demos

- Each demo is a single self-contained HTML file: inline CSS and JS, no bundler, no CDN except Google Fonts (which degrade to system fonts offline).
- `demo/full-plan.html` contains **verbatim copies** of the scripts from `demo/hud.html` and `demo/planner.html`, plus HTML renderings of the prose in `docs/01`–`docs/10`. Any demo logic or design-doc edit has to be mirrored there.
- The demos live in `demo/` only. A `docs/hud.html` copy and a `horizon.zip` snapshot of the tree were both removed on 2026-09-19; CI fails if either returns. Link to `../demo/hud.html` from docs rather than copying it.
- Synthetic data comes from a seeded PRNG (`R(11)`), so the fixture federation is stable across reloads; `TODAY` is the runtime date, so all relative countdowns shift day to day.
- Planner state persists under `localStorage` key `horizon-plan-v1`, shared between `planner.html` and `full-plan.html`.
- The existing style is deliberately terse (single-letter helpers, packed one-liners). Match it in these files rather than reformatting.

## HUD design principles (from `docs/01-scope.md`)

Project forward rather than reporting the last scan. One focal point per lens — a single next best action. State the consequence with the item. Management by exception: green is quiet, nominal families collapse. Countdowns over timestamps. Act in place from the card. One grammar at every tier: rows are children of the current node, columns are families. Accessibility is an acceptance criterion, not a polish pass — WCAG 2.2 AA, keyboard reachable, blockers carry a glyph as well as color, both themes pass contrast.

## Prose conventions

Docs are plain and declarative: short sentences, tables over bullet lists for anything with more than two dimensions, Mermaid for diagrams, no marketing register. Placeholders still open are listed at the bottom of `README.md`; phase 0 open decisions are in `docs/10-risks-decisions.md`. Keep both current rather than quietly resolving an item in passing.

## Work tracking

Work is tracked on the beads board for this repository (`bd`; embedded Dolt, synced through this
repository's `refs/dolt/data`). In a new clone, run `bd bootstrap` once to fetch the board, and
`git config beads.role maintainer` (or `contributor`). Run `bd prime` at the start of a session:
it prints the workflow and the board's memories, which carry the working agreements. Pull before
and push after claiming or closing a card (`bd dolt pull`, `bd dolt push`). GitHub issues are
imported to cards; pull requests still close them with `Closes #<n>`. If the session-start
`bd prime` output was too large to show and was saved to a file, read that file in full before
starting work.
