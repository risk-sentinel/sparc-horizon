# Compliance artifacts

Horizon's own control story. This directory is the answer to the question Horizon
asks every system it projects: *show me the evidence*.

| File | What it is |
|---|---|
| [`nist-sp800-53-rev5-mapping.md`](nist-sp800-53-rev5-mapping.md) | The control table — status, implementation, evidence, code location |
| [`oscal/cdefs/`](oscal/cdefs/) | OSCAL component definitions, the machine-readable form of the same claims |
| [`threat-model.md`](threat-model.md) | The threat model and security architecture review |
| [`attestations/`](attestations/) | Dated, signed attestation records, each carrying a native `expires`. One per revision; superseded records are kept unmodified — see [`attestations/README.md`](attestations/README.md) |

## The rule this directory exists to enforce

**A control claim is worth exactly what the evidence behind it says, and nothing more.**

Horizon's product thesis is that a control's state is what can be recomputed from
exported OSCAL — not what a document asserts. A compliance directory that claims
controls Horizon cannot demonstrate would refute the product in its own repository.
So every row in the mapping carries an evidence column, and a row with no evidence
is marked `planned`, never `implemented`.

## Three layers, kept apart

Horizon is an application on a platform it does not own. Conflating the layers is how
these documents turn into fiction, so each row states which layer it belongs to.

| Layer | Owner | What Horizon may claim |
|---|---|---|
| **Authored** — authorization per node, the hash-chained ledger, evidence signing, what-if isolation, input validation | Horizon | Everything. This is the set Horizon implements and must evidence |
| **Pipeline** — secret scanning, static analysis, dependency updates, branch protection, signed commits, evidence emission | Horizon, via `dev-sec-ops-baseline` reusables | The configuration and its evidence. The scanners themselves are upstream |
| **Inherited** — per deployment. The first (AWS): ECS Fargate, the evidence bucket, KMS, ECR, the load balancer, the secret store | The deployment's owner (`sparc-iac` for AWS), `container-build-sign` | Nothing directly. Horizon records the boundary and what it assumes of the platform |

`issue_rules.md` asks for maximum documented **application-layer** coverage. The
inherited rows are there so an assessor can see where Horizon's responsibility stops —
not so Horizon can count someone else's controls as its own.

