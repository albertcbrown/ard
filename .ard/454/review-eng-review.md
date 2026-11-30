---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/scanner/engines.go"
    line: 30
    severity: low
    message: |
      ErrExecutorUnsupported and the Unavailable executor_unsupported path are now unused by serve wiring.
      The comment says "none does today". Consider removing the dead path later, or keep it as a documented hook.
---
The change gives Output jobs an out emptyDir on Kubernetes (the agent mounts /out rw, /work stays read-only). It packs findings.jsonl in the post result and copies it into OutDir with no-follow, regular-file-only semantics, as the issue asks. Tests cover Prepare, pull and the pack. Approved.

## Checks
- Lint: `make lint` ran `go vet ./...` and gofmt. The only output I saw was a parse error in `internal/roles/testdata/docs/skips/src/_x.go`, a testdata file the change does not touch. Nothing was reported on changed files.
- Tests: `go test` passes for internal/executor/..., internal/jobpost and internal/servecmd.
- Diff coverage: not measured. By reading, the new Prepare branch, copyRegular, the findings pack and MakeOutDir are each exercised by a test.

## Previous findings
- internal/scanner/engines.go (dead ErrExecutorUnsupported path): still present, low and non-blocking, re-listed above.
