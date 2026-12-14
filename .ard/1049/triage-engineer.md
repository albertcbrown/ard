---
role: engineer
status: done
attempt: 1
---
Plans a build-tagged test and a `make roles-build` target that builds every role Dockerfile, plus per-scanner tracking of consecutive failed runs. Failures show in the scanner list, the scanner page and one dashboard warning, with `scanner.failing` and `scanner.recovered` log events. Size L, risk medium because the change sits on the scanner run path and the UI goldens.

## Open issues
- The work splits cleanly into A (build check, size S) and B (visibility, size L). The plan orders A first so it can land alone.
- A human must wire `make roles-build` into CI under the protected paths.
- Decision needed: the plan counts only runs with outcome error as failures, as the issue says. The existing streak notice in `internal/scanner/streak.go` also treats scan_failed and timeout as failures, and the plan leaves that behaviour alone.
- "Never succeeded on its current role files" is approximated as no recorded success so far, because role-file changes are not tracked today.
- Possible merge conflicts with open issue 1041 in `docs/proposal.md` and `internal/ui`.
