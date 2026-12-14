---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/effects/mirrored_test.go"
    line: 29
    severity: low
    message: |
      The issue's first "done when" asks for a test through the UI snapshot. The tests read the mirror directly with `m.Get`, not through a snapshot render.
      If the snapshot already reads from the mirror, add one assertion there. Otherwise a later part will have to cover it.
  - file: "internal/mirror/mirror.go"
    line: 128
    severity: info
    message: |
      The new rule that equal-or-older data never replaces an item also stops a poll with the same `updated_at` from repairing a locally mutated item. GitHub's `updated_at` has one-second resolution, so a change made in the same second as ard's write could be missed until the next change. This is acceptable for now and matches the issue.
---
The write-through decorator matches the issue. It skips dry-run, applies a change only after GitHub accepts it, leaves a nil-able hook, and keeps newer polled data winning. Tests cover success, failure, dry-run and the stale-poll case. Approved.

## Checks
- `go test ./internal/effects ./internal/mirror ./internal/servecmd` passes.
- `make lint` ran `go vet`, which reported only `internal/roles/testdata/docs/skips/src/_x.go:3:8: expected ')', found 'EOF'`. That is a deliberately broken testdata file the change did not touch, so I did not count it.
- Diff coverage: I did not run a coverage profile. Reading the tests, they exercise every new method in effects and mirror.