**The inherited layer belongs to a deployment, not to Horizon.** Horizon ships a
platform-neutral image and binaries (#168). The AWS rows below describe the first
deployment, ECS Fargate in AWS commercial; a deployment on another platform brings its
own inherited components and is recorded beside them, not in place of them.

## Leveraging the AWS service component definitions

[`awslabs/oscal-content-for-aws-services`](https://github.com/awslabs/oscal-content-for-aws-services)
publishes OSCAL component definitions for 230 AWS services, Apache-2.0, OSCAL 1.2.1 —
the same licence this repository carries. The inherited layer imports them by reference
rather than describing ECS or S3 in prose written here, which keeps the platform
description maintained by the party that owns the platform.

**Its control implementations are keyed to AWS Security Hub control IDs** (`ECS.1`,
`S3.5`), against its own Security Hub catalog. There is no NIST 800-53 linkage in that
content: a control there carries a severity, a trigger type and a Config rule id, and
nothing that names an 800-53 control. So the import supplies **component identity and
description**, not control satisfaction.

Crossing Security Hub to 800-53 rev 5 is a **mapping, and mappings belong to `sparc`**
(`docs/01-scope.md`). Horizon must not author one here — and does not need to: SPARC
already ships an AWS Security Hub to NIST 800-53 rev 5 converter, alongside runtime
ingestion of the AWS Labs component definitions. The attribution is *resolved upstream
and consumed*, not written here.

It is not usable yet. `sparc#1103` reports AWS Labs definitions importing as a document
with **zero controls**, which leaves the converter nothing to map. So inherited rows
below carry `pending sparc#1103` rather than a control id: the capability exists, the
data path into it does not work today, and that is a different statement from either a
claim or a gap.

## Attestations

A review by a human is evidenced the same way any other claim is: a hashed back-matter
resource, then an OSCAL observation carrying a native `expires` — the chain in
`docs/06-attestation-workflow.md`, applied to this repository. The expiry is what makes
Horizon's own review countable by the engine that counts everyone else's, so an expired
review reads as expired rather than as absent.

Until phase P4 builds the attestation path, the signature is the **signed commit** that
introduces the record. `main` requires verified signatures, so the assertion is
cryptographically bound to the content by the same mechanism that protects every other
change here, and is verifiable with `git log --show-signature`. That has a consequence
worth stating plainly: **signing the commit is the act of attesting.** Whoever signs is
asserting they performed the review, so the content is read before it lands, not after.

## Inline control comments

A control claim in the mapping must be checkable against the code that makes it. The
comment marks the site; the mapping is the index.

```go
// NIST: AC-3, AC-6
// Authorization is evaluated against the node the request names, not the endpoint it
// reaches. A handler that checks the endpoint passes for a node the caller may not read.
func (s *Server) authorizeNode(ctx context.Context, nodeUUID string) error {
```

```ts
// NIST: SI-10
// Overlay input is validated before it reaches the projection functions.
```

Rules:

- The tag is `NIST:` followed by comma-separated rev 5 control ids, enhancements in
  parentheses — `AU-9, SI-7(1)`.
- It goes on the declaration that implements the control, not on the file.
- Every id in a comment appears in the mapping, and every `implemented` row in the
  mapping names at least one location. The two are checked against each other; a claim
  with no site and a site with no claim are both defects.
- Comments state *why this satisfies the control*, not what the function does.

## OSCAL identifiers

Component and resource UUIDs are **deterministic UUIDv5** over a natural key, so
regenerating a definition does not churn identifiers and a federated peer can
deduplicate without coordinating — the same rule the product applies to its own
documents (`docs/03-data-model.md`).

```
namespace = uuidv5(URL_NAMESPACE, "https://sparc.risk-sentinel.org/ns")
          = 9f434272-f796-589b-b972-954790395630
component  = uuidv5(namespace, "component:horizon-ledger")
           = d1f77072-a767-587c-8444-8045e5622e83
resource   = uuidv5(namespace, "resource:nist-sp800-53-rev5-catalog")
```

The namespace is the registered one (`sparc#1155`), adopted in #54. Identifiers here were
regenerated under it at the P0-exit checkpoint (#64) — before that they derived from Horizon's
placeholder URI and were provisional, exactly as the fixtures were.

Document-level UUIDs are the exception: they change per revision, because a revision is
a different document.

### The natural keys, written down

Every key, once, so no one has to reconstruct them. **They were not recorded before #64**, and
recovering them meant brute-forcing the derivation — nine of eighteen fell out of the documented
convention and the rest had to be named afresh. A deterministic identifier whose key exists only
in someone's memory is not reproducible, which is the one property it is for.

| Natural key | Object |
|---|---|
| `component:horizon-attestation` | Attestation and evidence signing |
| `component:horizon-authz` | Node authorization |
| `component:horizon-ledger` | Append-only hash-chained ledger |
| `component:horizon-overlay` | What-if overlay |
| `component:horizon-pipeline` | SPARC Horizon change-control and scanning pipeline |
| `component:horizon-projection` | Projection engine and recompute audit (#19) |
| `component:horizon-service` | SPARC Horizon service |
| `resource:aws-cloudwatch-logs` | Amazon CloudWatch Logs — AWS component definition |
| `resource:aws-ecr` | Amazon Elastic Container Registry — AWS component definition |
| `resource:aws-ecs` | Amazon EC2 Container Service — AWS component definition |
| `resource:aws-elbv2` | Elastic Load Balancing v2 — AWS component definition |
| `resource:aws-iam` | AWS Identity and Access Management — AWS component definition |
| `resource:aws-kms` | AWS Key Management Service — AWS component definition |
| `resource:aws-s3` | Amazon Simple Storage Service — AWS component definition |
| `resource:aws-secrets-manager` | AWS Secrets Manager — AWS component definition |
| `resource:aws-service-component-definitions` | AWS service component definitions |
| `resource:aws-sts` | AWS Security Token Service — AWS component definition |
| `resource:horizon-design-docs` | SPARC Horizon design documents |
| `resource:nist-sp800-53-rev5-catalog` | NIST SP 800-53 rev 5 catalog |
| `implemented-requirement:horizon-pipeline:cm-7` | Pipeline component, CM-7 (#108) |
| `implemented-requirement:horizon-pipeline:si-7` | Pipeline component, SI-7 (#113) |
| `implemented-requirement:horizon-pipeline:cm-8` | Pipeline component, CM-8 (#113) |
| `control-implementation:horizon-service` | Service component's control implementation: the HUD (#122) and the SPARC client (#124) |
| `implemented-requirement:horizon-service:sc-18` | Service component, SC-18 (#122) |
| `implemented-requirement:horizon-service:si-15` | Service component, SI-15 (#122) |
| `implemented-requirement:horizon-service:sc-8` | Service component, SC-8: the SPARC client's transport (#124) |
| `implemented-requirement:horizon-service:ia-5` | Service component, IA-5: the SPARC client's token (#124) |
| `implemented-requirement:horizon-service:sc-13` | Service component, SC-13: Go's FIPS 140-3 module in the service and the CLIs (#165) |
| `control-implementation:horizon-projection` | Projection component's control implementation: the engine's inputs and the recompute audit (#19) |
| `implemented-requirement:horizon-projection:ca-7` | Projection component, CA-7: the recompute audit (#19, P2-2) |
| `implemented-requirement:horizon-projection:ca-5` | Projection component, CA-5: POA&M milestones project forward (#19, P2-1) |
| `implemented-requirement:horizon-ledger:si-7` | Ledger component, SI-7: received documents referenced by digest (#19, P2-3) |

Implemented-requirement UUIDs added from #113 on use `implemented-requirement:<component key without the component: prefix>:<control-id>`. The ones that predate it carry identifiers whose keys were not recorded, and keep them: regenerating them would churn every existing identifier.

Adding a component, a resource or an implemented requirement means adding its key here in the same change. A UUID in the
definition with no row here cannot be checked, and an unchecked "deterministic" identifier is
indistinguishable from a random one.

Custom properties are **not** invented here. The nine props under
`https://sparc.risk-sentinel.org/ns` are enumerated and constrained by
`schemas/sparc-namespace-props.v1.schema.json`, and v1 changes are additive only — a new
prop name means extending both the `enum` and the matching `allOf` branch. Where OSCAL
already has somewhere to put something, it goes there: `links` for references,
`remarks` for configuration dependencies, `implementation-status` for status.

## Updating this directory

`issue_rules.md` step 9 applies to any issue touching authentication, authorization,
audit, session management, crypto, signing, input validation, or configuration:

1. Update the affected rows in `nist-sp800-53-rev5-mapping.md` — status, summary, and
   the code location.
2. Update or add the component definition under `oscal/cdefs/`, with configuration
   dependencies in `remarks`.
3. Add or amend the inline control comments in the source touched.

A row whose evidence has not been produced yet stays `planned`. Moving a row to
`implemented` is a claim, and the reviewer is entitled to ask for the artifact.

## Validating the OSCAL

```bash
# The schema ships as a release asset, not in the OSCAL source tree —
# raw.githubusercontent paths under the tag return 404.
curl -sL -o /tmp/oscal_component_schema.json \
  https://github.com/usnistgov/OSCAL/releases/download/v1.2.3/oscal_component_schema.json

# draft-07, and ajv-formats must be loaded explicitly: without -c the schema
# itself is rejected for an "unknown format uri-reference" before it reads a
# single document, which looks like a schema error rather than a missing plugin.
# Both packages go to npx: `npx ajv-cli@5 … -c ajv-formats` alone fails with
# "Cannot find module 'ajv-formats'" (#153).
npx -p ajv-cli@5 -p ajv-formats@3 ajv validate --spec=draft7 -c ajv-formats \
  -s /tmp/oscal_component_schema.json \
  -d 'docs/compliance/oscal/cdefs/*.json'
```

Verified against `v1.2.3` on 2026-11-16 (#115): `sparc-horizon.oscal.json valid`, and a copy with a corrupted UUID rejected. The definition moved from 1.2.1 to 1.2.3 because the lower schemas have known issues.

Tooling is not vendored in this repository; install on demand, as with the contract
checks in `CLAUDE.md`.
