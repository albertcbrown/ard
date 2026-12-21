---
role: lead
status: needs-human
attempt: 1
---
This issue asks for structured size, risk and areas from the triage engineer, plus a configurable needs-human escalation in the fan-in gate. A maintainer has to decide two things before it can be routed. First, part of the requested change edits this repository's triage engineer role directory under .ard/triage/, and agents may not change that. Second, the issue overlaps heavily with the still-open #1299, which it says it replaces.

## Routing
None.

## Open issues
- Protected path: the proposal updates this repository's triage engineer prompt under .ard/triage/engineer/, and agents may not change role directories. A maintainer can either make that edit by hand, for example by running `ard init` after the starter prompt changes, or narrow the issue to the controller code, the starter prompt under internal/roles/triage/engineer/, the config schema and the docs. Once narrowed, it can go back to triage. Expected routing then: triage:engineer, worker engineer.
- Overlap with #1299: that issue is open, and its plan names almost the same files: internal/triage/fanin.go, internal/config/types.go, internal/closeout/rolefile.go, the triage engineer prompts and the docs pages. A maintainer should close #1299 or put it on hold before this one proceeds, so that two workers do not edit the same gate.
- Scope note for whoever plans it: the change spans config, close-out parsing, the triage gate, events, the digest and the docs. It is a large change to the gate that starts unreviewed work, so a human may want to approve the plan even if approval is otherwise automatic.
