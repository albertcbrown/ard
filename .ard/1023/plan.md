# Plan for #1023

## Implementation

### Steps
1. `internal/labels/labelsync/cmd.go`, func `Print` (closure `line`, about line 106, and the two summary `fmt.Fprintf(w, ...)` calls at about lines 135 and 139): prefix each with `_, _ = ` so the discarded write error is explicit. This matches the existing convention (`internal/cli/run.go:34`, `internal/configcmd/config.go:48`). Do not change the `Print` signature: it is a console summary and its caller `run` has nothing useful to do on a failed stdout write.
2. Run `grep -n "fmt.Fprint" internal/labels/labelsync/cmd.go` and confirm no other unchecked call remains in the file.

### Network inputs
None.

### Test plan
- No new tests: behaviour is unchanged. Existing `Print` and `run` tests in `internal/labels/labelsync/` must still pass.
- Command: `make lint test`.
- Edge case: dry-run and normal summary output stay byte-identical.

### Risk
Low. No behaviour change, no protected paths, no public interface change.

### Size
S (about 3 changed lines). Files: `internal/labels/labelsync/cmd.go`.
