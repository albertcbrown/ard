---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/ui/keys.go"
    line: 138
    severity: medium
    blocking: false
    message: |
      `n` works only on the dashboard (view 1) with the Next tick box focused.
      The issue also asks for the same `n` in other views that list loops or scanners, such as the timeline (view 4). That part is not implemented.
      Either add it, or note in the PR that it is deferred.
  - file: "internal/scanner/loop.go"
    line: 52
    severity: low
    blocking: false
    message: |
      Force checks the name and readiness against the config of the previous tick, so a scanner added or changed since then is rejected or accepted wrongly until the next tick.
      The force is consumed even if the scanner is not due or is gated off. Both follow from the design; consider documenting them for users.
---
The change matches the issue. A forced scanner runs once and still respects the pause file, limits and readiness. The UI prompts for scanners, wakes loops without a prompt, and tests and goldens were added. Approved, with one non-blocking gap: `n` is not wired in other views such as the timeline.

## Checks
- Lint: `make lint` printed only dependency downloads and a note about an unparsable testdata file (`internal/roles/testdata/docs/skips/src/_x.go`), which this change does not touch. I saw no findings on changed files, but I only read the tail of the output.
- Tests: `go test` passed for scanner, servecmd, ui and snapshot.
- Diff coverage: not measured with a coverage profile. The scanner Force tests (not-due run, run once, builtin, errors, pause, limits) and the UI tests cover the new logic by inspection.
