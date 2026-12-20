---
role: engineer
status: done
attempt: 1
---
Adds an optional `exclude` list to executable scanner roles in `.ard/config.yaml`. When set it replaces the scanner's built-in skipped directories. The controller passes it to the script as `SCAN_EXCLUDE`, and the cve scanner uses it for `find`, osv-scanner and `merge.jq`.

## Changes
- internal/config: `Role.Exclude` (nil = unset, empty = exclude nothing), the `exclude` key, validation with the entry index (clean relative path, no `..`, absolute path, globs, backslash or control characters, at most 64 entries of 200 bytes), rendering, `resolved.golden`. An LLM scanner with `exclude` is a config error, because the LLM engine cannot apply it.
- internal/scanner/engine_exec.go: `SCAN_EXCLUDE` (newline separated) goes in `Command.Fixed`, only when the key is set. The name has no `ARD_` prefix because the executor env policy refuses those. It is added to the default AllowFixed in executor/local and to servecmd's Kubernetes policy.
- internal/roles/scanners/cve/{scan,merge.jq}: the list comes from `SCAN_EXCLUDE` or the six defaults. Entries with `/` are root-relative paths; bare names match at any depth. Nested git checkouts are always skipped. The inline summary and merge.jq take `--argjson excl`. The list in effect is logged on stderr.
- Docs: docs/proposal.md, docs/site/configuration.md, docs/site/roles/scanners.md.

## Testing
`go test ./...` passes (the one docscheck failure in that run came from a run that began before the docs edit; it passes now). `go vet` and `gofmt` are clean on the changed packages. I did not run golangci-lint or `make lint`. New tests: internal/config/exclude_test.go (unset, null, empty, custom, invalid entries by index, limits, LLM and non-scanner roles); the golden fixture; a scanner executor test for `SCAN_EXCLUDE` (unset, empty, list); env policy cases; cve script tests (custom list replaces defaults, unset unchanged, empty excludes nothing but nested checkouts, path vs name, findings follow the list) and a merge.jq `$excl` test.

## Open issues
- Only `cve` reads `SCAN_EXCLUDE`. `lts`, `lint`, `missing-tests` and `trufflehog` do not; the docs say so.
- Maintainer follow-up (agents may not touch .ard/): set `exclude: [.ard, .worktrees, .claude/worktrees, testdata, vendor, node_modules]` (plus extras) on `scanners/cve` and copy the updated script and merge.jq into `.ard/scanners/cve`.
- The name is `SCAN_EXCLUDE`, not the issue's example `ARD_SCAN_EXCLUDE`, because of the env policy.
- Bare names in the defaults, including `.ard` and `.worktrees`, now match at any depth as the issue specifies. Previously they matched only at the root.
- Other open PRs touch the cve scan script and docs/proposal.md, so conflicts are possible.
