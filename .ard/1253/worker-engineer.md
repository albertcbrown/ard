---
role: engineer
status: done
attempt: 1
---
Keeps a live summary section in the pinned status issue body between ard-owned markers, so operators can see from GitHub whether ard is running, paused or stuck. A new `summary` loop rewrites only that section, only when it changed, at most every 5 minutes, through the effect layer.

## Changes
- `internal/statussummary` (new): `Render` builds the section from a facts struct (running line with start, refreshed and checkpoint times, the 15-minute stale rule, version and revision, pause state and source, loop table, failing scanners by name and streak, job slots and stages, issues and PRs closed in 24 hours); `Splice` replaces only the marked text or appends. Names come from fixed vocabularies or a name pattern; there is no host field and no agent or issue text.
- `internal/servecmd/statussummary.go` (new): the `summary` loop (1-minute tick, `Claims() == false`, no new config key). It skips an unknown or synthetic status issue, compares the section without its refreshed time, rate-limits writes to 5 minutes, searches closed items only when about to write, and re-reads the body under the per-issue body lock before splicing. A failed write is retried on the next tick.
- `internal/servecmd/serve.go`, `internal/cli/cmd_serve.go`: register `summary` and add it to the known loop names; `loops_test.go` and `rebuild_test.go` updated for the extra loop.
- `docs/proposal.md` (Observability) and `docs/site/operations.md` (The status issue): describe the section, the stale rule, the rate limit and dry-run, with an example.

## Testing
`go vet`, `gofmt` and the full `make test` ran. The first run failed `TestNoLabelLiteralsElsewhere` because the pause source string spelled an `ard:` label. I renamed it to `pause label` and reran the labels, statussummary and servecmd packages, which pass. The last full `make lint test` run was before that rename.
Added render, splice and broken-marker tests, plus loop tests against the GitHub fake: create, update keeping hand edits, no-op when unchanged, rate limit, dry-run ledger entry with the body unchanged, closed counts, unknown issue, write-failure retry, and the facts mapping.

## Open issues
- The pause source "low disk" is derived from slot-wait reasons in the snapshot, and budget and usage limit from the idle reason, so those show only while work is waiting.
- Staleness is shown as a refreshed time plus a written rule, since a dead controller cannot edit the body.
- `summary` is opt-in via `--loops` like `digest`; it is not always-on.
