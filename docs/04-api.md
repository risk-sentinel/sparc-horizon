# 04 API v0

Frozen as OpenAPI at the end of phase 0 so interface work can start on mocks. Skeleton: [`api/openapi.yaml`](../api/openapi.yaml).

| Method and path | Purpose |
|---|---|
| `GET /v1/tree` | Nodes visible to the caller, with role bindings |
| `GET /v1/nodes/{id}/heat?horizon=23d&axis=800-53` | Rows, ordered columns, collapsed families, cell states |
| `GET /v1/nodes/{id}/cell?col=CP&horizon=23d&axis=800-53` | Controls down in a cell, ranked, with reasons |
| `GET /v1/controls/{uuid}/chain` | Evidence, observation, finding, risk, POA&M |
| `GET /v1/nodes/{id}/next-action` | Top-ranked action for this lens |
| `POST /v1/attestations` | Submit an M&O attestation |
| `POST /v1/attestations/{id}/sign` | Sign a reviewed attestation |
| `POST /v1/decisions` | AO risk acceptance with conditions |
| `POST /v1/whatif` | Create a copy-on-write overlay; returns an overlay ID for heat calls |
| `GET /v1/nodes/{id}/blast-radius` | Leveraging boundaries affected by a provider cell |
| `GET /v1/export/oscal/{boundary}` | AR and POA&M for any GRC to render |

All node-scoped endpoints check the caller's role on the node, not on the endpoint. See [07 Security](07-security.md).

**Frozen at the end of P0.** [`api/openapi.yaml`](../api/openapi.yaml) is the contract: request
and response schemas for all eleven paths, a shared error shape, and the refusal rule below.
Changes after this are versioned rather than edited in place, because P1's client and P3's HUD
are both built against it.

## A refusal is a 404, never a 403

A node the caller holds no role on returns **404**, identical to a node that does not exist.

Horizon's tree spans organizations that are not meant to see each other. A 403 confirms that a
boundary exists, that it is called something in particular, and by inference who owns it — a
disclosure a federated HUD should not make. The cost is accepted and written down rather than
left to be rediscovered: a mistyped node id is indistinguishable from one the caller may not see.

The same rule applies one level down. A chain is reached by implemented-requirement UUID, and a
requirement whose component the caller cannot see is refused the same way a node is.

## The mock

