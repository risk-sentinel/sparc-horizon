# 07 Security

**A refusal is a 404.** Every node-scoped call authorizes against the node the request names, and
a node the caller holds no role on returns 404 — identical to a node that does not exist. A 403
would confirm that a boundary exists and roughly what it is, across organizations that are not
meant to see each other. Frozen into the contract in #61; the cost, that a mistyped node id reads
the same way, is accepted.

| Area | Approach |
|---|---|
| Identity | OIDC with the agency IdP. Party UUIDs map to subjects through each party's `external-ids` (`scheme` the issuer, `id` the subject; #156), so roles come from `responsible-parties` in the documents |
| Authorization | Roles bind to a node and inherit downward. Every API handler checks the node, not the endpoint |
| Integrity | The ledger is append-only and hash-chained over JCS entries, refused an edit by its own database, and verified before every append (`internal/ledger`, P2-3). Its head is anchored through SPARC, where Horizon cannot rewrite it (risk-sentinel/sparc#1435, open; TM-4). Evidence is hashed and signed; exports carry the chain head for verification |
| Federation | mTLS to SPARC peers using the existing trust fabric; bundles are verified before ingestion |
| What-if isolation | Overlays are copy-on-write, never persisted, and cannot emit OSCAL or `saf attest` files. Enforced by type, not by a runtime check: an overlay holds a `ledger.Reader`, which has no method that writes, and a test requires code that tries to fail to compile (TM-2) |
| Container | Minimal UBI 10 root filesystem (four Red Hat packages, no shell or libraries), non-root, static binary; SBOM and image signature produced in the pipeline |
| Dogfooding | Horizon runs through the same reusable SAF pipeline and produces its own HDF and OSCAL package |
