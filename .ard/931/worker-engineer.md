---
role: engineer
status: done
attempt: 1
---
Makes ignored error returns explicit in the local executor so golangci-lint's errcheck no longer reports them. Production behaviour is unchanged; tests now fail on errors they previously ignored.

## Changes
- internal/executor/local/proc_unix.go: best-effort `syscall.Kill`, `logf.Close` and `outf.Close` calls (Start error paths, post-Wait cleanup, stop) are discarded with `_ =`.
- internal/executor/local/misc_test.go: `os.Chmod` wrapped in `mustOK`.
- internal/executor/local/sidecar_test.go: `os.MkdirAll`, both `filepath.WalkDir` calls and `json.Unmarshal` now check their error and call `t.Fatal`.

## Testing
- `go test ./internal/executor/local/` passes; gofmt and go vet are clean.
- `golangci-lint run ./...` reports no errcheck findings in the package.

## Open issues
- golangci-lint still reports one `unused` finding (`gitRunner` in git.go:22). It is unrelated to this issue and was left as is.
