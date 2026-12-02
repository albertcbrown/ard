# Plan for #617

## Implementation

### Steps
1. In `internal/github/fake/fake_test.go` (package `fake_test`, existing imports already cover context, errors, testing, github, fake), add new `TestPRFilesSetAndList`. It seeds a PR with `f.SeedPR(github.PullRequest{Title: "pr"})`, then checks `f.ListPRFiles(ctx, n)` is empty before any `SetPRFiles`. Reason: exercises the default path of `Fake.ListPRFiles` (`fake.go:688`).
2. In the same test, call `f.SetPRFiles(n, files)` with two `github.PRFile` values (one with `PreviousPath` and `Status: "renamed"`, one with `Additions`/`Deletions`). Assert `ListPRFiles` returns equal contents (`reflect.DeepEqual` or field loop; add the import if used). Reason: covers `Fake.SetPRFiles` (`fake.go:187`).
3. Add `TestPRFilesAreCopied`: mutate the caller's slice after `SetPRFiles`, and mutate the slice returned by `ListPRFiles`; a second `ListPRFiles` must still return the original. Reason: both methods copy with `append([]github.PRFile(nil), ...)`.
4. Add `TestListPRFilesErrors`: `ListPRFiles(ctx, 999)` and `ListPRFiles` on an issue seeded with `SeedIssue` both satisfy `errors.Is(err, github.ErrNotFound)`. Then `f.FailNext("ListPRFiles", &github.HTTPError{Status: 502})` returns that error via `errors.As` once, and the next call succeeds.
5. Add a case that `SetPRFiles(999, nil)` panics (`state.must`), using the recover pattern from `TestTransferIssuePanicsOnPR`.
6. Only test code changes; no edits to `fake.go`.

### Network inputs
None.

### Test plan
- Cases: empty default (PR with no files → empty list, nil error); set then list (two files, equal fields); copy isolation (input and output mutation); not found (unknown number, issue that isn't a PR); injected failure fires once (`FailNext("ListPRFiles")`); `SetPRFiles` on an unknown number panics.
- File: `internal/github/fake/fake_test.go`.
- Commands: `go test ./internal/github/fake/ -run 'PRFiles' -v`, then `make lint test`.
- Check coverage: `go test -coverprofile=/tmp/c.out ./internal/github/fake/ && go tool cover -func=/tmp/c.out | grep PRFiles` should show 100%.

### Risk
Low. Test-only change in a test fake; no protected paths, public interfaces, migrations, or security code. The tests run in-process with no concurrency.

### Size
S (about 70 changed lines, near the S/M boundary). Files: `internal/github/fake/fake_test.go`.
