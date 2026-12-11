# kimi fixtures

## Real capture

`real_2.10.0_toolcall.jsonl` is one real headless run of the Kimi Code CLI
2.10.0 (`kimi --version`), recorded on macOS on 2026-12-10 (#620). It is the
argv `Adapter.Command` builds, run in an empty temp dir:

```bash
kimi -p "Create hello.txt containing hi, then reply done." --output-format stream-json
```

`KIMI_CODE_HOME` was left unset so the CLI used its own signed-in OAuth login;
no API key was passed. The run exited 0 and wrote nothing to stderr. The raw
output was kept in a temp dir outside the repo and deleted after scrubbing.

The capture confirms the shape the parser reads: a `system.version` meta line,
an assistant message with `tool_calls`, a `role: tool` result, the final
assistant text, and a `session.resume_hint` meta line. There is no usage,
cost or turn event.

Scrub steps: the session id (a UUID, in `session_id`, `command` and `content`)
became `session_scrubbed-0001`; the tool-call id became `tool_scrubbed0001`.
The run held no paths, hostnames, emails, keys or tokens. The file was then
grepped for home paths, `@`, `sk-`, `Bearer`, `token`, UUIDs and long
hex/base64 runs; `TestRealCapturesScrubbed` repeats that check on every
`real_*.jsonl`.

The capture is from 2.10.0, one minor version ahead of the 2.9.1 the agent
image pins (`TestedVersion`). An earlier capture from 2.7.2 had the same
shape, differing only in the version string. When the image pin moves,
re-record with the pinned version so the capture matches the image, and name
the file for that version.

## Synthetic fixtures

Hand-written. The shape follows the print-mode JSON writer of
@moonshot-ai/kimi-code 2.9.1 (checked against the registry tarball, sha512 as
pinned in deploy/agent/Dockerfile) and matches the real capture above. They
cover cases a single real run does not.

| file | what it holds |
| --- | --- |
| synthetic_success.jsonl | version meta line, tool call, tool result, final assistant text |
| synthetic_error.jsonl | run that fails mid-way (use with a non-zero exit code) |
| synthetic_no_result.jsonl | no assistant text at the end |
| synthetic_malformed.jsonl | blank, malformed and truncated lines around a good result |
