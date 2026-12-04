# Known Limitations

Horizon is a **prototype**. This page says what it does not do yet, so an evaluation is not mistaken for a
deployment. The full plan is the [roadmap](https://github.com/risk-sentinel/sparc-horizon/blob/main/docs/roadmap.md).

## Not for production data

| Limitation | Consequence |
|---|---|
| **No login.** The `X-Horizon-Persona` header, or the HUD's picker, chooses who you are | Anyone who can reach the server can be anyone. Keep it on a network you control. OIDC sign-in comes with the production service (`cmd/horizon`) |
| **Read-only.** The write endpoints (attestations, decisions, what-if) answer 501 | You can see projections; you cannot act on them yet |
| **Computed at startup, held in memory.** Nothing is stored | Restarting re-reads the folder. There is no history yet |
| **Documents are not signature-checked.** SPARC does not sign its exports yet | What `sparcpull` brings in is demo input, not evidence |

## Not built yet

| Capability | Phase |
|---|---|
| Append-only ledger and the projection engine | P2 |
| HUD over live data, replacing the demos | P3 |
| Attestations and their signing | P4 |
| Authorizing official decisions and POA&M actions | P5 |
| Federation sync and blast radius | P6 |
| What-if mode | P7 |

## Known issues

| Issue | Workaround |
|---|---|
| `GODEBUG=fips140=only` panics | Not supported; the default `fips140=on` is what is tested. See [Security and Compliance](Security-and-Compliance#fips-140-3) |
| macOS quarantines downloaded binaries | Verify, then `xattr -d com.apple.quarantine <binary>` |
| Windows SmartScreen may warn about the binaries | They are Sigstore-signed, not Authenticode-signed. Verify with cosign, then allow |
| The Docker Hub tag `latest` is not maintained yet | Use a version tag or digest. `latest` will move only once a major version is chosen |

## FAQ

**Is this SPARC?** No. SPARC stays authoritative for catalogs, profiles, crosswalks and pipeline translation; Horizon
owns the human side: attestations, AO decisions, projections and the HUD. See the [scope](https://github.com/risk-sentinel/sparc-horizon/blob/main/docs/01-scope.md).

**Can I use it with OSCAL from somewhere other than SPARC?** Yes: any folder of OSCAL 1.1.2 to 1.2.3 SSP, assessment
plan, assessment results and POA&M documents. See [Using Your Own OSCAL](Using-Your-Own-OSCAL).

**Which cloud does it need?** None. The image runs on any container platform, and the tools on Linux, macOS and
Windows. ECS Fargate in AWS is the first planned deployment, not a requirement.

**Where do I report a problem?** A bug, in the repository's [issues](https://github.com/risk-sentinel/sparc-horizon/issues). A vulnerability, privately, through
the repository's **Security** tab.
