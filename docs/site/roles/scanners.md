# Scanners

## What it does

A scanner finds problems (CVEs, lint, missing tests, docs gaps, secrets) and files issues. It is a directory, `.ard/scanners/<name>/`, holding either an executable `scan` that prints findings as JSON lines or a `prompt.txt` for an LLM scanner. The controller does all dedupe, grouping, filing and closing, so both kinds share one pipeline and no scanner holds a GitHub token.

## Inputs and outputs

- **Output:** one JSON object per line with a fingerprint, a title, a severity and optionally a group, files and a body. The schema is strict; a line that does not fit is an invalid line. See [Output format](#output-format).
- Scanner text is untrusted. The controller neutralises titles and bodies before filing, and scans every finding for secrets before anything is filed. That check cannot be turned off.
- A finding with the same fingerprint as an open issue is not filed twice.

## Output format

A scanner reports findings as JSON Lines: one JSON object per line, one finding per line. An executable `scan` writes them to stdout. An LLM scanner (`prompt.txt`) writes them to `$ARD_OUT/findings.jsonl`.

```json
{"fingerprint":"osv:GHSA-xxxx:go.mod:golang.org/x/net","title":"golang.org/x/net: GHSA-xxxx (high)","severity":"high","group":"go.mod","files":["go.mod"],"body":"markdown details"}
```

| Key | Required | Rules |
|---|---|---|
| `fingerprint` | yes | 1 to 512 bytes of valid UTF-8, no control characters. Keep it stable across runs: it is how findings are deduplicated and how an issue is matched for autoclose. The starter scanners use `<kind>:<id>:<where>`, for example `eol:nodejs:18` or `outdated:<ecosystem>:<dir>:<name>`. |
| `title` | yes | One line, at most 200 characters. |
| `severity` | yes | `critical`, `high`, `medium`, `low` or `info`. |
| `group` | no | At most 256 bytes. Findings with the same group are filed together in one issue (up to `group_size`). Empty means one issue per finding. |
| `files` | no | At most 1,000 repository-relative paths: clean, not absolute, no `..`. |
| `body` | no | Markdown, at most 64 KiB. |

**The schema is strict.** Each line has exactly these keys; blank lines are skipped. Any of these makes the line invalid, and **one invalid line fails the whole run**:

- an unknown key, a missing required key or a bad value;
- a duplicate fingerprint;
- a line over 1 MiB;
- output over 16 MiB in total;
- more than 10,000 findings.

A failed run files, closes and changes nothing, so a half-written or half-parsed run can never autoclose issues. The limits are the constants in `internal/scanner/finding.go`.

### Executable scanners

- **stdout is findings only.** Anything else there is an invalid line. Write progress and diagnostics to **stderr**, which becomes the job log.
- **Exit 0** means the run is complete. No lines on stdout means nothing was found. With `autoclose: true` (off by default; the starter scanners except `trufflehog-history` turn it on), open issues whose findings are gone are closed.
- **A non-zero exit or a timeout fails the run.** When a scanner can't finish (a tool is missing, an API errors, a manifest doesn't parse), exit non-zero instead of printing partial results, so nothing is closed for absence.

### LLM scanners

- `$ARD_OUT/findings.jsonl` must be a regular file (not a symlink) of at most 16 MiB. A missing file fails the run.
- The same schema applies, plus a fingerprint grammar: `rule:path[:symbol]`. `rule` is lowercase letters, digits and `-` (up to 64 characters). `path` is a clean repository-relative path that must exist and must also appear in `files`. `symbol` is optional: a letter or `_`, then letters, digits, `_`, `.`, `/` or `-` (up to 128 characters).
- An LLM scanner never closes an issue for absence, so `autoclose: true` on one is a config error.

### Untrusted text

Titles, bodies and paths come from repository content, so the controller treats them as data:

- Titles are neutralised before filing: control characters become one space, backticks become `'`, `<`, `>` and link brackets become lookalike characters, a word-initial `@` becomes `＠` so nobody is notified, HTML comment delimiters are escaped and the length is capped.
- In bodies, the controller defuses mentions and raw HTML outside code, but a scanner should wrap every path or identifier it interpolates in inline code itself (with backticks replaced by `'`).
- Every finding's title, fingerprint, group, files and body are scanned for secrets before anything is filed, in dry-run too. That check cannot be turned off.

