// Package notify is the controller loop that posts the limits notices on the
// status issue (#63): one pause comment and one resume comment per episode,
// and a one-time warning when no usage signal arrives. Escalation inside an
// episode is logged only.
package notify

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/albertcbrown/ard/internal/timefmt"
	"log/slog"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/albertcbrown/ard/internal/agentjob"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/controller"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/limits"
	"github.com/albertcbrown/ard/internal/state"
)

// Name is the loop's name, as --loops spells it.
const Name = "limits"

// DefaultMissThreshold is the number of consecutive OAuth steps with no
// reading after which the no-signal warning is posted.
const DefaultMissThreshold = 3

// markerWindow bounds the comment scan for a pause or resume marker.
const markerWindow = 48 * time.Hour

// Gate is the part of *limits.Book the loop uses.
type Gate interface {
	Summarize(limits.Policy) (limits.Summary, bool)
	MissedCount() int
	// Ready reports whether the readings can be read. While it fails the
	// loop changes nothing: no comment and no event.
	Ready() error
}

// Events is the part of *state.Store the loop uses.
type Events interface {
	AppendEvent(ctx context.Context, e state.Event) error
	Events(ctx context.Context, f state.EventFilter) ([]state.Event, error)
}

// Reader lists the comments of an issue.
type Reader interface {
	ListComments(ctx context.Context, n int, since time.Time) ([]github.Comment, error)
}

// Effects is the part of effects.Effects the loop uses. In a dry-run
// CreateComment writes the comment to the ledger.
type Effects interface {
	CreateComment(ctx context.Context, n int, body string) (github.Comment, error)
}

// Deps are the loop's collaborators. StatusIssue returns 0 until the status
// issue is known. Now nil means time.Now; Log nil means slog.Default;
// MissThreshold 0 means DefaultMissThreshold.
type Deps struct {
	Gate          Gate
	Policy        func() limits.Policy
	Store         Events
	Reader        Reader
	Effects       Effects
	StatusIssue   func() int
	Log           *slog.Logger
	Now           func() time.Time
	MissThreshold int
}

// Loop posts the notices. It never claims a job.
type Loop struct {
	d  Deps
	mu sync.Mutex
}

// NewLoop builds the loop.
func NewLoop(d Deps) *Loop {
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.Log == nil {
		d.Log = slog.Default()
	}
	if d.MissThreshold <= 0 {
		d.MissThreshold = DefaultMissThreshold
	}
	return &Loop{d: d}
}

// Name implements controller.Loop.
func (*Loop) Name() string { return Name }

// Interval implements controller.Loop.
func (*Loop) Interval(*config.Resolved) time.Duration { return time.Minute }

// Claims is false: the notices are bookkeeping, and must go out while paused.
func (*Loop) Claims() bool { return false }

var _ controller.Loop = (*Loop)(nil)

type noticeData struct {
	Phase   string `json:"phase"`
	Episode string `json:"episode"`
	Window  string `json:"window,omitempty"`
	Reason  string `json:"reason,omitempty"`
}

// Tick posts the notices that are due.
func (l *Loop) Tick(ctx context.Context, _ controller.Env) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	issue := l.d.StatusIssue()
	if issue == 0 {
		return nil
	}
	if err := l.d.Gate.Ready(); err != nil {
		l.d.Log.Warn("limits.notice_skipped", "error", err)
		return nil
	}
	evs, err := l.d.Store.Events(ctx, state.EventFilter{Kind: state.EventLimitsNotice})
	if err != nil {
		return fmt.Errorf("limits notice: read events: %w", err)
	}
	var open *noticeData
	noSignal := false
	for _, e := range evs {
		var d noticeData
		if json.Unmarshal(e.Data, &d) != nil {
			continue
		}
		switch d.Phase {
		case "pause":
			d := d
			open = &d
		case "resume":
			if open != nil && open.Episode == d.Episode {
				open = nil
			}
		case "no_signal":
			noSignal = true
		}
	}
	var errs []error
	sum, denied := l.d.Gate.Summarize(l.d.Policy())
	if denied && open != nil && open.Episode != sum.Episode {
		// A new episode while another is open: close the old one first.
		d := noticeData{Phase: "resume", Episode: open.Episode, Window: open.Window}
		if err := l.post(ctx, issue, d, RenderResume(*open), markerWindow); err != nil {
			errs = append(errs, err)
			denied = false // retry both next tick
			open = nil
		} else {
			open = nil
		}
	}
	switch {
	case len(errs) > 0:
	case denied && open == nil:
		d := noticeData{Phase: "pause", Episode: sum.Episode, Window: sum.Window, Reason: sum.Reason}
		if err := l.post(ctx, issue, d, RenderPause(sum), markerWindow); err != nil {
			errs = append(errs, err)
		}
	case denied:
		if open.Reason != "" && open.Reason != sum.Reason {
			l.d.Log.Info("limits.escalated", "episode", sum.Episode, "from", open.Reason, "to", sum.Reason)
		} else {
			l.d.Log.Debug("limits.paused", "episode", sum.Episode, "reason", sum.Reason)
		}
	case open != nil:
		d := noticeData{Phase: "resume", Episode: open.Episode, Window: open.Window}
		if err := l.post(ctx, issue, d, RenderResume(*open), markerWindow); err != nil {
			errs = append(errs, err)
		}
	}
	if !noSignal && l.d.Gate.MissedCount() >= l.d.MissThreshold {
		d := noticeData{Phase: "no_signal"}
		if err := l.post(ctx, issue, d, RenderNoSignal(l.d.MissThreshold), 0); err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("limits notice: %w", errs[0])
	}
	return nil
}

