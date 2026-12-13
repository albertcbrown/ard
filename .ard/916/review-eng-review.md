---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/executor/local/misc_test.go"
    line: 61
    severity: info
    message: |
      golangci-lint still reports an unchecked `os.Chmod` here, along with a few in proc_unix.go and sidecar_test.go. None of them is in issue #916's list and the change did not touch these lines. They need no action in this PR.
---
Every errcheck finding listed in issue #916 is fixed. The fixes either check the error through a `mustOK` helper in tests or discard it explicitly with `_ =` and a comment in production code. Behaviour is unchanged, so this is approved.

## Checks
- Lint: `make lint` runs only `go vet ./...`. It fails on `internal/roles/testdata/docs/skips/src/_x.go`, a testdata file this change does not touch. I also ran `golangci-lint run ./internal/executor/local/...`. None of the 20 findings in the issue is reported any more. The 14 remaining findings are outside the issue's list and untouched by the change.
- Tests: `go test ./internal/executor/local/` passes.
- Diff coverage: skipped. The change only handles errors that were previously ignored. It adds a `Fatal` on `os.Open` failure in `TestTail` and a test helper.
