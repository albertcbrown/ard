---
role: engineer
status: done
attempt: 1
---
Makes a worker's `fetched:` list harder to get wrong: `sha256` is optional and the controller computes or verifies it from the landed file, and a malformed `fetched` entry gets one in-job retry with the error before the run fails.

## Changes
- `internal/closeout/rolefile.go`: `sha256` may be absent (a present but malformed value is still an error); `fetched` parse errors are marked, and `IsFetchedError` reports them.
- `internal/closeout/fetched.go` (new): `VerifyFetched` hashes each entry's `path` (confined with `os.Root`, regular files only, 512 MiB cap), fills an empty `sha256`, returns `ErrFetchedMismatch` or `ErrFetchedMissing`; it does not mutate its input.
- `internal/worker/run.go`: `round` verifies fetched files. A mismatch fails closed (`no_process`, no retry). A fetched parse error or missing landed file gets one retry step (`<job>r1`) on the same ref and extra inputs, with `fetched-error.md` (clipped error plus format reminder). The flag is per job, so it adds no attempt, cannot loop, and shares the job deadline and budget; a second failure ends as today.
- `internal/roles/workers/engineer/prompt.txt`: documents the entry format with an example, `verified_by` as `none` or a bare https URL, and `fetched-error.md`. Shortened some wording to stay under the 16 KiB prompt cap.
- `docs/proposal.md`: Fetched inputs, starter-worker and frontmatter sketch updated.
- Tests: `fetched_test.go`, `rolefile_test.go`, `fetched_round_test.go` (retry then success, both malformed, mismatch, matching), `network_prompts_test.go`.

## Testing
Ran `go test` for `./internal/closeout`, `./internal/worker` and `./internal/roles`: all pass. gofmt is clean on the changed files. Not run: the full `make lint test`. The roles test first failed on the prompt's 16 KiB cap; I shortened the prompt.

## Open issues
- A maintainer must copy the prompt change into the protected `.ard/workers/engineer/prompt.txt` after merge.
- The retry step does not re-run the diff guard on the failed step, since `round` fails before it.
