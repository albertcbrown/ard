---
role: engineer
status: done
attempt: 1
---
Plans a run-time exclusion list in the starter cve scan script (the ard state directory, the worktree directories and nested git checkouts). The list is applied to the go.mod discovery and to osv-scanner, with a stderr line per skipped directory, a fixture test and a docs update. The same fix is planned for the lint, lts and missing-tests scripts if each stays small. Size M to L, risk low to medium.

## Open issues
- The human-owned copies under .ard/scanners/ must be synced by a maintainer after merge.
- The worker must confirm that the pinned osv-scanner v2.7.1 accepts the x-exclude flag and how it resolves the path.
- The trufflehog scanners are left as follow-ups: their exclusions live in a human-owned exclude-paths file, and nested checkouts are not covered.
