---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/servecmd/related.go"
    line: 531
    severity: low
    message: |
      The blocked-by fallback parses names with `Sscanf("#%d")`, so a cross-repository blocker such as `acme/lib#77` fails to parse.
      That row gets Number 0 and no Repo, so `enter` on it does nothing instead of opening the browser. Parse the repo and number as `blockerRow` in internal/ui/related.go does, and add a test with a failed BlockedBy read and a cross-repo blocker.
  - file: "internal/servecmd/related.go"
    line: 510
    severity: low
    message: |
      `Related` makes four sequential GitHub reads, and the UI calls it with `context.Background()` (internal/ui/related.go:63). A stalled request leaves the panel on "loading…" with no way out.
      Use a context with a timeout, for example 15 s, in `loadDetailRelated`.
  - file: "internal/ui/related.go"
    line: 138
    severity: low
    message: |
      `blockerRow`, the snapshot fallback that shows blockers of open and closed issues when there is no source, has no test (0% coverage). `TestRelatedNilSourceShowsBlockers` does not reach it.
      Add a case with open and closed blockers, one of them cross-repo.
  - file: "internal/ui/detail.go"
    line: 22
    severity: info
    message: |
      `openDetail` replaces the whole back stack. That is right when a page opens from a list. If a future caller opens a detail while one is already showing, the stack would be lost.
---
The change matches plan.md and the issue: lazy TTL-cached reads, a back stack with A → B → A loops, `←`/`→` focus, and blockers kept on closed issues. Tests pass. The findings are minor, so this is approved.

## Checks
- Lint: `make lint` printed a parse error for `internal/roles/testdata/docs/skips/src/_x.go`. That file is test data the change did not touch. I could not tell whether lint failed on it or only warned, because the output was cut; no other issue was reported on the changed files.
- Tests with coverage: `go test` on github, snapshot, servecmd, ui and keymap with a coverage profile: all pass.
- Diff coverage gaps: `blockerRow` (0%), `WithRelated` (0%) and the failure branch of `Related` in servecmd (68%).
- Not run: checksum verification, because the change fetches no files.
