# Getting Started

Two ways in: the **container**, which is the whole prototype, and the **command-line tools**, which pull and check
OSCAL. Both start from the [current release](https://github.com/risk-sentinel/sparc-horizon/releases/latest). Verify before you run:
[Verifying a Release](Verifying-a-Release) explains each check.

## The container

You need [Docker](https://docs.docker.com/get-docker/) and [cosign](https://docs.sigstore.dev/cosign/system_config/installation/).

```bash
id='^https://github\.com/risk-sentinel/sparc-horizon/\.github/workflows/build-sign-publish\.yml@refs/tags/v'
iss=https://token.actions.githubusercontent.com

cosign verify --certificate-identity-regexp "$id" --certificate-oidc-issuer "$iss" risksentinel/sparc-horizon:v0.1.1
docker run --rm -p 8080:8080 risksentinel/sparc-horizon:v0.1.1
```

Then open:

| URL | What you get |
|---|---|
| <http://localhost:8080/> | **The HUD.** A heatmap from federation down to system, families as columns, cells you can drill into for the OSCAL evidence chain |
| <http://localhost:8080/v1/tree> | **API v0**, JSON. The read endpoints are listed in the [API doc](https://github.com/risk-sentinel/sparc-horizon/blob/main/docs/04-api.md) |
| <http://localhost:8080/demo/> | The original static design demos |

### Who you are

There is no login. The HUD's **Viewing as** picker, or the `X-Horizon-Persona` header for the API, chooses a
persona, and each persona sees only the part of the tree its roles cover. Anything else reads exactly as if it did
not exist (HTTP 404). The fixture federation has three:

| Persona | Role |
|---|---|
| `ao-ods` | Authorizing official, Office of Digital Services |
| `so-ods-portal` | System owner, Public Portal |
| `iso-bgm-grants` | Information system security officer, Grants Platform |

```bash
curl -s -H 'X-Horizon-Persona: so-ods-portal' http://localhost:8080/v1/tree
```

### Looking ahead

Horizon projects forward rather than reporting the last scan. The HUD's horizon date and look-ahead show each
control, cell and node as it will stand on that date: failing, or an observation that expires before it, or an open
POA&M milestone that falls due. The server's default horizon is set with `-horizon YYYY-MM-DD`.

## The command-line tools

Download the binary for your platform from the [release](https://github.com/risk-sentinel/sparc-horizon/releases/latest), with `SHA256SUMS` and
`SHA256SUMS.sigstore.json`. Verify it ([how](Verifying-a-Release#a-command-line-tool)), then:

```bash
chmod +x sparcpull-linux-amd64 treereport-linux-amd64
./sparcpull-linux-amd64 -version        # the last line must read: fips140 mode: enabled
./sparcpull-linux-amd64 -url https://sparc.example.gov -token-file ~/.config/sparc-token -out ./my-oscal
./treereport-linux-amd64 ./my-oscal     # exit status 1 if anything did not read or join
```

| Platform | Files |
|---|---|
| Linux | `sparcpull-linux-amd64`, `-linux-arm64` (and `treereport-…`) |
| macOS | `sparcpull-darwin-arm64` (Apple silicon), `-darwin-amd64` (Intel) |
| Windows | `sparcpull-windows-amd64.exe`, `treereport-windows-amd64.exe` |

Then [Pulling from SPARC](Pulling-from-SPARC) and [Using Your Own OSCAL](Using-Your-Own-OSCAL).

## From source

Building it yourself, and the full tester walkthrough, are in the repository's
[README](https://github.com/risk-sentinel/sparc-horizon#three-ways-to-run-it-from-source) and [tester guide](https://github.com/risk-sentinel/sparc-horizon/blob/main/docs/testing.md).
