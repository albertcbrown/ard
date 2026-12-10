---
role: engineer
status: done
attempt: 1
---
Removes the TMPDIR override from the error-codes starter scanner's Dockerfile so it uses the executor's writable /tmp, and adds a no-Docker guard test next to the existing Docker integration regression test. Size S, risk low.

## Open issues
- No error-codes copy exists under .ard/scanners/ in this repo, so nothing protected needs changing. Users who copied the starter role earlier must update their copy by hand.
- The cve, docs, lint, lts, missing-tests and trufflehog Dockerfiles keep TMPDIR=/var/tmp because their tests assert it; the issue reports their Docker tests pass, so they are left alone.
- The integration test needs Docker and network (it downloads jq during the build).