`horizon mock` (or `go run ./cmd/mockserver`, the same server under its old name) serves the
contract over a folder of OSCAL documents: the fixture
federation by default, or any SSP, assessment plan, assessment results and POA&M (`-dir`).
`internal/view` computes every response from the documents at the requested `horizon`, joining them
through the standard OSCAL relationships (#120); the goldens in
[`fixtures/api/`](../fixtures/api/README.md) are the same code's output over the fixtures, kept as
the contract's examples and the regression baseline. An `X-Horizon-Persona` header selects the
caller; each persona sees a **different tree** rather than the same tree with parts greyed out,
which is what makes the 404 rule coherent.

It has no ledger and persists nothing: state is computed when asked, which is P2's projection
without its materialisation. `horizon serve` is the same handlers (`internal/api`) over the ledger,
answering the horizon buckets from stored answers and stating the ledger head on every response
(`X-Horizon-Ledger-Head`) and on exports (`ledger`) (#19, P2-4). Until sign-in lands (#191), it takes
the same persona header, and only on loopback. It answers the write endpoints with 501 rather than
accepting a write and forgetting it. The export names a boundary by slug or SSP UUID and lists its
SSP, assessment results, POA&Ms and the component definitions its requirements come from, each
document with its `sha256`; the mock serves those documents byte for byte at the `href` it gave,
`/oscal/<file>`, under the same 404 rule. That route is the mock's, not the contract's, which says
only that `href` is a string. [`docs/testing.md`](testing.md) walks every read endpoint as each
persona. CI asserts that every golden validates against the schema
its path declares, and that the contract declares nothing the mock cannot answer.

## The recompute audit

Every answer must recompute from exported OSCAL alone (`docs/09-acceptance.md`). `cmd/recomputeaudit`
checks that against a running server the way an outside auditor would: as each persona, it reads the
tree, exports every boundary it can see, downloads each document and checks it against the export's
`sha256`, then rebuilds the engine from those bytes and asks it every question the server answered:
tree, heat, every drawn cell, next action, every chain and every export, at today, +7, +14, +30 and
each SSP's `next-decision-date`. Any difference fails it, byte for byte, and so does a run that
compared nothing. It is a required check against the image (#19, P2-2).

**"Alone" means the exports of the boundaries a cell depends on.** An inherited control is down when
its provider's is (`docs/05-projection-engine.md`), so a leveraging boundary's cells depend on its
provider's documents. A boundary's own export does not carry them, because the provider may be a
boundary the caller cannot see, and the 404 rule wins. The audit recomputes from the union of the
exports it can reach (owner decision, 2026-12-04).

The first run found the one input the exports did not carry: component definitions, which key the
chain of a control that reaches a boundary only through one. The export now lists them.

## Heat response

```json
{
  "node": "enterprise-it",
  "horizon": "2026-10-11",
  "axis": "800-53",
  "columns": ["CP", "RA", "SI", "AC", "CM"],
  "collapsed": ["AU", "IA", "IR", "PS", "SC"],
  "rows": [
    {"id": "portal", "name": "Portal", "cells": [
      {"col": "CP", "state": "blocks", "blockers": 2, "worsening": true, "inherited": false},
      {"col": "RA", "state": "watch", "blockers": 0, "worsening": true, "inherited": false}
    ]}
  ]
}
```

Cell `state` is one of `nominal`, `watch`, `degraded`, or `blocks`. Keep cell payloads this small; details come from the cell and chain endpoints.

A row carries a cell only for the columns that survived collapsing, so `cells` is a subset of
`columns` — the example above has five columns and two cells. A family a row has nothing in is
omitted rather than drawn as passing: they are not the same claim.

**The `800-53` axis carries NIST families only.** Identifiers from another authority — AWS
Security Hub arrives through inherited component definitions — are off this axis until SPARC's
crosswalk maps them (`sparc#1103`). Placing `ACM` beside `AC` would claim a mapping this
repository does not own.

## The KSI axis

`axis=ksi` swaps the columns to FedRAMP 20x Key Security Indicator themes (#19, P2-5). It works
the same on the heat and on the cell. The placement comes from SPARC's crosswalk
`FedRAMP 20x KSI to NIST SP 800-53 Rev 5`, an OSCAL mapping-collection selected by its title
([03 Data model](03-data-model.md)). Nothing else changes: the rows, the cell rules and the
thresholds are the 800-53 axis's.

| Rule | What it means |
|---|---|
| Column | A theme code, the middle of the indicator id: `ksi-iam-aam` is under `IAM` |
| Placement | A control is under a theme when one of the theme's indicators names its **exact** control id. One control can be under several themes. An enhancement does not inherit its base control's themes |
| Relationship | Every relationship places the control except OSCAL's `no-relationship`. SPARC writes `intersects` |
| Off the axis | A control the crosswalk names under no theme, whatever authority issued it. The heat counts them in `offAxis` |
| Source | The heat names the crosswalk in `mapping` (uuid, title, version). Each control in a cell lists the indicators that placed it, in `via` (owner ruling 2026-12-12) |
| Refusal | No crosswalk with that title, or more than one: `409 axis_unavailable`. It never falls back to the 800-53 axis or to an empty heat. An axis the contract does not name is `400 bad_axis` |
| Export | Every boundary's export lists the crosswalk, because every KSI answer is placed through it, and the recompute audit recomputes both axes |

```json
{
  "node": "enterprise-it", "horizon": "2026-10-11", "axis": "ksi",
  "mapping": {"uuid": "51eb1536-8d94-4010-9eba-14f5836c4d36",
              "title": "FedRAMP 20x KSI to NIST SP 800-53 Rev 5", "version": "2026.11.02.01"},
  "offAxis": 4,
  "columns": ["IAM", "SVC", "MLA"], "collapsed": ["CNA", "RPL"],
  "rows": [{"id": "portal", "name": "Portal", "cells": [
    {"col": "IAM", "state": "degraded", "blockers": 0, "worsening": false, "inherited": true}
  ]}]
}
```

**In the HUD**, the axis is a pair of buttons beside the heat's heading, and it is in the URL (`a=ksi`;
800-53 is the default and is not written). Switching axis closes an open cell and evidence chain, since a
column names a family on one axis and a theme on the other. On the KSI axis the heat names the crosswalk
(title and version) and states `offAxis` as a count of controls under no theme, and each control in a cell
lists its `via` indicators. A theme column shows its code only: the crosswalk carries indicator ids, not
theme titles, and Horizon does not author FedRAMP's (owner, 2026-12-13). A `409 axis_unavailable` is said
in the heat's place, with the toggle still there; the HUD does not fall back to the 800-53 axis.
