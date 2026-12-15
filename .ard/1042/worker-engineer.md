---
role: engineer
status: done
attempt: 1
---
Close-out now commits two files per agent log: the redacted, capped raw stream as `.jsonl`, and a readable `.log` rendered only from those clean bytes and scanned a second time. If either step flags or errors, both files are withheld with one reason. The branch already held this complete implementation from an earlier run (cut short by a controller restart), so this run changed nothing.

## Changes
- `internal/redact/path.go`: name check accepts `.jsonl`; new `CommitPaths` returns the `.log` path and its `.jsonl` sibling.
- `internal/closeout/prepare.go`: `prepareLog` returns both refs. Order: `red.Log` (redact, scan, cap) gives the `.jsonl`; `renderLog` builds a header plus the transcript render from the clean bytes; `red.Text` scans the rendered text and fails closed. Extra worker-step logs get the same treatment. The comment tail comes from the rendered `.log`.
- `internal/servecmd/jobinfo.go`, `agentlog.go`: path regex accepts `.jsonl`; `CommittedLog` prefers the `.jsonl` sibling, otherwise reads the `.log` (an old JSONL log parses as raw). No backfill.
- Docs: `docs/proposal.md` and the `docs/site` pages for the command center, operations and troubleshooting.
- Tests: new `internal/closeout/prepare_log_test.go`, plus path, viewer, reaper and existing close-out test adjustments.

## Testing
The earlier run reported `go test ./...` passing. This run tried to rebuild and rerun the affected packages, but dependency downloads timed out in the sandbox, so I did not re-verify. I did not run `make lint`.

## Open issues
- The header is built in close-out, not the renderer; the model comes from `Job.Usage.Models` and is omitted when unknown.
- No "stream-json carries no time" note exists in `docs/proposal.md`, so none was removed.
- Kube: `internal/executor/kube/logs.go` writes only `h.LogPath`, which close-out uses, so no code change.
- Part 3 will change the comment tail.
