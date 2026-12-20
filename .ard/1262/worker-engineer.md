---
role: engineer
status: done
attempt: 1
---
Documents every starter scanner and reviewer on the roles pages, completes their override lists against the config loader, documents license-review's allowlist, and adds a Scanner page section to the command center docs. No code, role or default changed.

## Changes
- `docs/site/roles/scanners.md`: a section for each of `architecture`, `docs`, `error-codes`, `lint`, `missing-tests` and the two trufflehog scanners (what they find, needs, starter overrides, human-owned files). The override list now has the common keys and the scanner-only keys, and links to the configuration page's overrides section.
- `docs/site/roles/reviewers.md`: a description of each starter reviewer, a license-review allowlist section, and the override list with the common keys and `when` (`paths` and `triage`, any-match semantics).
- `docs/site/command-center/issue-and-job-pages.md`: a "Scanner page" section (how to open it, what it shows, `n` run-now, log keys), placed before "Failing scanners".

## Testing
- `make docs-check` could not run: `mkdocs` is not installed here.
- `go test ./internal/docscheck/...` passes.
- Facts were checked by hand against `internal/roles/config.yaml`, the scanner script headers, `internal/config/load.go` and `types.go`, `internal/keymap/keymap.go` and `internal/ui/scannerpage.go`.

## Open issues
- `mkdocs build --strict` was not run, so internal links and anchors were checked by reading only. Please run `make docs-check` where mkdocs is available.
