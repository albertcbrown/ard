# Plan for #493

## Implementation

### Steps
1. In `internal/effects/dryrun.go`, add a doc comment directly above `func (d *DryRun) CreateLabel(ctx context.Context, l github.Label) error` (line 155), starting with `CreateLabel`. Say it records the label creation in the ledger and does not create it on GitHub. Reason: fixes the first finding.
2. Same file, above `func (d *DryRun) CreatePR(...)` (line 175), a comment starting with `CreatePR`. Say it records the effect, allocates the next synthetic number, and returns an open PullRequest with a `dry-run://pull/N` URL. Reason: second finding.
3. Same file, above `func (d *DryRun) CreateReview(...)` (line 205), a comment starting with `CreateReview`. Say it records the review and its inline comments, and returns a synthetic review id. Reason: third finding.
4. Optional, same style: also comment the neighbouring undocumented methods (`RemoveLabel`, `UpdateLabel`, `CreateComment`, `UpdatePR`, `MarkReady`, `CreateIssue`, `UpdateIssue`, `UpdateIssueBody`, `PinIssue`, `AddLabels`, `UpdateBranch`, `DeleteBranch`, `DryRun`). Keep the change comment-only. Skip this if it grows past the three required.
5. Run `make fmt lint test`.

### Network inputs
None.

### Test plan
- No new tests: the change is comments only and behaviour is unchanged.
- Run `make lint test`, which includes the existing `internal/effects` tests.
- Check: `go doc ./internal/effects DryRun.CreateLabel`, `DryRun.CreatePR` and `DryRun.CreateReview` each show text starting with the method name.

### Risk
Low. Comment-only change in one file that is not a protected path. There are no interface, migration, security or concurrency effects.

### Size
S (about 10 changed lines, or about 40 with the optional step). File touched: `internal/effects/dryrun.go`.