The starter scanners under `.ard/scanners/` are working examples; `lts` and `error-codes` are short `sh` and `jq` scripts.

## Labels

- `ard:scanner:<name>` marks the issue's owning scanner, used for dedupe and backpressure.
- `ard:pending` sends a filed issue to triage. The `route` override can instead file with the scanner label only, or with `ard:needs-human`.

## Starter roles

`architecture` (an LLM scanner), `cve`, `docs`, `error-codes`, `lint`, `lts`, `missing-tests`, `trufflehog`, `trufflehog-history`. Each has a section below. The starter overrides come from `internal/roles/config.yaml`; a scanner you do not override uses the defaults.

## The lts scanner

`lts` flags components at or near end of life and outdated direct dependencies. It is a `sh` script with `jq` programs (and `yq` for some manifests); it needs no build step and never runs project code.

- **End of life:** one request per referenced product to the endoflife.date v1 API. It reads the `toolchain` line (else the `go` directive) of `go.mod`, `engines.node` and a few npm packages in `package.json`, Dockerfile `FROM` lines (`Dockerfile`, `Dockerfile.*`, `*.Dockerfile`, `Containerfile`) and the image entries in the `values.yaml` beside each `Chart.yaml`. `products.json` in the role directory maps Docker image names and npm packages to endoflife.date products; names not in it are skipped with a log line.
- **End-of-life findings:** one per product and release cycle, listing every file that references it. The fingerprint is `eol:<product>:<cycle>` (for example `eol:nodejs:18`) and the group is the product. Severity is `high` at or past end of life, `medium` within 90 days and `low` within 180 days; later than that there is no finding. A component referenced only by a minimum version (a `go` directive, `engines.node`, an npm range) is capped at `medium`.
- **Outdated dependencies:** Go (`go.mod`), JavaScript/TypeScript/Node.js (`package.json`; npm, pnpm and yarn classic, yarn berry and bun are skipped), Python (`requirements*.txt`, `pyproject.toml`, `Pipfile`), Ruby (`Gemfile.lock`; a Gemfile without a lock file is skipped), Java/Kotlin (`pom.xml`, the Gradle version catalog, literal coordinates in `build.gradle` and `build.gradle.kts`), Rust (`Cargo.toml`), PHP (`composer.json`) and .NET (`*.csproj`, `*.fsproj`, `*.vbproj`, `Directory.Packages.props`). Only direct dependencies are checked. Python without a lock file or `==` pin, and PHP without a `composer.lock`, compare against the declared range's lower bound or the constraint rather than a locked version.
- **Outdated findings:** one per outdated dependency per manifest directory, with a fingerprint like `outdated:<ecosystem>:<dir>:<name>`. Go findings are always `low`. For every other language the severity is `medium` when the latest release is a new major (for Rust 0.x, a new minor) and `low` otherwise. It is never `high`.
- **Fails closed:** a registry or API failure (a 404 included), an unparsable manifest, a private registry or alternate package index fails the scan with no findings, so nothing is autoclosed on partial results. A required tool that is missing (`go`, `npm`, `pnpm` or `yarn`, `composer` with `php`, `yq`) also fails the scan, but only when a matching manifest exists.
- **Network:** endoflife.date, `proxy.golang.org`, `sum.golang.org`, `registry.npmjs.org`, `rubygems.org`, `pypi.org`, `repo1.maven.org` (Maven Central only), `index.crates.io`, `repo.packagist.org` and `api.nuget.org`. No credentials are sent. The executor must be able to reach these hosts.
- **No project code runs:** nothing is installed or built, and no lifecycle scripts or plugins run. Manifests are read as data; a Gemfile is never evaluated.

## The cve scanner

`cve` runs osv-scanner over every lockfile and manifest it supports (npm, Python, Ruby, Java, Rust, Go and more) and govulncheck for Go reachability. Stdout is findings only. Stderr is the job log: one `cve: osv <path> (<ecosystem>, <n> packages)` line per source osv-scanner scanned, then `cve: excluded <n> finding(s) in testdata/vendor/node_modules manifests: <paths>` (or `cve: excluded 0 finding(s)`) for findings dropped from those directories. Use these lines to check what a local run saw.

### Running the integration tests locally

