---
role: license-review
status: done
attempt: 1
verdict: approve
---
No dependency changes to review: the change edits only embedded role prompt files and Go tests, so it is approved.

## Checks
- Read diff.patch whole. It changes no go.mod, go.sum, package.json, package-lock.json or npm-shrinkwrap.json, or any other dependency manifest.
- Allowlist not needed; go-licenses and the fallback were not run.

## Dependencies
None.
