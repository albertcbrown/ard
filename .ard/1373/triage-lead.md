---
role: lead
status: done
attempt: 1
next: [triage:engineer]
worker: engineer
---
Adds a per-issue diff budget derived from the triage plan's size (and an optional expected-file list), enforced by the controller after the existing diff guard: over budget adds a note and a reviewer input, over twice the budget holds for a human. This is a clear controller change spanning the worker guard, triage frontmatter parsing, configuration, the snapshot blocking reasons and the digest/UI, so it goes to the engineer for a plan and implementation.

## Routing
- triage:engineer: implementation steps across internal/worker (guard), triage frontmatter parsing, internal/config (new size_budget key), internal/snapshot/blocking.go, digest and UI display, docs/proposal.md and docs/site, plus the table tests the issue asks for.
- worker engineer: Go code change with tests and doc updates; no network needed.

## Open issues
- Only triage:engineer exists among triage roles; no architect, designer or documentation-planner is available, although the change adds a configuration key, a frontmatter field, a blocking reason and new UI/digest output. The engineer plan should cover those aspects.
- The new optional frontmatter field needs the triage engineer prompt to mention it. The worker may update the embedded template under internal/roles/triage/engineer/, but agents may not edit .ard/triage/engineer/prompt.txt in this repository; a maintainer must sync that copy by hand after merge.
- Changing UI output will likely require regenerating golden files under internal/ui/testdata.
