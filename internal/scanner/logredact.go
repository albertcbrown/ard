package scanner

import (
	"context"
	"log/slog"
	"os"
	"sort"

	"github.com/albertcbrown/ard/internal/executor"
	"github.com/albertcbrown/ard/internal/redact"
)

// UnredactedSuffix names the marker file left beside a scanner log that could
// not be redacted. The log stays raw and host-local; the janitor and reaper
// remove the marker with it.
const UnredactedSuffix = ".unredacted"

// RedactedSuffix names the marker file the controller writes beside a scanner
// log once it has replaced the log with its redacted copy. A reader shows a
// finished run's log only when this marker exists and UnredactedSuffix does not.
const RedactedSuffix = ".redacted"

// redactedNote is the fixed marker text.
const redactedNote = "ard: this log was redacted and secret-scanned by the controller.\n"

// unredactedNote is the fixed marker text. It never holds finding text.
const unredactedNote = "ard: this log could not be redacted (scan flagged it or redaction failed). It is raw and host-local; it is never committed.\n"

// LogRedactor redacts one log file. *redact.Redactor satisfies it.
type LogRedactor interface {
	Log(ctx context.Context, src, dst string) (redact.LogResult, error)
}

// redactRunLogs replaces each of h's local logs with its redacted copy, so
// only the redacted text stays on disk. A log the scan flags, or whose
// redaction fails, stays raw with a marker file and a scanner.log_unredacted
// event that carries no finding text. It is a no-op when mk is nil.
func redactRunLogs(ctx context.Context, log *slog.Logger, mk func(executor.Handle) (LogRedactor, error), h executor.Handle) {
	if mk == nil {
		return
	}
	var red LogRedactor
	var mkErr error
	made := false
	for _, p := range []string{h.LogPath, h.StdoutPath} {
		if p == "" {
			continue
		}
		if _, err := os.Stat(p); err != nil {
			continue
		}
		if !made {
			red, mkErr = mk(h)
			made = true
		}
		reason, rules := "", []string(nil)
		if mkErr != nil || red == nil {
			reason = "error"
		} else {
			tmp := p + ".redacting"
			res, err := red.Log(ctx, p, tmp)
			switch {
			case err != nil:
				reason = "error"
			case res.Flagged:
				reason = "flagged"
				for _, f := range res.Findings {
					rules = append(rules, f.Rule)
				}
				sort.Strings(rules)
			default:
				if err := os.Chmod(tmp, 0o600); err != nil {
					reason = "error"
				} else if err := os.Rename(tmp, p); err != nil {
					reason = "error"
				}
			}
			// Already gone after a successful rename; otherwise best-effort cleanup.
			_ = os.Remove(tmp)
		}
		if reason == "" {
			if err := os.WriteFile(p+RedactedSuffix, []byte(redactedNote), 0o600); err != nil {
				log.Error("scanner.log_marker_failed", "job", h.JobID)
			}
			continue
		}
		if err := os.WriteFile(p+UnredactedSuffix, []byte(unredactedNote), 0o600); err != nil {
			log.Error("scanner.log_marker_failed", "job", h.JobID)
		}
		log.Warn("scanner.log_unredacted", "job", h.JobID, "reason", reason, "rules", rules)
	}
}