The integration tests write one known-vulnerable pinned package per ecosystem into temp dirs (never committed) and check that the scanner reports it, that the same fixtures under `testdata/`, `vendor/` and `node_modules/` produce no finding, and that both hold in the pinned cve image. They need osv-scanner, govulncheck, go, jq and network access; the Docker tests skip without Docker.

```sh
make cve-integration
# or: go test -tags integration ./internal/roles -run 'CVE|Integration' -count=1
```

They are not part of `make test`.

## The architecture scanner

`architecture` is an LLM scanner (`prompt.txt`). It reports clear contradictions of recorded decisions: ADRs, `ARCHITECTURE.md`, design docs named by `CLAUDE.md` or `AGENTS.md`, and the files in `$ARD_SIDECAR`. It files at most 10 findings a run, and none when none of these exist.

- **Starter overrides:** `model: claude-sonnet-5-5`, `every: 3d`, `max_open: 3`, `group_size: 1`, `timeout: 20m`, `max_budget_usd: 2` (a run costs at most $2).
- **Human-owned files:** none.

## The docs scanner

`docs` finds undocumented exported Go identifiers and packages without a package comment. It needs `go` on the host or in its image.

- **Starter overrides:** `every: 3d`, `max_open: 3`, `group_size: 10`, `autoclose: true`.
- **Human-owned files:** `exclude`, next to `scan`, lists package directories to skip.

## The error-codes scanner

`error-codes` finds duplicate, undocumented or unregistered error codes. It needs `jq` and coreutils. Without a human-owned `codes.json` next to `scan` it does nothing: it logs "not configured" and succeeds.

- **Starter overrides:** `every: 24h`, `group_size: 20`, `autoclose: true`. `max_open` is not set, so the default applies.
- **Human-owned files:** `codes.json`.

## The lint scanner

`lint` reports golangci-lint v2 findings for each `go.mod`, plus every `//nolint` directive, minus the findings listed in a human-owned `baseline`. It handles Go only.

- **A missing `baseline` fails the run.** Commit an empty file to mean no baseline. `scan --baseline > baseline` writes a baseline of all current findings; the comments in the scanner's `Dockerfile` give the Docker command.
- **Starter overrides:** `every: 24h`, `max_open: 20`, `group_size: 20`, `autoclose: true`.
- **Human-owned files:** `baseline` (required) and an optional `golangci.yml` next to `scan`.

## The missing-tests scanner

`missing-tests` finds exported Go functions that no test calls or runs. It runs the repository's own tests with coverage, so it is meant for the container, and it fails if the tests fail.

- **Starter overrides:** `every: 24h`, `max_open: 20`, `group_size: 10`, `autoclose: true`.
- **Human-owned files:** `ignore` (functions to skip) and `no-coverage` (skip running the tests and use the static rule only).

## The trufflehog scanners

`trufflehog` finds leaked credentials at `HEAD`. It does not verify them, so nothing is sent to providers; only the detector name, file, line and a hash of the secret leave the scan. `trufflehog-history` applies the same rules to the full git history of every ref, through a read-only bare clone at `$ARD_HISTORY`.

Both route findings to `needs-human`, so they are filed without `ard:pending` and no agent triages them. `trufflehog-history` has `autoclose: false` because history never goes away.

- **Starter overrides, `trufflehog`:** `every: 24h`, `max_open: 5`, `group_size: 1`, `autoclose: true`, `route: needs-human`, `timeout: 30m`.
- **Starter overrides, `trufflehog-history`:** `every: 7d`, `max_open: 5`, `group_size: 1`, `autoclose: false`, `route: needs-human`, `timeout: 60m`.
- **Human-owned files (both):** `exclude-paths` (path regexes to skip) and `allow` (fingerprints of the form `trufflehog:<16 hex>` to ignore).

## Writing a scanner

A scanner is a directory `.ard/scanners/<name>/`. Choose its kind first:

- **Executable** (`scan`): a deterministic tool, such as a linter, a dependency check or a grep. It's cheap, repeatable and can autoclose.
- **LLM** (`prompt.txt`): a judgement call, such as "code that contradicts the architecture docs". It costs money every run, never closes an issue for absence, and `every` defaults to at least 24h.

Role directories are protected paths, so adding one takes a pull request a human approves. Then configure it under `overrides` for `scanners/<name>`:

