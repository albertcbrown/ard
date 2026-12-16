---
role: lint
status: done
attempt: 1
---
# lint: findings in unused:internal/agent/claude

Issue #1148, filed by the `lint` scanner from `8a78f8859c89fd5d89f3a44b6b27042d5fa01f05`.

## Findings

<!-- ard:findings -->
- [ ] unused: func countEvents is unused (internal/agent/claude/real_test.go) <!-- ard:fp=lint:unused:internal/agent/claude/real_test.go:func%20countEvents%20is%20unused sev=low -->
- [ ] unused: func currentScrubEnv is unused (internal/agent/claude/scrub_test.go) <!-- ard:fp=lint:unused:internal/agent/claude/scrub_test.go:func%20currentScrubEnv%20is%20unused sev=low -->
<!-- /ard:findings -->

## Details

<details><summary>unused: func countEvents is unused (internal/agent/claude/real_test.go)</summary>

Linter: `unused`   Rule: `unused`
File: `internal/agent/claude/real_test.go`
Lines: 162
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
func countEvents is unused
```

Source, line 162 (untrusted):
```text
func countEvents(raw []byte, typ, subtype string) int {
```

Files: `internal/agent/claude/real_test.go`

</details>

<details><summary>unused: func currentScrubEnv is unused (internal/agent/claude/scrub_test.go)</summary>

Linter: `unused`   Rule: `unused`
File: `internal/agent/claude/scrub_test.go`
Lines: 161
Reported by: golangci-lint 2.15.0

Message (untrusted text from the linted code):
```text
func currentScrubEnv is unused
```

Source, line 161 (untrusted):
```text
func currentScrubEnv(work, home, configDir, prompt string, secrets ...string) scrubEnv {
```

Files: `internal/agent/claude/scrub_test.go`

</details>

