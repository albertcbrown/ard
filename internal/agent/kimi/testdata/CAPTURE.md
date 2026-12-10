# kimi fixtures

Hand-written, synthetic. The shape follows the print-mode JSON writer of
@moonshot-ai/kimi-code 2.9.1 (checked against the registry tarball, sha512 as
pinned in deploy/agent/Dockerfile). A real scrubbed capture follows; replace
these then.

| file | what it holds |
| --- | --- |
| synthetic_success.jsonl | version meta line, tool call, tool result, final assistant text |
| synthetic_error.jsonl | run that fails mid-way (use with a non-zero exit code) |
| synthetic_no_result.jsonl | no assistant text at the end |
| synthetic_malformed.jsonl | blank, malformed and truncated lines around a good result |
