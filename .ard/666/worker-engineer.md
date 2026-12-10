---
role: engineer
status: done
attempt: 1
---
Adds the shared command-center frame (title, health/clock/spend line, Ard/version brand), five switchable views (1-5, tab/shift+tab, default 3), r/ctrl+l redraw, full-screen help, a `Running used/max` heading, and fixed-size rendering that never overflows the terminal. The version is plumbed from the CLI through `ServeOpts` to `ui.New`.

## Changes
- internal/ui: model (view, version, sized), keys (view switching, redraw, help close), view (`fit`, frame, `runningHeading`, help), tests and goldens.
- internal/cli, internal/servecmd: `Version` in `ServeOpts`; `runWithUI` and `ui.New` take the version.
- docs/proposal.md: command-center description updated.

## Conflicts
- internal/servecmd/serve.go: main renamed the call to `runUI` (a test seam); kept that name and added this branch's `version` argument. The `runUI` fake in internal/servecmd/uiserve_test.go gained the matching `version` parameter.

## Testing
`go build ./...` and `go test ./internal/ui ./internal/cli ./internal/servecmd` all pass after the merge.

## Open issues
- `go vet`/gofmt on the whole repo trips on an untouched testdata file, internal/roles/testdata/docs/skips/src/_x.go.
- The reviewer's low finding (the `New` doc comment sitting above `viewNames` in internal/ui/model.go) is not fixed in this round.
