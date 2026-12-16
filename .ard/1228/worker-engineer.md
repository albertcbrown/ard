---
role: engineer
status: done
attempt: 1
---
The starter scanners (cve, lint, lts, missing-tests) now skip `.ard/`, `.worktrees/`, `.claude/worktrees/` and nested git checkouts, with one stderr skip line per directory. The cve scanner also passes the list to osv-scanner as `--x-exclude`. This round adds the lint and lts tests that review asked for.

## Changes
- `internal/roles/scanners/{cve,lint,lts,missing-tests}/scan`: run-time exclusion list, pruned in every `find`. cve also passes it to osv-scanner.
- `internal/roles/cve_test.go`: exclusion tests (names with spaces, `.git` as file or directory, plain repo).
- `internal/roles/lint_scan_test.go`: new `TestLintScanSkipsExcludedDirs`. It puts a go.mod and a nolint-bearing .go file under `.ard/`, `.worktrees/`, `.claude/worktrees/` and a nested checkout. It checks that only the root module is linted, that the nolint find reports nothing from those directories, and that the skip lines appear.
- `internal/roles/lts_test.go`: new "excluded dirs" subtest in `TestLtsScanHermetic`. It checks that Dockerfiles in excluded directories produce no findings and that the skip lines are logged.
- `docs/proposal.md`: documents the exclusions.

## Testing
Ran `go test ./internal/roles -run 'TestLintScanSkipsExcludedDirs|TestLtsScanHermetic'`; both pass. The cve and missing-tests tests passed earlier. I did not run the full roles suite, which is slow here.

## Review findings
- lint/scan:112 (blocking): fixed. Added a lint test that covers both the go.mod find and the nolint `-name '*.go'` find.
- lts/scan:137 (blocking): fixed. Added an lts test for the exclusion and the skip line.
- cve/scan:112 (low, glob characters in directory names): not changed. `-path` patterns could match more than intended in rare cases, which only skips more. A follow-up can escape them.
- cve/scan:112 (info, `--x-exclude` form not checked against the real osv-scanner v2.7.1): not changed. It was not verified here; the tests use a shim.

## Open issues
- A maintainer must copy the new `scan` scripts into `.ard/scanners/`, which is human-owned.
- The trufflehog scanners are unchanged. The nested-checkout gap there is a follow-up.
