# Plan for #1285

## Implementation

### Steps
1. In `internal/ui/ctllog.go`, `tailFile` (line 24): replace `defer f.Close()` with `defer func() { _ = f.Close() }()`. The file is opened read-only, so a Close error cannot lose data and there is no useful way to report it; the explicit discard satisfies errcheck without changing behaviour or the signature.

### Network inputs
None.

### Test plan
- No new test: behaviour is unchanged. Existing tests of `tailFile` in `internal/ui` must still pass.
- Run `make lint test`; the errcheck finding for `internal/ui/ctllog.go` must be gone and no new findings appear.

### Risk
Low. One line, no public interface, no protected path, no concurrency or security impact. Issue 1265 also touches `internal/ui` but not this function, so a merge conflict is unlikely.

### Size
S (1 changed line). Files: `internal/ui/ctllog.go`.
