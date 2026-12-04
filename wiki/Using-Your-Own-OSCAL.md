# Using Your Own OSCAL

Horizon reads OSCAL only. Put your **SSP, assessment plan, assessment results and POA&M** (JSON) in one folder and
point the server at it. Translating scanner output into OSCAL happens before Horizon, in SPARC or your own pipeline.

```bash
docker run --rm -p 8080:8080 -v "$PWD/my-oscal:/data:ro" risksentinel/sparc-horizon:v0.1.1 \
  -addr 0.0.0.0:8080 -dir /data -static /srv/horizon/web -demo /srv/horizon/demo
```

Arguments after the image name **replace** its defaults, so keep `-addr`, `-static` and `-demo` when you add `-dir`.
On Linux, if the folder came from `sparcpull`, add `--user "$(id -u):$(id -g)"`: it is readable by you alone.

## What Horizon does with it

| Step | From |
|---|---|
| The tree (federation → organization → boundary → system) | The SSPs' parties, `member-of-organizations`, and one SSP per authorization boundary |
| Who sees what | `responsible-parties` in the documents. There is no admin screen: authorization follows document edits |
| Each control's state | The standard chain: back-matter evidence → observation → finding → risk → POA&M item. An observation's `expires` drives every countdown |
| A control your assessment results never mention | Nothing: it is a **gap, not a pass**, and has no cell |

**Supported versions:** OSCAL 1.1.2, 1.1.3, 1.2.1, 1.2.2 and 1.2.3. Any other version is refused rather than read
with the nearest types. File names don't matter.

## Who you can be

With no `personas.json` in the folder, there is one persona per party holding a role Horizon knows:
`authorizing-official`, `system-owner` or `information-system-security-officer`. The startup log lists them, and the
HUD's **Viewing as** picker offers them. If your documents name roles differently, map them:
`-role-alias owner=system-owner` (repeatable).

## Read the startup log

Every link that did not resolve is listed, with the file and what was done about it. A document that could not be
placed in any SSP is not shown, and the log says so. If your documents join and nothing shows, look for
`could not be placed`, and check that findings carry `target.target-id` (for example `ac-2_obj`) and
`related-observations` with `subjects`.

`treereport` gives the same report without starting the server:

```bash
./treereport-linux-amd64 ./my-oscal          # exit status 1 if anything is wrong
./treereport-linux-amd64 -json ./my-oscal    # the same, as JSON
```

## Try it with NIST's examples

NIST's published example set is in the repository, so you can see this work before using your own documents. The
full walkthrough, with expected output, is the tester guide's
[section 7](https://github.com/risk-sentinel/sparc-horizon/blob/main/docs/testing.md#7-bring-your-own-oscal).
