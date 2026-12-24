package local

import (
	"bytes"
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/albertcbrown/ard/internal/executor"
	"github.com/albertcbrown/ard/internal/redact"
)

const (
	dockerCheckTTL     = 30 * time.Second
	dockerCheckTimeout = 10 * time.Second
	dockerReasonMax    = 200
	buildTailLines     = 5
)

// dockerState caches the daemon verdict.
type dockerState struct {
	mu      sync.Mutex
	at      time.Time
	checked bool
	err     error
	down    atomic.Bool // last verdict, readable without taking mu
	probing atomic.Bool // a background re-probe is running
}

// checkDocker returns nil when the daemon answers, else a
// *executor.DockerUnavailableError. The verdict, success or failure, is cached
// for 30 s.
func (l *Local) checkDocker(ctx context.Context) error {
	l.dstate.mu.Lock()
	defer l.dstate.mu.Unlock()
	if l.dstate.checked && l.now().Sub(l.dstate.at) < dockerCheckTTL {
		return l.dstate.err
	}
	cctx, cancel := context.WithTimeout(ctx, dockerCheckTimeout)
	defer cancel()
	out, err := l.docker(cctx, "version", "--format", "{{.Server.Version}}")
	var verdict error
	if err != nil {
		if ctx.Err() != nil {
			return nil // the caller gave up; that says nothing about the daemon
		}
		reason := lastLine(out)
		if reason == "" {
			reason = err.Error()
		}
		verdict = &executor.DockerUnavailableError{Reason: redactLine(ctx, reason)}
	}
	l.dstate.at, l.dstate.checked, l.dstate.err = l.now(), true, verdict
	l.dstate.down.Store(verdict != nil)
	return verdict
}

// DockerUp reports the last daemon verdict without blocking. It is true
// before the first check. Once the cached verdict is older than the TTL it
// starts a background re-probe, so an outage ends even when no other caller
// reaches checkDocker.
func (l *Local) DockerUp() bool {
	if l.dstate.mu.TryLock() {
		stale := l.dstate.checked && l.now().Sub(l.dstate.at) >= dockerCheckTTL
		l.dstate.mu.Unlock()
		if stale && l.dstate.probing.CompareAndSwap(false, true) {
			go func() {
				defer l.dstate.probing.Store(false)
				_ = l.checkDocker(context.Background())
			}()
		}
	}
	return !l.dstate.down.Load()
}

// daemonDown converts err into the typed error when a fresh daemon check
// fails; otherwise it returns nil.
func (l *Local) daemonDown(ctx context.Context) error {
	l.dstate.mu.Lock()
	l.dstate.checked = false // re-probe: the failure may have just happened
	l.dstate.mu.Unlock()
	return l.checkDocker(ctx)
}

func lastLine(b []byte) string {
	lines := nonEmptyLines(b)
	if len(lines) == 0 {
		return ""
	}
	return lines[len(lines)-1]
}

func nonEmptyLines(b []byte) []string {
	var out []string
	for _, l := range bytes.Split(b, []byte("\n")) {
		if s := strings.TrimSpace(string(l)); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// redactLine drops control characters, caps the length and replaces a line
// that the builtin secret scanner flags.
func redactLine(ctx context.Context, s string) string {
	s = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, s)
	if r := []rune(s); len(r) > dockerReasonMax {
		s = string(r[:dockerReasonMax])
	}
	if fs, err := redact.Builtin().Scan(ctx, strings.NewReader(s)); err != nil || len(fs) > 0 {
		return "[redacted]"
	}
	return s
}

// buildTail returns the last few non-empty lines of build output, redacted.
func buildTail(ctx context.Context, out []byte) string {
	lines := nonEmptyLines(out)
	if len(lines) > buildTailLines {
		lines = lines[len(lines)-buildTailLines:]
	}
	for i, l := range lines {
		lines[i] = redactLine(ctx, l)
	}
	return strings.Join(lines, " | ")
}
