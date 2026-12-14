---
role: engineer
status: done
attempt: 1
---
The job page now tails a running job's log live through `AgentLogSource`, switches to the committed redacted copy when the job ends, lists a new `prompt` file, and starts the log view with a collapsible prompt header. The proposal's job-page bullet names the `AgentLogSource` exception.

## Changes
- `internal/ui/jobpage.go`, `model.go`, `view.go`, `help.go`: live log view (follows the end; `G`/`end` follow, `v` raw, paging pauses), tick refresh while the job runs, drop of tail entries when it finishes, `prompt` file view, prompt header (`i` folds it), footer and help rows. `JobSource` gains `Prompt` and the `JobPrompt` type. Tail text only goes through `Clean`/`Trunc` into the view.
- `internal/ui/logtab.go`: `mergeTail`/`trim` moved onto a small `logHolder` shared by the Log tab and the job page (Log tab behaviour unchanged); `renderLogItems` factored out.
- `internal/keymap/keymap.go`: ScreenJob actions `raw_log` (v), `follow` (G, end), `toggle_prompt` (i).
- `internal/servecmd/jobinfo.go`: `prompt` file entry and `Prompt()`: role prompt read from the committed blob at the handle's `BaseSHA` (fallback to the clone refs with a note), user message rebuilt, input names. `claude.UserMessage` is a new exported wrapper; `agentlog.go` has a comment only.
- `docs/proposal.md`: job-page bullet amended.
- Tests and goldens: new `jobpage_log_test.go`, `TestJobInfoPrompt`, updated job-page, help and remap goldens.

## Testing
`go test ./...` passes. `make lint`: `go vet` is clean, but `gofmt -l .` flags `internal/roles/testdata/docs/skips/src/_x.go` (a deliberately unparsable fixture that is not part of this change). New tests: live tail, pause/follow/raw, switch on end (with and without committed copy), tail-leak check, prompt header collapse, prompt file, prompt errors, servecmd prompt (snapshot, fallback, missing blob, stage paths) and six new goldens.

## Open issues
- The toggle key defaults to `i`: `tab` is the global next-view key, `p` is pause, and `z`/`x` are used by existing remap tests.
- Which adapter a job used is not stored, so the user message is rebuilt with the claude adapter and always marked partly rebuilt (network, worker roles and the full input list are not recorded). No kimi wrapper was added for that reason.
- The "config snapshot" is taken to be the handle's `BaseSHA`; I did not verify it equals `config.Resolved.SHA`.
- The huge-prompt (>1 MiB) size note is not special-cased: `FileAt` with the cap decides, and an oversize blob would show as an error or as not found.
