# API v0 golden responses

**Generated. Do not edit by hand.** Written by `internal/fixtures` alongside the OSCAL,
and rewritten wholesale by `go run ./cmd/genfixtures`.

Computed by `internal/view`, the same code `go run ./cmd/mockserver` runs live over any
folder of OSCAL (#120). Every response validates against `api/openapi.yaml` in CI — both
that each golden satisfies the schema its path declares, and that the contract declares
nothing the mock cannot answer.

## These are illustrative shape, not projections

Cell states come from `project.StateAt` over the observations' expiries and the risks'
blocks-ato. That is the algorithm `docs/05-projection-engine.md` specifies, but this is
**not the projection engine**: there is no ledger, no materialisation, no invalidation along
a node's ancestry, and no ranking model. P2 builds those.

So: do not cite a number here as an engine result, and do not treat the ordering as the
ranking. What these are good for is shape, volume and the joins between endpoints.

Every value is derived by **parsing the OSCAL this same run emitted** through the standard
relationships (finding → observation → component, finding → risk → POA&M item), rather than
from the generator's own state. If a response cannot be recomputed from exported documents,
it does not belong in the contract either.

## Horizon

These goldens are computed for **2026-10-15**. The mock computes every response live
from the documents, so it honours the `horizon` query parameter (#120); these files are the
contract's examples and the regression baseline, not what the mock reads.

## Personas

Roles bind to a node and inherit downward, so each persona sees a **different tree** rather
than the same tree with parts greyed out. Select one with the `X-Horizon-Persona` header.

| Persona | Role | Sees |
|---|---|---|
| `ao-ods` | authorizing-official | Sees the organization, its boundaries and their systems. Roles inherit downward. |
| `so-ods-portal` | system-owner | Sees one boundary and its systems. Everything above it is 404, not 403. |
| `iso-bgm-grants` | information-system-security-officer | A different organization entirely, to show that two personas do not overlap. |

**A node outside the caller's tree returns 404, not 403** — identical to a node that does
not exist. The mock enforces that rather than describing it, because a client written
against a lenient mock is a client that breaks on the real service.

## The 800-53 axis

Heat and cell responses carry NIST families only. The fixtures also contain AWS Security Hub
controls, reaching a boundary through an inherited component definition — they are **off this
axis** until SPARC's crosswalk maps them (`sparc#1103`). Putting `ACM` beside `AC` would claim
a mapping this repository does not own.

## The KSI axis

`heat-ksi/` and `cell-ksi/` are the same nodes with `axis=ksi`: columns are FedRAMP 20x KSI
themes, placed through `oscal/mapping-fedramp-20x-ksi.json`, FedRAMP's own crosswalk written as
SPARC exports it. A control is under a theme when one of the theme's indicators names its exact
id; the heat names the crosswalk in `mapping` and counts the controls it places nowhere in
`offAxis`, and each control in a cell lists the indicators that placed it in `via`.
