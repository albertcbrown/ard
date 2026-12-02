# Plan for #535

## Implementation

### Steps
1. In `internal/github/fake/fake.go`, add a doc comment directly above `func (f *Fake) SearchIssues` (line ~544), starting with `SearchIssues`: it returns the issues in the fake's store that match the query and options, as the Reader interface in `internal/github/client.go` specifies, and records the call.
2. Same file, above `func (f *Fake) PinIssue` (line ~879): starts with `PinIssue`; pins issue n in the fake and records the call, mirroring the real client's GraphQL pinIssue.
3. Same file, above `func (f *Fake) RemoveLabel` (line ~913): starts with `RemoveLabel`; removes the label from issue n, succeeding when the label is absent, as the Writer interface specifies. Read each method body first so the comments describe the fake's actual behaviour.
4. Run `make fmt lint test`.

### Network inputs
None.

### Test plan
- No new tests; comments only. Run `make lint test` (existing tests must still pass).
- Failure case: a comment not starting with the method name would still be flagged by the docs scanner and by lint.

### Risk
Low. Comments only, no behaviour or interface change, no protected paths.

### Size
S. Files: `internal/github/fake/fake.go`.