```yaml
overrides:
  scanners/todo-age:
    every: 24h          # how often it runs
    max_open: 5         # open issues it may have at once
    group_size: 10      # findings per issue when they share a group
    autoclose: true     # close issues whose findings are gone (executable only)
    route: pending      # pending (to triage), none, or needs-human
```

### An executable scanner

`scan` is any executable: a `sh` script, a compiled binary built by the role's `Dockerfile`, or a script in another language. It runs with:

- **the working directory** set to a read-only worktree of `origin/main` at the commit being scanned. Write temporary files only to a `mktemp -d` directory and remove it on exit;
- **its own files** found from its own path (`dir=$(cd -- "$(dirname -- "$0")" && pwd)`), not from the working directory;
- **no GitHub token**, and no model credential;
- **`SCAN_EXCLUDE`**, one path per line, only when `config.yaml` sets `exclude` for it.

The rules that keep autoclose safe:

1. **Print findings only at the end.** Collect them, then print them as the last action. Any failure before that exits non-zero with nothing on stdout.
2. **Fail rather than see less.** A missing tool, a failed API call, a file that doesn't parse: exit non-zero. A shorter list would close issues for problems that still exist.
3. **Keep fingerprints stable.** Build them from what identifies the problem (rule, file, symbol), never from line numbers, timestamps or message text that changes.
4. **Log to stderr.** Tool versions, files scanned and counts make a failed run easy to read in the job log.

A minimal example:

```sh
#!/bin/sh
# todo-age: TODO comments, one finding per file.
set -eu
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
# git grep exits 1 when nothing matches; any other non-zero status is a failure.
git grep -c 'TODO' -- '*.go' > "$tmp/hits" || [ $? -eq 1 ]
echo "todo-age: $(wc -l < "$tmp/hits") files with TODOs" >&2
while IFS=: read -r file n; do
  jq -cn --arg f "$file" --argjson n "$n" '{
    fingerprint: ("todo:" + $f), title: ($f + ": " + ($n|tostring) + " TODO comments"),
    severity: "info", group: "todo", files: [$f],
    body: ("`" + ($f|gsub("`";"\u0027")) + "` has " + ($n|tostring) + " TODO comments.")}'
done < "$tmp/hits"
```

A real scanner should check that its tools exist and fail otherwise. The starter `error-codes` and `lts` scanners are short, complete examples of the contract, and their header comments restate it.

**Docker.** With a `Dockerfile` in the directory, the scanner runs in that image, so pin its tools there. Without one it runs on the host with whatever is installed. See [Checking a role image](#checking-a-role-image).

**Test it locally** before committing: run `scan` from the repository root and pipe its stdout through `jq -c .` to check every line parses, then check the schema in [Output format](#output-format). Run it twice to check the fingerprints don't change.

### An LLM scanner

`prompt.txt` is the whole prompt. The agent gets a read-only worktree at the scanned commit, the sidecar and the model credential, and writes its findings to `$ARD_OUT/findings.jsonl`. Everything in the repository is untrusted input to it. In the prompt:

- say exactly what counts as a finding and what doesn't, with examples;
- cap the number of findings per run (the starter `architecture` scanner files at most 10);
- spell out the fingerprint grammar, `rule:path[:symbol]`, and that `path` must also be in `files`;
- say to write the file even when there are no findings: a missing file fails the run.

Cap its spend with `max_budget_usd`, and set `every` to how often a new answer is worth paying for.

## Checking a role image

If the scanner has a `Dockerfile`, run `make roles-build` (needs Docker) to build every role image under `internal/roles/` and `.ard/` and catch a Dockerfile that no longer builds before it merges. It is not part of `make test`.

## Config overrides

Set these under `overrides` for `scanners/<name>` (see [Configuration](../configuration.md#overrides)):

- **Every role:** `agent`, `model`, `timeout`, `sidecar`, `max_budget_usd`, `budget_usd_per_day`, `tokens_per_day`, `network`.
- **Scanners only:** `every`, `max_open`, `group_size`, `autoclose`, `route`, `exclude` (executable scanners only; replaces the scanner's default skipped directories, passed as `SCAN_EXCLUDE`; only `cve` reads it, the other starter scanners keep their own exclusions).

The global `intervals.scanners` and `global_max_open` apply to all scanners.
