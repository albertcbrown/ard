---
role: eng-review
status: done
attempt: 1
verdict: approve
findings:
  - file: "internal/config/discover.go"
    line: 298
    severity: low
    message: |
      Directories under .ard/agents whose names start with "." are silently ignored,
      while any other non-main directory is an error. The docs say "any other agents/<name>
      directory is an error". Harmless, but either document the exception or drop it.
  - file: "internal/committer/init.go"
    line: 225
    severity: info
    message: |
      The CheckInitPath doc comment now reads "files under\n// .ard/agents/main/, and files under"
      with a duplicated "and files under" phrase. Tidy the sentence.
---
The change wires the `agents/main` persona into the embed list, init path guard, config discovery and overrides, drift and the default protected paths, as the issue and plan ask. It has tests and docs. Approved with only minor notes.

## Checks
- Lint: `make lint` started (`go vet ./...`), but its output was cut off while tools downloaded, so I have no complete result. Not reported as clean.
- Tests: `go test` passes for `internal/config`, `roles`, `committer`, `starterdrift` and `initcmd`.
- Diff coverage: not measured. New functions `discoverPersona` and `applyPersonaOverride` are exercised by the new load tests (empty or missing prompt, scan, aid, Dockerfile, other directory, override key errors, no directory).
- Worker diff guard: it already rejects every path under `.ard/`, and a test case for `.ard/agents/main/*` was added.
