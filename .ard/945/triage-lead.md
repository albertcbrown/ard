---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
This adds a new operator-facing docs page for key actions and remapping, with a nav entry in mkdocs.yml and a check that keeps the page in step with the key map registry in internal/keymap. Only the engineer triage role exists here. It will plan the page, how the table is generated or checked, and the test.

## Routing
- triage:engineer: confirm each claim against internal/keymap and docs/proposal.md, and choose between generating the table and adding a test that compares the page with the registry.
- worker engineer: write the docs page, update mkdocs.yml, add links from related pages, and add the small doc-gen or consistency test.

## Open issues
- The `ard config keys` command is still a stub that points to #872 (internal/cli/cli_test.go). So under the issue's own rule, the new page must not document it yet. However, docs/site/configuration.md already describes the command as if it works. A maintainer may want that fixed here or in a separate issue.
- Open issue #952 also edits mkdocs.yml and reads internal/keymap/keymap.go. The two PRs could conflict in the nav section, but the conflict should be small.