func marker(d noticeData) string {
	if d.Phase == "no_signal" {
		return "<!-- ard:limits no_signal -->"
	}
	return fmt.Sprintf("<!-- ard:limits %s episode=%s -->", d.Phase, safeEpisode(d.Episode))
}

// post writes the comment unless its marker is already on the issue, then
// records the event. A failed record is logged: the marker stops a repost.
// scan bounds the comment scan; 0 reads every comment.
func (l *Loop) post(ctx context.Context, issue int, d noticeData, text string, scan time.Duration) error {
	var since time.Time
	if scan > 0 {
		since = l.d.Now().Add(-scan)
	}
	if err := agentjob.PostOnceSince(ctx, l.d.Reader, l.d.Effects, issue, marker(d), text, since); err != nil {
		l.d.Log.Error("limits.notice_failed", "phase", d.Phase, "error", err)
		return err
	}
	data, _ := json.Marshal(d)
	if err := l.d.Store.AppendEvent(ctx, state.Event{At: l.d.Now(), Kind: state.EventLimitsNotice, Data: data}); err != nil {
		l.d.Log.Error("limits.notice_unrecorded", "phase", d.Phase, "error", err)
	}
	return nil
}

var (
	safeName     = regexp.MustCompile(`^[a-z0-9_]+$`)
	safeEpisode0 = regexp.MustCompile(`^[a-z0-9_]+:[0-9]+$`)
)

func safe(s string) string {
	if safeName.MatchString(s) {
		return s
	}
	return "?"
}

func safeEpisode(s string) string {
	if safeEpisode0.MatchString(s) {
		return s
	}
	return "?"
}

// windowName turns a window into prose; unknown names render as "?".
func windowName(w string) string {
	return strings.ReplaceAll(safe(w), "_", "-")
}

// RenderPause is the pause comment. It holds numbers, window names and times
// only: no agent text and no "@".
func RenderPause(s limits.Summary) string {
	var b strings.Builder
	fmt.Fprintf(&b, "**ard · usage limit pause**\n\n")
	fmt.Fprintf(&b, "Claude subscription usage is high (%s window at %.0f%%). No new worker, triage or agent scanner jobs start; running jobs finish.", windowName(s.Window), s.Percent)
	if !s.ResetsAt.IsZero() {
		fmt.Fprintf(&b, " The window resets at %s.", timefmt.Current().DateTime(s.ResetsAt))
	}
	b.WriteString("\n\nThe thresholds are the `limits` keys in `.ard/config.yaml`. One comment is posted when jobs resume.\n")
	return b.String()
}

// RenderResume is the resume comment for the open episode.
func RenderResume(d noticeData) string {
	var b strings.Builder
	fmt.Fprintf(&b, "**ard · usage limit pause over**\n\n")
	fmt.Fprintf(&b, "Usage of the %s window is below the thresholds again. New jobs start.\n", windowName(d.Window))
	return b.String()
}

// RenderNoSignal is the one-time warning that no usage reading arrives.
func RenderNoSignal(n int) string {
	var b strings.Builder
	b.WriteString("**ard · no usage signal**\n\n")
	fmt.Fprintf(&b, "The last %d subscription agent steps carried no usage reading. ard falls back to reactive handling: it pauses only after a job is stopped by a rejected usage limit, not before the `limits` thresholds. This notice is posted once.\n", n)
	return b.String()
}
