# 05 Projection engine

Everything in a cell comes from OSCAL fields, so any cell can be recomputed from the exported documents alone. That recomputation is the audit test.

```go
func StateAt(c Control, t time.Time) State {
    down := c.Failing ||
        (c.Expires != nil && !c.Expires.After(t)) ||
        (c.MilestoneOpen && c.Milestone != nil && !c.Milestone.After(t))
    return State{Down: down, Blocks: down && c.BlocksATO, Inherited: c.Inherited}
}

func Roll(kids []Agg) (a Agg) {
    for _, k := range kids {
        a.Total += k.Total * k.Weight // FIPS 199 weight
        a.Pass += k.Pass * k.Weight
        a.Blockers += k.Blockers      // any blocker stays visible upward
        a.Worsening = a.Worsening || k.Worsening
    }
    return a
}
```

## What a control reads from its documents

| Input | Read from | Rule |
|---|---|---|
| Failing | The finding's `target.status.state` | `not-satisfied` is failing. A later result overrides an earlier one for the same control and component |
| Expires | The observation's native `expires` | The earliest across the finding's observations governs: a claim is only as current as its stalest evidence |
| Milestone | A POA&M item naming the finding, risk or observation; its risks' remediations; their tasks of type `milestone` | The earliest milestone still open. Open means the risk is still open and the remediation is not `completed`. The date is the task's `on-date`, or the end of its `within-date-range`. Tasks nest, and nested milestones count |
| Blocks ATO | The risk's `blocks-ato` prop **and** its `status` | Only `closed` and `deviation-approved` end a risk. Any other status, including one OSCAL does not define or none, still blocks: an unreadable status fails towards showing the risk |
| Inherited | The SSP's `by-components[].inherited[].provided-uuid`, joined to the provider SSP's `export.provided[].uuid` | The control is also down when the provider's assessment of that control is down: on the providing component if the provider assessed it, otherwise on any component. Followed through chains of providers, eight deep, so a cycle in the documents terminates |

**An inherited control is only as current as its provider's.** The leveraging boundary's own
half (its `satisfied` statement, assessed by its own findings) and the provider's half must both
be current for the control to pass. A provider's **blocker does not propagate**: it blocks the
provider's authorization, and how far it reaches into the boundaries that leverage it is the
blast radius (P6), not a red cell here. An inheritance that does not resolve, because no SSP in
the set exports the provided uuid or the provider never assessed the control, is reported, and
the control is judged on its own evidence.

A reason never names the provider's boundary. It may be outside the caller's tree, and a reason
must not disclose what a 404 would hide.

**Every cell names its evidence** (threat model TM-3): each observation and POA&M item behind
each control in it, passing or not, and behind what those controls inherit, by the SHA-256 of
the carrying document's bytes as received. That list is computed today and not served: a
provider's half names documents the caller may not be able to see, so it is filtered by the 404
rule before it is exposed, with materialisation (P2-4).

## Cell rules

| Channel | Source |
|---|---|
| Fill | Projected pass ratio at the horizon: nominal ≥ 95%, watch ≥ 85%, degraded below that |
| Blocks ATO (red, with `!` glyph) | Any open risk with `blocks-ato` |
| Outline | An `expires` date or open POA&M milestone falls inside the look-ahead window |
| Inherited | Implemented through an `inherited` statement, and down when the provider's half is |
| Column order | Blockers descending, then pass ratio ascending; nominal columns collapse into `+N` |
| Column axis | 800-53 families, or KSI themes through SPARC's KSI crosswalk: a control is under every theme whose indicators name its exact id ([04 API](04-api.md#the-ksi-axis)). Placement is the only difference; the rollup is shared |

## Next-best-action ranking

```text
score = ATO impact × urgency × crosswalk reach ÷ effort
urgency = 1 ÷ days until breach (capped)
reach   = framework requirements cleared, from SPARC mappings
```

Weights are configuration, and every ranking is logged so the ordering can be reviewed with users.

## The ledger

