---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/model.go"
    line: 86
    severity: low
    message: |
      The doc comment of `New` ("New returns a Model...") now sits above `viewNames`, so `New` has none and `viewNames` has a wrong one.
      Move that comment down to the `New` func and keep the "viewNames are the names of views 1..5." comment above `viewNames`.
---
The change follows plan.md: the shared frame, view switcher, redraw keys, full-screen help, Running heading, version plumbing and docs are all done, and the tests cover them. Only a misplaced doc comment was found, so this is approved.

## Checks
- Lint: `make lint` runs `go vet ./...` and `gofmt -l .`. vet passed on the changed packages. gofmt reported only `internal/roles/testdata/docs/skips/src/_x.go`, an unchanged fixture that is not in this diff, so I ignored it.
- Tests with coverage: `go test ./internal/ui ./internal/cli ./internal/servecmd -cover` passed. Coverage was ui 89.2%, cli 95.6% and servecmd 82.4%. I did not compute a per-line diff profile.
- Plan test cases are present: goldens at several sizes with help and approve, a render-before-size test, a shrink test, a Running heading table, frame/brand/version tests, view and redraw key tests, help close, resize clear, and a CLI version test.
