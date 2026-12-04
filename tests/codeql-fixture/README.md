# CodeQL canary

`canary.js.txt` is a **deliberately defective** JavaScript file: `s.replace("'", "\\'")` escapes only the first
quote, which CodeQL reports as **`js/incomplete-sanitization`**. It is never served or bundled.

## Why

CodeQL runs here through GitHub's **default setup**, which has no workflow file and cannot be pointed at a fixture.
Its evidence was the configured language list (S1-3): proof that it is set up, not that it can find anything. This
canary proves the CodeQL engine and query pack still detect a planted defect.

## How it is used

`codeql-canary.yml` checks the repository out into `repo/`, copies the file to `codeql-canary-src/canary.js` beside it (not a dot-directory: the JavaScript extractor skips hidden paths), runs
`github/codeql-action` over that directory only, with the default query suite and **`upload: never`**, and fails
unless the SARIF contains a `js/incomplete-sanitization` result.

`upload: never` is the point: the canary's alert must never reach the repository's code scanning results, where it
would be an open alert on `main`.

## What it does not prove

That default setup itself is still analysing the repository. That is the job of `Analyze (go)` and
`Analyze (javascript-typescript)`, which are required checks.

## Why it is invisible to everything else

It is stored as `.txt`, so default setup's JavaScript extraction, ESLint and the web build never see it. SonarCloud
excludes `tests/**`. Do not "fix" it.
