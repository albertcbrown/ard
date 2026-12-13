---
role: engineer
status: done
attempt: 1
---
Adds outdated direct JavaScript/TypeScript dependency checks (npm, pnpm, yarn classic) to the lts scanner, next to the existing Go and Ruby checks. This round merges main, which added the Ruby check, into the branch.

## Changes
- scanners/lts: `npm.jq`, `npmlock.jq`, and the scan step for npm/pnpm/yarn (now step 7; the gem step from main is step 8). The Dockerfile pins Node.js, pnpm and yarn classic by checksum.
- Test fixtures (`testdata/lts/npm/`), `CAPTURE.md` and `regen.sh` cover both the JS and the rubygems fixtures.
- Tests in `lts_test.go` and `roles_test.go`: both the JS and the Ruby tests.
- `docs/proposal.md`: the lts paragraph and table row cover both languages.

## Testing
Ran `go test ./internal/roles/ ./internal/initcmd/` after the merge; both pass. `sh -n` passes on `scan` and `regen.sh`.

## Conflicts
- docs/proposal.md: kept the JS text and added the Ruby paragraph after it; the table row names both.
- internal/initcmd/initcmd_test.go, internal/roles/roles_test.go: the embedded file lists and `Extra` list hold the union, sorted.
- internal/roles/lts_test.go: kept both sets of tests (JS and Ruby).
- scanners/lts/Dockerfile, scan: kept both comment blocks, merged the network line, and renumbered the gem step to 8.
- testdata/lts/CAPTURE.md, regen.sh: kept both sections; the rubygems capture runs before the JS one, which changes HOME.

## Open issues
- The yarn and pnpm checksums remain a human check (no publisher checksum file). `regen.sh` was not run here.
