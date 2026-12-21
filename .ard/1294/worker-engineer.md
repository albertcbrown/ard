---
role: engineer
status: done
attempt: 1
---
Adds a table-driven unit test that runs `keepStyledMatching`, the log filter helper no test reached. There are no production code changes.

## Changes
- `internal/ui/logfilter_test.go`: new `TestKeepStyledMatching` with six cases. They cover a styled line matched on its visible text and kept with its escape codes, a regex on escape codes matching nothing, no match, all match, empty input, and seqs staying aligned for non-adjacent matches. Empty results are checked to be non-nil. The test uses `regexp.MustCompile` because one case needs a case-sensitive pattern.

## Testing
- `go test ./internal/ui/ -run KeepStyledMatching -cover`: passes.
- `gofmt -l internal/ui`: reports nothing.
- I did not run `make lint test` or re-measure coverage with `-coverpkg`.

## Open issues
- The branch already held this implementation from an earlier run, so this run changed no files.
