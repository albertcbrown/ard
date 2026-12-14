---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/servecmd/jobinfo.go"
    line: 307
    severity: low
    message: |
      The user-message rebuild uses only the Claude adapter's UserMessage, so for a kimi job the prompt view shows the Claude text.
      The result is marked "partly rebuilt" and UserMessageOK is always false, so it is not misleading enough to block. Consider choosing the adapter from the job and dropping the dead UserMessageOK field, or leave a comment saying why it stays.
  - file: "internal/ui/jobpage.go"
    line: 676
    severity: low
    message: |
      onJobAgentLog is covered at only about 53%. The branch where a finished job gets a LogRunning answer is tested. The branch for non-running states (withheld/expired from the source) is not.
      Add a case where the fake source returns LogWithheld with a note for a running job.
---
The change implements the live tail with switch-over at job end, the `prompt` file, the collapsible prompt header, the proposal amendment and goldens as the issue asks. The tail is shown only in the log view, and the tests check that it does not reach toasts or events. The two findings are minor and non-blocking.

## Checks
- Lint: `make lint` runs `go vet ./...`, which stops on `internal/roles/testdata/docs/skips/src/_x.go` (a parse error in a fixture the change did not touch). `gofmt -l` is clean on the changed packages, and `go build ./...` and `go vet` on the changed packages pass.
- Tests: `go test ./internal/ui ./internal/servecmd ./internal/keymap` pass.
- Diff coverage (`-coverprofile`): the new log and prompt paths in `ui/jobpage.go` are mostly executed. `jobLogBody`, `promptHeader` and `onJobAgentLog` have partial gaps, listed in the findings. `Prompt` and `promptPath` in `servecmd/jobinfo.go` are about 80% covered, including the fallback, snapshot, missing-blob and bad-role cases.
- The patch touches no `.ard/*.md` files, and the change adds no fetched files.
