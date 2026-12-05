# Pulling from SPARC

`sparcpull` copies one SPARC instance's SSPs, assessment plans, assessment results, POA&Ms and mapping collections
into a folder, as the validated OSCAL that SPARC's `/api/v1` exports. That folder is what
[Using Your Own OSCAL](Using-Your-Own-OSCAL) serves.

## Before you start

You need a SPARC API token: a service-account token (`sparc_…`) from a SPARC administrator, or an OIDC token if your
SPARC runs in `oidc` or `hybrid` mode. You get the documents that token can read.

The token is read only from a file that you alone can read. It is never a flag, which would put it in the process list
and your shell history:

```bash
umask 077
printf '%s' 'sparc_…' > ~/.config/sparc-token
```

## Pull

```bash
./sparcpull-linux-amd64 -url https://sparc.example.gov -token-file ~/.config/sparc-token -out ./my-oscal
```

The URL and token file can come from `HORIZON_SPARC_URL` and `HORIZON_SPARC_TOKEN_FILE` instead. The output looks
like this; the counts are your instance's:

```text
ssp     3 listed, 3 transferred, 0 unchanged (304)
sap     3 listed, 3 transferred, 0 unchanged (304)
sar     3 listed, 3 transferred, 0 unchanged (304)
poam    4 listed, 4 transferred, 0 unchanged (304)
mapping 6 listed, 6 transferred, 0 unchanged (304)
grant added   ssp-acme.json authorizing-official 3f6c… "Pat Example"
2 grant change(s)
```

## What to expect

| Behaviour | Why |
|---|---|
| Only `https://` URLs, on every host including `localhost` | Plain http is not acceptable for a FedRAMP High system. There is no switch to allow it |
| SPARC's certificate must chain to your system's trust roots; there is no CA-file option | Trust will follow SPARC's trust-store model when it lands, not a per-deployment file |
| A second run with nothing changed transfers nothing | Each document's ETag is cached (`-cache`); SPARC answers 304 and the cached copy is used after its digest is checked |
| Every role holder **added, removed or repointed** since the last pull is printed | A privilege change in a document is a grant, and should be reviewable after the fact |
| With `-ledger <file>`, every document and every role change is also recorded in an append-only, hash-chained ledger, and the run ends by printing the ledger's head | The ledger is the record Horizon will replay. A ledger that fails its own check stops the run before anything is fetched. A local copy changed outside `sparcpull` is refused rather than recorded |
| A document SPARC refuses to export as valid OSCAL is named, and the run exits 1 | `sparcpull` asks only for schema-validated OSCAL. Fix it in SPARC |
| The first run marks the folder; a later run refuses a folder without the mark | A run removes documents SPARC no longer lists, so it must never prune a folder you made |

> [!NOTE]
> `sparcpull` does not verify document signatures yet: SPARC does not sign its OSCAL exports. What it pulls is
> demo input for now, not evidence.

Then check the folder with `treereport` and serve it. The tester guide's
[section 8](https://github.com/risk-sentinel/sparc-horizon/blob/main/docs/testing.md#8-pull-from-a-sparc-instance)
has the full detail.
