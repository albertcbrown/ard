# Scanners

## What it does

A scanner finds problems (CVEs, lint, missing tests, docs gaps, secrets) and files issues. It is a directory, `.ard/scanners/<name>/`, holding either an executable `scan` that prints findings as JSON lines or a `prompt.txt` for an LLM scanner. The controller does all dedupe, grouping, filing and closing, so both kinds share one pipeline and no scanner holds a GitHub token.

## Inputs and outputs

- **Output:** one JSON object per line with a fingerprint, a title, a severity and optionally a group, files and a body. The schema is strict; a line that does not fit is an invalid line.
- Scanner text is untrusted. The controller neutralises titles and bodies before filing, and scans every finding for secrets before anything is filed. That check cannot be turned off.
- A finding with the same fingerprint as an open issue is not filed twice.

## Labels

- `ard:scanner:<name>` marks the issue's owning scanner, used for dedupe and backpressure.
- `ard:pending` sends a filed issue to triage. The `route` override can instead file with the scanner label only, or with `ard:needs-human`.

## Starter roles

`architecture` (an LLM scanner), `cve`, `docs`, `error-codes`, `lint`, `lts`, `missing-tests`, `trufflehog`, `trufflehog-history`.

## The lts scanner

`lts` flags components at or near end of life and outdated direct dependencies. It is a `sh` script with `jq` programs (and `yq` for some manifests); it needs no build step and never runs project code.

- **End of life:** one request per referenced product to the endoflife.date v1 API. It reads the `toolchain` line (else the `go` directive) of `go.mod`, `engines.node` and a few npm packages in `package.json`, Dockerfile `FROM` lines (`Dockerfile`, `Dockerfile.*`, `*.Dockerfile`, `Containerfile`) and the image entries in the `values.yaml` beside each `Chart.yaml`. `products.json` in the role directory maps Docker image names and npm packages to endoflife.date products; names not in it are skipped with a log line.
- **End-of-life findings:** one per product and release cycle, listing every file that references it. The fingerprint is `eol:<product>:<cycle>` (for example `eol:nodejs:18`) and the group is the product. Severity is `high` at or past end of life, `medium` within 90 days and `low` within 180 days; later than that there is no finding. A component referenced only by a minimum version (a `go` directive, `engines.node`, an npm range) is capped at `medium`.
- **Outdated dependencies:** Go (`go.mod`), JavaScript/TypeScript/Node.js (`package.json`; npm, pnpm and yarn classic, yarn berry and bun are skipped), Python (`requirements*.txt`, `pyproject.toml`, `Pipfile`), Ruby (`Gemfile.lock`; a Gemfile without a lock file is skipped), Java/Kotlin (`pom.xml`, the Gradle version catalog, literal coordinates in `build.gradle` and `build.gradle.kts`), Rust (`Cargo.toml`), PHP (`composer.json`) and .NET (`*.csproj`, `*.fsproj`, `*.vbproj`, `Directory.Packages.props`). Only direct dependencies are checked. Python without a lock file or `==` pin, and PHP without a `composer.lock`, compare against the declared range's lower bound or the constraint rather than a locked version.
- **Outdated findings:** one per outdated dependency per manifest directory, with a fingerprint like `outdated:<ecosystem>:<dir>:<name>`. Go findings are always `low`. For every other language the severity is `medium` when the latest release is a new major (for Rust 0.x, a new minor) and `low` otherwise. It is never `high`.
- **Fails closed:** a registry or API failure (a 404 included), an unparsable manifest, a private registry or alternate package index fails the scan with no findings, so nothing is autoclosed on partial results. A required tool that is missing (`go`, `npm`, `pnpm` or `yarn`, `composer` with `php`, `yq`) also fails the scan, but only when a matching manifest exists.
- **Network:** endoflife.date, `proxy.golang.org`, `sum.golang.org`, `registry.npmjs.org`, `rubygems.org`, `pypi.org`, `repo1.maven.org` (Maven Central only), `index.crates.io`, `repo.packagist.org` and `api.nuget.org`. No credentials are sent. The executor must be able to reach these hosts.
- **No project code runs:** nothing is installed or built, and no lifecycle scripts or plugins run. Manifests are read as data; a Gemfile is never evaluated.

## Checking a role image

If the scanner has a `Dockerfile`, run `make roles-build` (needs Docker) to build every role image under `internal/roles/` and `.ard/` and catch a Dockerfile that no longer builds before it merges. It is not part of `make test`.

## Config overrides

Set these under `overrides` for `scanners/<name>` (see [Configuration](../configuration.md)): `every`, `max_open`, `group_size`, `autoclose`, `route`, `timeout`. The global `intervals.scanners` and `global_max_open` apply to all scanners.
