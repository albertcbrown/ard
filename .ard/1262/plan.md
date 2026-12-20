# Plan for #1262

## Implementation

### Steps

Docs only. Check every fact against the named source; change no role, default or code.

1. `docs/site/roles/scanners.md`: replace the "Starter roles" list with a short section per scanner after "## The lts scanner" (keep lts and cve sections as they are; add a one-paragraph note to cve only if its starter overrides are missing). Each new section gives what it finds, what it needs, starter overrides and human-owned files. Sources are the script headers in `internal/roles/scanners/<name>/` and the `overrides:` block in `internal/roles/config.yaml:48-60`.
   - `architecture`: LLM scanner (`prompt.txt`). It reports clear contradictions of recorded decisions (ADRs, ARCHITECTURE.md, design docs named by CLAUDE.md/AGENTS.md, and `$ARD_SIDECAR`), at most 10 per run, and nothing when none of these exist. Starter: model claude-sonnet-5-5, every 3d, max_open 3, group_size 1, timeout 20m, `max_budget_usd: 2`.
   - `docs`: undocumented exported Go identifiers and missing package comments. Needs `go`. Human-owned `exclude` file (package dirs to skip). Starter: every 3d, max_open 3, group_size 10, autoclose.
   - `error-codes`: duplicate, undocumented or unregistered error codes. Does nothing (logs "not configured", succeeds) without a human-owned `codes.json` next to `scan`. Needs `jq` and coreutils. Starter: every 24h, group_size 20, autoclose (no max_open set, so the default applies).
   - `lint`: golangci-lint v2 findings per go.mod plus `//nolint` directives, minus a human-owned `baseline`. A missing `baseline` fails the run; commit an empty file for none. `scan --baseline > baseline` generates one (see the `lint/Dockerfile` comments for the docker command). Optional `golangci.yml` next to `scan`. Go only. Starter: every 24h, max_open 20, group_size 20, autoclose.
   - `missing-tests`: exported Go functions no test calls or runs. It runs the repository's own tests with coverage, so it is meant for the container only, and fails if tests fail. Human-owned `ignore` and `no-coverage` (skip running tests, static rule only). Starter: every 24h, max_open 20, group_size 10, autoclose.
   - `trufflehog`: leaked credentials at HEAD, with no verification (nothing is sent to providers); only detector name, file, line and a secret hash leave the scan. Human-owned `exclude-paths` (regexes) and `allow` (`trufflehog:<16 hex>` fingerprints). `route: needs-human`, so no agent triages them. Starter: every 24h, max_open 5, group_size 1, autoclose, timeout 30m.
   - `trufflehog-history`: same rules over the full git history of every ref (read-only bare clone via `$ARD_HISTORY`), same files and fingerprints. `autoclose: false` because history never goes away; `route: needs-human`; every 7d, timeout 60m.
2. `docs/site/roles/scanners.md` "## Config overrides": list per `internal/config/load.go:76-97`. Common keys: `agent`, `model`, `timeout`, `sidecar`, `max_budget_usd`, `budget_usd_per_day`, `tokens_per_day`, `network`. Scanner-only keys: `every`, `max_open`, `group_size`, `autoclose`, `route`. Link to `../configuration.md#overrides` (confirm the anchor exists in `docs/site/configuration.md`; otherwise link the page).
3. `docs/site/roles/reviewers.md` "## Config overrides": add the common keys as above plus `when` (reviewers only, `load.go:85`): `when.paths` (globs of changed files) and `when.triage` (triage roles the issue had). Read `internal/config` for the exact semantics (any-match vs all) before writing it. Remove the sentence's implication that only `model`, `timeout` and `sidecar` exist.
4. `docs/site/roles/reviewers.md` "## Starter roles": one line per reviewer. `license-review` runs only when a dependency manifest or lockfile changes (`go.mod`, `go.sum`, `package.json`, `package-lock.json`, `npm-shrinkwrap.json`). `product-manager-review` runs only when the issue had product-manager triage (`when.triage`), and the starter comment shows how to add `paths`. Also add a "### license-review allowlist" paragraph: `allowlist.txt` in the role directory (`internal/roles/reviewers/license-review/allowlist.txt`) holds one SPDX id per line, `#` comments allowed, `WITH` expressions verbatim, no per-package exceptions. It is protected, owners edit it, and a sidecar's `licenses/allowlist.txt` replaces it.
5. `docs/site/command-center/issue-and-job-pages.md`: add a "## Scanner page" section before "## Failing scanners" (line 89). It covers how to open it (`enter` on a scanner row in the dashboard's Next tick box), what it shows (the scanner's facts and its run log), `n` to run it now (asks `Run scanner <name> now? [y/N]`, then forces it on the next tick; `internal/keymap/keymap.go:104`), and log-view keys (`s`, `g`/`G`, up/down; `keymap.go:121-125`). Read `internal/ui/scannerpage.go` for the actual fields. Link to the "Failing scanners" and "Scanner run logs" sections and trim the duplicate pointer on line 95 to a cross-reference. Only touch the scanner-related sections, because #1261, #1254 and #1226 edit nearby command-center pages.
6. Run `make docs-check` and fix any broken links or mkdocs warnings.

### Network inputs

None.

### Test plan

- `make docs-check` (`mkdocs build --strict` plus `go test ./internal/docscheck/...`) passes. Needs mkdocs installed; if absent, run `go test ./internal/docscheck/...` and note it. File: all edited pages.
- Manual cross-check, case by case: each of the nine starter scanners and four starter reviewers appears on its roles page; the override lists equal `commonOverrideKeys` and `kindOverrideKeys` in `internal/config/load.go`; starter override values equal `internal/roles/config.yaml`.
- Edge cases: internal anchors and relative links resolve under `--strict`. The `n` key description matches `keymap.go`.
- No Go code changes, so no new unit tests.

### Risk

Low. Documentation only, with no protected paths (`.ard/config.yaml`, `internal/roles/`) edited and no interfaces, migrations or concurrency touched. The main risk is factual drift and merge conflicts with other docs issues (#1261, #1226, #1254, #1266) on `command-center*.md`; keep edits to the scanner sections.

### Size

M (about 150 to 250 changed lines). Files: `docs/site/roles/scanners.md`, `docs/site/roles/reviewers.md`, `docs/site/command-center/issue-and-job-pages.md`.
