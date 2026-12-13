---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/config.go"
    line: 185
    severity: low
    message: |
      The new `configFooter` const was inserted between the `renderConfig` doc comment and the function.
      The comment "renderConfig is the full-screen, read-only config view..." now sits above the const and
      the function has none. Move the const above the doc comment.
  - file: "internal/ui/help.go"
    line: 55
    severity: info
    message: |
      The plan listed help_test.go for tests; the worker put them in config_test.go. This is fine, as the
      tests cover the plan's cases (handler vs help table, open/return, footer width, golden).
---
The change matches plan.md: `?` on the config screen opens a page-specific help, `esc` or `?` returns to config, only the working keys are listed, and the footer is in the bottom border. Tests and goldens cover it. Approved with one small comment-placement nit.

## Checks
- Tests: `go test ./internal/ui/` passes.
- Lint: `make lint` stopped at `go vet` with a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a file this change does not touch. It did not reach the changed files, so I treat it as a pre-existing failure.
- Diff coverage: not measured with a profile. The added handler branches (`?`, help-open `esc` and `?`, other keys inert), `renderHelp` for config, the footer and the fallback to a plain border are exercised by the new tests and goldens.
- I read the `docs/proposal.md` edit; it only changes the Keys sentence.
