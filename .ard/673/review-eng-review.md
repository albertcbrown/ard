---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/keys.go"
    line: 76
    severity: medium
    blocking: false
    message: |
      On view 4 `j`/`k` now move `tlSel`, but `a` and `o` (keys.go:105, 123) still act on `m.selected`, the view 3 selection that view 4 never shows.
      The footer says "j/k select  o open  a approve", so a user will expect those keys to act on the highlighted Not-workable item. Instead they act on a hidden issue. `a` is guarded by a default-No confirm, which limits the harm.
      Either make `a`/`o` use the highlighted item's issue number on view 4, or note the limitation in the PR. plan.md step 7 said to leave `a`/`o` unchanged, so this is a follow-up and does not block.
  - file: "internal/ui/timeline_test.go"
    line: 913
    severity: low
    blocking: false
    message: |
      The breakpoint assertion is lax. The condition `!Contains(out, want) && !Contains(out, TrimSuffix(want, "\n"))` accepts "Jobs" anywhere, so widths 100 and 139 do not prove the stack layout.
      The explicit 139 and 100 negative checks below it do cover the boundaries. Tighten the stack check, for example to a line that is exactly "Jobs".
---
The Timeline view matches plan.md's steps and test plan, and the tests pass with 93% coverage of `internal/ui`. Approved, with one non-blocking note: `a` and `o` on view 4 act on a hidden selection.

## Checks
- Lint: `make lint` failed on `internal/roles/testdata/docs/skips/src/_x.go` (parse error). That file is outside this change and the failure is not on added lines. `go vet ./internal/ui` and `gofmt -l internal/ui` were clean.
- Tests and coverage: `go test ./internal/ui -cover` passed, 93.1% of statements. The new tests cover the goldens, breakpoints, ASCII fallback, keys, status marks and edge cases.
- Fetched files: none in this change.
