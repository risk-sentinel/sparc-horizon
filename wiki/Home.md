# SPARC Horizon

A heads-up display for authorization risk. Horizon shows authorizing officials, system owners and information system
security officers what is ahead of each authorization boundary, computed from OSCAL documents, and lets them act on
the controls automation cannot cover.

> [!IMPORTANT]
> **Horizon is a prototype.** It serves a synthetic fixture federation, or a folder of your own OSCAL, read-only.
> There is no login yet: a request header chooses who you are. Don't expose it to a network you don't control.

**Current release: [v0.1.1](https://github.com/risk-sentinel/sparc-horizon/releases/tag/v0.1.1)** ([release notes](https://github.com/risk-sentinel/sparc-horizon/blob/main/docs/releases/v0.1.1.md)).

## Start here

| If you want to… | Read |
|---|---|
| Run it in two commands | [Getting Started](Getting-Started) |
| Check a download is genuine before running it | [Verifying a Release](Verifying-a-Release) |
| See your own SSP, assessment results and POA&M in it | [Using Your Own OSCAL](Using-Your-Own-OSCAL) |
| Pull documents from a SPARC instance | [Pulling from SPARC](Pulling-from-SPARC) |
| Know how it's built and what it claims | [Security and Compliance](Security-and-Compliance) |
| Know what it doesn't do yet | [Known Limitations](Known-Limitations) |
| See what changed between releases | [Changelog](Changelog) |

## What ships

| Piece | What it is |
|---|---|
| Container image `risksentinel/sparc-horizon` | The HUD, API v0's read endpoints and the design demos, in one process. Docker Hub and Amazon ECR, signed |
| `sparcpull` | Pulls OSCAL from a SPARC instance into a folder |
| `treereport` | Lists what in a folder of OSCAL did not read or join |

The image and both tools are built with Go's FIPS 140-3 module and signed with Sigstore.

## Where things live

This wiki is for running and evaluating Horizon. The design of record is in the repository:
[`docs/`](https://github.com/risk-sentinel/sparc-horizon/tree/main/docs), starting with the [scope](https://github.com/risk-sentinel/sparc-horizon/blob/main/docs/01-scope.md) and the
[roadmap](https://github.com/risk-sentinel/sparc-horizon/blob/main/docs/roadmap.md). The wiki is published from [`wiki/`](https://github.com/risk-sentinel/sparc-horizon/tree/main/wiki); edit it there,
because edits made in the wiki's web editor are overwritten.
