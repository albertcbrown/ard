# Needs-human comment (example)

## With a decision line

```markdown
<!-- ard:closeout job=EXAMPLE attempt=1 -->
**ard · triage:engineer · needs-human**

**Decision needed:** `Keep the old --limit flag as an alias, or remove it?`

The change renames a flag that scripts may already use, so no steps were planned.

## Tried
Read the flag definitions and the docs that mention --limit.

## Stuck at
Neither the issue nor the docs say whether the old name must keep working.

## Decision needed
Keep the old --limit flag as an alias, or remove it?

## Smallest next step
Answer in a comment on the issue, then remove the `ard:needs-human` label.

## Open issues
None.

Output: .ard/7/triage-engineer.md · log .ard/7/logs/EXAMPLE.log · job `EXAMPLE` · attempt 1
```

## Without a decision line (heading missing, empty, repeated or `None.`)

Today's comment, unchanged: header, body, reason, output line.
