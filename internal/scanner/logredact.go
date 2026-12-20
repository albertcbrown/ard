package scanner

import (
	"context"
	"log/slog"
	"os"
	"sort"
	"strings"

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
// event that carries no finding text. It is a no-op when mk is nil. clean is
// true only when h.LogPath was redacted and its redacted marker written.
func redactRunLogs(ctx context.Context, log *slog.Logger, mk func(executor.Handle) (LogRedactor, error), h executor.Handle) (clean bool) {
	if mk == nil {
		return false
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
			} else if p == h.LogPath {
				clean = true
			}
			continue
		}
		if err := os.WriteFile(p+UnredactedSuffix, []byte(unredactedNote), 0o600); err != nil {
			log.Error("scanner.log_marker_failed", "job", h.JobID)
		}
		log.Warn("scanner.log_unredacted", "job", h.JobID, "reason", reason, "rules", rules)
	}
	return clean
}

// tailMaxFile is the largest log RedactedTail reads.
const tailMaxFile = 1 << 20

// tailMaxLine is the most runes RedactedTail keeps of one line.
const tailMaxLine = 200

// RedactedTail returns the last n non-empty lines of a finished run's log, for
// the controller log and the command center. It fails closed: ok is false
// unless the controller marked the log redacted and did not mark it
// unredacted, and the log is a regular file of at most 1 MiB. Each line has
// control characters removed and is cut to 200 runes.
func RedactedTail(logPath string, n int) (lines []string, ok bool) {
	if logPath == "" || n <= 0 {
		return nil, false
	}
	if _, err := os.Lstat(logPath + RedactedSuffix); err != nil {
		return nil, false
	}
	if _, err := os.Lstat(logPath + UnredactedSuffix); err == nil {
		return nil, false
	}
	st, err := os.Lstat(logPath)
	if err != nil || !st.Mode().IsRegular() || st.Size() > tailMaxFile {
		return nil, false
	}
	b, err := os.ReadFile(logPath)
	if err != nil {
		return nil, false
	}
	var all []string
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.Map(func(r rune) rune {
			if r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) {
				return -1
			}
			return r
		}, l)
		if strings.TrimSpace(l) == "" {
			continue
		}
		if r := []rune(l); len(r) > tailMaxLine {
			l = string(r[:tailMaxLine])
		}
		all = append(all, l)
	}
	if len(all) > n {
		all = all[len(all)-n:]
	}
	return all, true
}
