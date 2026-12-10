---
role: engineer
status: done
attempt: 1
---
Plans option 1: the bare-identifier skip in the generic-assignment rule is narrowed with a new code-like check (few digits only at the end, a few word segments), the rule comment is rewritten, and table tests cover the new catches and the earlier false positives. Size S to M, risk medium because it changes the log secret gate.

## Open issues
- Option 1 was chosen over the allowlist (option 2) because an allowlist of names cannot cover code that agents print, and over a lower length cap (option 3) because the regex already requires 16 bytes or more, so a lower cap would leave most real keys still matched by the skip.
- The thresholds in the code-like check need tuning by the worker; run the scan across existing logs to check for new false positives.
