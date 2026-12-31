// Package operator is the controller side of the operator pane's event feed:
// stored controller events, issue mirror changes and warn and error log
// records, redacted and appended to an untrusted-marked events.jsonl. It runs
// no agent, makes no model or GitHub call and starts no job; nothing acts on
// the wake tier yet.
package operator

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/mirror"
	"github.com/albertcbrown/ard/internal/snapshot"
	"github.com/albertcbrown/ard/internal/state"
)

// Tier says what a record is for.
type Tier string

// Tiers: silent records are only written to the file, shown ones also appear
// in the pane, wake ones are shown and marked as waking the operator.
const (
	Silent Tier = "silent"
	Shown  Tier = "shown"
	Wake   Tier = "wake"
)

// Sources of a record.
const (
	SourceState  = "state"
	SourceMirror = "mirror"
	SourceRing   = "ring"
)

// Wake values, as configured in operator.wake.
const (
	WakeFailure    = "failure"
	WakeNeedsHuman = "needs_human"
)

// MaxText is the longest item text, in characters.
const MaxText = 200

// Record is one line of events.jsonl. Every line is marked untrusted: its
// text derives from log lines, issue content and job output.
type Record struct {
	Untrusted bool      `json:"untrusted"`
	Time      time.Time `json:"time"`
	Source    string    `json:"source"`
	Kind      string    `json:"kind"`
	Issue     int       `json:"issue,omitempty"`
	Tier      Tier      `json:"tier"`
	Text      string    `json:"text"`
	EventID   int64     `json:"event_id,omitempty"`
}

// Classify returns the tier of one input. For source "ring" the kind is
// "warn" or "error"; needsHumanAdded is only read for mirror labels and new.
// wake is the configured operator.wake list.
func Classify(source, kind string, needsHumanAdded bool, wake []string) Tier {
	waking := func(v string) Tier {
		if slices.Contains(wake, v) {
			return Wake
		}
		return Shown
	}
	switch source {
	case SourceState:
		switch kind {
		case state.EventFailure:
			return waking(WakeFailure)
		case state.EventCloseout, state.EventRetry, state.EventUsageLimit, state.EventKill, state.EventGate,
			state.EventMerge, state.EventReviewRound, state.EventReviewRerequest, state.EventBudgetCapped, state.EventPRWatch:
			return Shown
		}
	case SourceMirror:
		switch kind {
		case mirror.KindLabels, mirror.KindNew:
			if needsHumanAdded {
				return waking(WakeNeedsHuman)
			}
			if kind == mirror.KindNew {
				return Shown
			}
		case mirror.KindState:
			return Shown
		}
	case SourceRing:
		if kind == "warn" || kind == "error" {
			return Shown
		}
	}
	return Silent
}

// StateText is the item text of a stored event, before redaction.
func StateText(e state.Event) string {
	var data map[string]any
	if len(e.Data) > 0 {
		_ = json.Unmarshal(e.Data, &data)
	}
	field := func(k string) string {
		switch v := data[k].(type) {
		case string:
			return strings.TrimSpace(v)
		case float64:
			return fmt.Sprint(int64(v))
		}
		return ""
	}
	with := func(base, k string) string {
		if v := field(k); v != "" {
			return base + ": " + v
		}
		return base
	}
	var item string
	switch e.Kind {
	case state.EventFailure:
		item = with("failed", "reason")
	case state.EventCloseout:
		item = "closed out"
	case state.EventRetry:
		item = with("retried", "reason")
	case state.EventUsageLimit:
		item = "stopped at a usage limit"
	case state.EventKill:
		item = with("killed", "reason")
	case state.EventGate:
		item = with("triage gate", "verdict")
	case state.EventMerge:
		item = "merged PR"
		if v := field("pr"); v != "" {
			item += " #" + v
		}
	case state.EventReviewRound:
		item = strings.TrimSpace("review round " + field("round") + " " + field("phase"))
		item = strings.Join(strings.Fields(item), " ")
	case state.EventReviewRerequest:
		item = "review re-requested"
	case state.EventBudgetCapped:
		item = "daily budget reached"
	case state.EventPRWatch:
		item = with("PR watch", "transition")
	default:
		item = e.Kind
	}
	var prefix string
	switch {
	case e.Stage != "" && e.Role != "":
		prefix = e.Stage + ":" + e.Role + " "
	case e.Stage != "":
		prefix = e.Stage + " "
	case e.Role != "":
		prefix = e.Role + " "
	}
	return prefix + item
}

// MirrorText is the item text of a mirror change, before redaction.
func MirrorText(ev mirror.Event) string {
	switch {
	case (ev.Kind == mirror.KindLabels || ev.Kind == mirror.KindNew) && NeedsHumanAdded(ev):
		return "needs-human added"
	case ev.Kind == mirror.KindNew:
		return "new"
	case ev.Kind == mirror.KindState:
		if strings.EqualFold(ev.State, "closed") {
			return "closed"
		}
		return "reopened"
	}
	return ev.Kind + " changed"
}

// NeedsHumanAdded reports whether ev added ard:needs-human.
func NeedsHumanAdded(ev mirror.Event) bool { return slices.Contains(ev.Added, labels.NeedsHuman) }

// RingText is the item text of a log record, before redaction. Attrs are not included.
func RingText(e snapshot.Event) string {
	if e.Level >= slog.LevelError {
		return "error: " + e.Msg
	}
	return "warn: " + e.Msg
}

// oneLine turns newlines and tabs into spaces.
func oneLine(s string) string {
	return strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", "\t", " ").Replace(s)
}

// truncate cuts s to at most MaxText characters, ending in an ellipsis.
func truncate(s string) string {
	r := []rune(s)
	if len(r) <= MaxText {
		return s
	}
	return string(r[:MaxText-1]) + "…"
}
