package scanner

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/albertcbrown/ard/internal/state/scannerdb"
)

// FailingThreshold is the number of consecutive failed runs (outcome=error) at
// which a scanner counts as failing.
const FailingThreshold = 2

// Scanner meta keys holding the per-scanner failure state.
const (
	MetaFailCount    = "fail_count"    // consecutive outcome=error runs
	MetaFailReported = "fail_reported" // "1" once scanner.failing was logged
	MetaLastOK       = "last_ok"       // unix seconds of the last outcome=ok run
	MetaLastError    = "last_error"    // first line of the last error
)

const maxLastErrorLen = 200

// FirstLine returns the first line of s with control characters removed,
// capped at 200 characters.
func FirstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	s = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) {
			return -1
		}
		return r
	}, s)
	if r := []rune(s); len(r) > maxLastErrorLen {
		s = string(r[:maxLastErrorLen])
	}
	return s
}

// trackFailure keeps the per-scanner consecutive-failure count. Only
// outcome=error counts as a failure and only outcome=ok resets it; other
// outcomes leave it alone. It logs scanner.failing once at FailingThreshold and
// scanner.recovered on the next success. It opens no GitHub issue. Errors are
// logged, never returned: it must not change the run's result.
func (p *Pipeline) trackFailure(ctx context.Context, store Store, name, outcome string, runErr error) {
	if outcome != OutcomeError && outcome != OutcomeOK {
		return
	}
	log := p.Log
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	log = log.With("scanner", name)
	ctx = context.WithoutCancel(ctx)
	get := func(key string) (string, bool) {
		v, err := store.Meta(ctx, key)
		if err != nil {
			if !errors.Is(err, scannerdb.ErrNotFound) {
				log.Error("scanner.failing_read_failed", "key", key, "error", err)
				return "", false
			}
			return "", true
		}
		return v, true
	}
	set := func(key, val string) {
		if err := store.SetMeta(ctx, key, val); err != nil {
			log.Error("scanner.failing_state_failed", "key", key, "error", err)
		}
	}
	rawCount, ok := get(MetaFailCount)
	if !ok {
		return
	}
	count, _ := strconv.Atoi(rawCount)
	reported, ok := get(MetaFailReported)
	if !ok {
		return
	}
	if outcome == OutcomeOK {
		set(MetaLastOK, strconv.FormatInt(p.now().Unix(), 10))
		if count != 0 {
			set(MetaFailCount, "0")
		}
		if reported != "" {
			set(MetaFailReported, "")
			log.Info("scanner.recovered", "after", count)
		}
		return
	}
	msg := "scanner run failed"
	if runErr != nil {
		if l := FirstLine(runErr.Error()); l != "" {
			msg = l
		}
	}
	count++
	set(MetaFailCount, strconv.Itoa(count))
	set(MetaLastError, msg)
	if count >= FailingThreshold && reported == "" {
		attrs := []any{"consecutive", count, "error", msg}
		var se *ScanError
		if errors.As(runErr, &se) {
			if se.LogPath != "" {
				attrs = append(attrs, "log", se.LogPath)
			}
			if len(se.Tail) > 0 {
				attrs = append(attrs, "tail", strings.Join(se.Tail, " | "))
			}
		}
		log.Warn("scanner.failing", attrs...)
		set(MetaFailReported, "1")
	}
}

// Health is one scanner's failure state as stored in its meta.
type Health struct {
	Failing   int       // consecutive failed runs
	LastOK    time.Time // zero when no run has succeeded
	LastError string    // first line of the last error
}

// ReadHealth reads a scanner's failure state. Missing keys give zero values.
func ReadHealth(ctx context.Context, store interface {
	Meta(ctx context.Context, key string) (string, error)
}) Health {
	var h Health
	if v, err := store.Meta(ctx, MetaFailCount); err == nil {
		h.Failing, _ = strconv.Atoi(v)
	}
	if v, err := store.Meta(ctx, MetaLastOK); err == nil {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
			h.LastOK = time.Unix(n, 0)
		}
	}
	if v, err := store.Meta(ctx, MetaLastError); err == nil {
		h.LastError = FirstLine(v)
	}
	return h
}
