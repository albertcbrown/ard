---
role: engineer
status: done
attempt: 1
---
Adds an operator page on the command center's issue detail and job pages, with a nav section and links from the overview page. Every claim was checked against internal/ui and internal/keymap.

## Changes
- docs/site/command-center/issue-and-job-pages.md (new): issue page panels, jobs table, Related panel and back navigation, actions and toasts, job page files, missing-file notes, live log keys, and a short scanner run log section.
- mkdocs.yml: "The command center" becomes a section holding the overview and the new page, like Operations.
- docs/site/command-center.md: links to the new page; "related issues" now says the Related panel.

## Testing
mkdocs is not installed here, so `mkdocs build --strict` was not run. Links and anchors were checked by hand. Quoted strings and keys were checked against the code and the keymap defaults. No Go files changed.

## Open issues
- The audit is wrong about two job-page messages. `withheld: not redacted` and `log expired (7-day retention)` come from the scanner page's run log (internal/ui/scannerpage.go), not the job page. The page says so in a short scanner section. The job-page equivalent is `no redacted copy yet`.
- The audit lists `tab` nowhere, but the Related panel is focused with `left` and `right`, not `tab`. The page follows the code.
- mkdocs.yml may conflict with other open docs PRs that edit the nav.
