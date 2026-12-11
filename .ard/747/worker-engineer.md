---
role: engineer
status: done
attempt: 1
---
Turns the view-3 Log tab into a live timeline that merges controller events with the agent's parsed output, with follow, pause, a raw toggle and trimming. Agent jobs now follow the scanner-log rule: running jobs are read raw from a host-local tail file, finished jobs only from the committed redacted copy.

## Changes
- `internal/logtail` (new): the tail mechanism moved out of `internal/scanner`, which keeps thin wrappers. The tests moved with it.
- `internal/agentjob`: `Wait` keeps `<log>.tail` fresh (`TailEvery`, 2s) and removes it before returning, so worker, triage and reviewer jobs all get a tail and it is gone before close-out.
- `internal/agent/display.go`, `claude/display.go`, `kimi/display.go`: the `agent.Displayer` interface and the two parsers (thinking, text, tool call, result, error, malformed line).
- `internal/ui/logtab.go`: `AgentLogSource`, merge by time, wrapping, follow and pause, raw toggle, caps of 2000 lines and 256 KiB, and an "earlier output trimmed" notice. Finished jobs drop raw content. Also `model.go`, `keys.go`, `masterdetail.go` and `view.go`: wiring, footer and help text.
- `internal/servecmd/agentlog.go`: the source. It reads only `<log>.tail` while running and only the committed log once finished; wired in `ui.go` and `serve.go`.
- `docs/proposal.md`: Log tab description and the running-raw / finished-filtered rule for agent jobs.

## Testing
`go vet ./...` and `go test ./...` pass. `gofmt -l .` fails only on `internal/roles/testdata/docs/skips/src/_x.go`, which this change does not touch. New tests: both parsers against the claude and kimi fixtures, the tail file's lifecycle in `Wait`, merge order, follow and pause, raw toggle, trim, wrap, finished-drops-raw, withheld, expired and error states, and a servecmd test that makes the raw log unreadable (mode 000) and checks it is never opened. New goldens `view3-log-120x40` and `view3-log-160x45`; the three help goldens changed for the new help line.

## Open issues
- Key choice: `j/k` still move the issue list, so on the Log tab scrolling uses up/down, pgup/pgdn and ctrl+u/d. `G` or `end` resume following, `v` toggles raw/parsed.
- The interface takes a job ID (the issue's latest job from the snapshot timeline) rather than an issue number, so no extra store query is needed.
- The adapter is picked by sniffing the stream format (kimi lines start with a role), because a job record has no adapter field.
- Stream-json has no timestamps. Running lines are stamped with the refresh in which they first appeared, and finished-job lines with the job's start time.
- At 120x40 the extra help line pushes the last blocking-reason row of the help screen off the bottom.
- "Earlier output trimmed" also shows when the 64 KiB tail window is near its cap on first load.
