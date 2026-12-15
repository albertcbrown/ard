# Plan for #1068

## Implementation

### Steps
1. `internal/ui/related.go`, `blockerRow` (line ~144): replace the bare `fmt.Sscanf(b.Name[i:], "#%d", &r.Number)` with `if _, err := fmt.Sscanf(b.Name[i:], "#%d", &r.Number); err != nil { r.Number = 0 }`. This checks the error (satisfies errcheck) and keeps the current behaviour: a name that does not parse leaves Number at zero, and a numeric prefix such as `#12abc` still parses as 12. Add a one-line comment saying so. No signature changes.
2. `internal/ui/related_test.go`, `TestBlockerRow`: add table cases for names that do not parse (see Test plan).

### Network inputs
None.

### Test plan
Run `make lint test` (the repository's command; `go test ./internal/ui/` for a quick pass). Cases in `TestBlockerRow` (`internal/ui/related_test.go`):
- `Name: "#abc"` -> `RelatedRow{Kind: RelBlockedBy, Name: "#abc"}` (Number 0).
- `Name: "acme/lib#"` -> Repo "acme/lib", Number 0.
- `Name: "#12abc"` -> Number 12 (documents the kept lenient parse).
- Existing cases (`#741`, `acme/lib#4`, `nohash`) must still pass.
Confirm golangci-lint no longer reports errcheck for `internal/ui/related.go`.

### Risk
Low. Behaviour-preserving change in one UI helper; no protected paths, interfaces, migrations or concurrency involved.

### Size
S. Files: `internal/ui/related.go`, `internal/ui/related_test.go`.