`internal/ledger` is the append-only, hash-chained record that materialisation and
`horizon rebuild` replay. P2-3 built it, and `sparcpull -ledger <file>` writes it.

| Entry type | Records |
|---|---|
| `document-received` | A document taken in: its file name (the key later entries use), kind, SPARC id, document-level UUID, export URI, ETag, size, and SHA-256 over the bytes as received |
| `document-removed` | A document SPARC no longer lists, with the last digest recorded for it |
| `grant-changed` | One role grant added, removed or repointed in an SSP, as its own entry apart from the content edit that carried it (TM-1) |

Attestations (P4) and AO decisions (P5) are added as their own types. `anchored` is reserved for
the TM-4 anchor and refused until it exists.

**The chain.** Each entry is the RFC 8785 (JCS) form of
`{"at", "payload", "prev", "seq", "type"}`, and its hash is the SHA-256 of those bytes. `prev`
is the previous entry's hash, or 64 zeros for the first. `Verify` recomputes every hash and
link and names the first entry that breaks, and `Open` refuses to append to a ledger that
fails. The JCS implementation covers what entries contain (objects, arrays, strings,
integers to ±(2^53−1), booleans, null) and refuses fractions and exponents.

**Append-only, twice.** The Go API has no update or delete path, and SQLite triggers refuse an
UPDATE, a DELETE, or an INSERT whose `seq` or `prev` does not continue the chain. The triggers
stop Horizon's own mistakes. Someone holding the file can drop them, which `Verify` detects
until a consistent head is republished, and the anchor (TM-4) is for that.

**Documents are referenced, not copied.** An entry carries a document's digest and URI, the
way OSCAL back-matter references a resource. SPARC holds the bytes. The document UUID names
the revision and the digest pins its bytes, because one revision can render to different bytes.
SPARC renders exports on request, so replaying history needs it to keep each revision's bytes
(risk-sentinel/sparc#1434). Until then the recorded file in `sparcpull`'s folder is the copy,
and a change is attributed only against a copy whose digest is the one the ledger last
recorded.

**The anchor.** The ledger's head (its id, last `seq` and hash) is logged on every
`sparcpull -ledger` run. It is anchored by posting it to SPARC, which stores it write-once
and returns a URI (risk-sentinel/sparc#1435). Horizon holds no cloud storage credential.

**What-if overlays** are handed a `ledger.Reader`, which cannot append (TM-2).

## Materialization

- Projections are materialized per node for horizon buckets: today, +7, +14, +30, and every decision date its SSPs declare (`internal/materialise`, P2-4).
- What is stored is a node's heat and its next action at each bucket, once per node. Who may see it is checked on every request, as for a live answer, so the 404 rule is never cached.
- Each stored answer is keyed by the digest of the documents it was computed from: the exports of the boundaries at or beneath the node, and of every boundary those inherit a control from, to depth 8. This is the same set the recompute audit downloads. A stored answer is reused only while that digest is unchanged.
- So a changed document invalidates its boundary, the boundary's ancestry, **and every boundary inheriting from it, in any organization, with their ancestry**, and nothing else. Invalidating along the ancestry alone would leave an inheriting boundary's answers stale. The set is computed from the digests, not traversed from a list of edges.
- A stored answer is byte-identical to the live one. A test holds that for every persona, node and bucket, and another requires the same HTTP responses from both.
- When the day turns, the buckets move with it, and the new ones are computed on first use or by the next warm.
- Arbitrary slider values, cells, chains and exports are computed on demand.
- Stored answers live in a cache file of their own, never in the ledger's, and can be deleted at any time. `horizon rebuild` recomputes everything from the ledger.
- `horizon serve` reads only what the ledger records. Each document is read from the folder and refused unless it hashes to the recorded digest. It checks the ledger every `-poll`, and when the head moves it verifies the chain, swaps the engine, and recomputes whatever the change reached. Every answer states the ledger head it came from.
- What-if overlays reuse the same functions over a copy-on-write view of the ledger.
