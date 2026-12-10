---
role: engineer
status: done
attempt: 1
---
Adds a job detail page to the `ard serve` command center: `enter` on a job in the issue detail shows the job's facts and its output files, and a read-only, scrollable file view. The log is shown only as the committed, redacted copy, or "no redacted copy yet".

## Changes
- `internal/servecmd/jobinfo.go`: `jobInfoSource` implements the new `ui.JobSource`. It reads facts from `state.Job` and `JobUsage`, and files as committed blobs from the controller's bare clone (`gitx` `ListTree` and `FileAt`, 1 MiB cap). It never reads a host log and never imports the redactor. `File` accepts only a regexp-validated `.ard/<n>/...` path that the job lists.
- `internal/servecmd/ui.go`, `serve.go`: `runWithUI` takes the source and passes it through `Model.WithJobs`.
- `internal/ui/jobpage.go` (new), `model.go`, `keys.go`, `view.go`: job page and file view, loaded through `tea.Cmd`s. Every string is passed through `Clean` or `Trunc`, and file lines are cleaned only when drawn. `esc` closes the file view, then the page, and leaves `detailJob` untouched. Footer and help text updated.
- `docs/proposal.md`: new command-center job page paragraph.
- Tests: `jobinfo_test.go`, `jobpage_test.go`, new `job-*.golden` frames, and the three help goldens regenerated for the new help line.

## Testing
`make lint test`: the only failure was the three help goldens, which changed because of the new help line. I regenerated them with `-update` and reran `go test ./ui ./servecmd`; both pass. `go vet` prints a parse note for `internal/roles/testdata/docs/skips/src/_x.go`, which is an existing testdata file, not part of this change.
Added tests: facts, files, planted-token redaction, path rejection, oversize file, nearest-log selection among attempts, UI untrusted text, enter/esc selection, scroll clamping, small terminals, and golden frames including the "no redacted copy yet" state.

## Open issues
- Which clone ref holds the newest committed logs: I search `refs/ard/merge/main`, `refs/ard/janitor/main` and `refs/ard/seed/main` in that order, and the first that has the file wins. Logs committed to a job branch and not yet on main show as "no redacted copy yet".
- A log is matched to a job by the timestamp in its file name: the nearest within 10 minutes of the job's `CreatedAt`, and an exact tie gives none. The executor stamps the log at prepare time, slightly after job creation.
- The file view truncates long lines to the width instead of wrapping them, so scrolling stays cheap on 1 MiB logs.
