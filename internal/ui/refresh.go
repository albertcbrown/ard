package ui

import (
	"fmt"
	"time"

	"github.com/charmbracelet/x/ansi"
)

// ageText is a compact duration: 12s, 2m, 1h5m. Negative reads as 0s.
func ageText(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d/time.Second))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d/time.Minute))
	}
	h := int(d / time.Hour)
	if m := int(d % time.Hour / time.Minute); m > 0 {
		return fmt.Sprintf("%dh%dm", h, m)
	}
	return fmt.Sprintf("%dh", h)
}

// refreshStale reports a refresh older than twice its interval.
func refreshStale(interval time.Duration, last, now time.Time) bool {
	return interval > 0 && !last.IsZero() && now.Sub(last) > 2*interval
}

// refreshCandidates are the label forms, longest first.
func refreshCandidates(interval time.Duration, last time.Time, active bool, now time.Time, ascii bool) []string {
	age, short := ageText(now.Sub(last))+" ago", ageText(now.Sub(last))
	switch {
	case active:
		age, short = "refreshing"+glyph(ascii, "…", "..."), glyph(ascii, "…", "...")
	case last.IsZero():
		age, short = "not yet", "-"
	case refreshStale(interval, last, now):
		age += " stale"
	}
	if interval <= 0 {
		return []string{"issues · " + age, short}
	}
	iv, arrow := ageText(interval), glyph(ascii, "↻", "~")
	return []string{
		"issues " + arrow + " " + iv + " · " + age,
		arrow + iv + " · " + short,
		short,
	}
}

// refreshLabel is the issue-refresh label for the largest form that fits in
// w cells, or "" when none does.
func refreshLabel(interval time.Duration, last time.Time, active bool, now time.Time, w int, ascii bool) string {
	for _, c := range refreshCandidates(interval, last, active, now, ascii) {
		if ansi.StringWidth(c) <= w {
			return c
		}
	}
	return ""
}

// refreshInputs reads the issues loop's interval, last good refresh and
// activity from the snapshot.
func refreshInputs(m Model) (interval time.Duration, last time.Time, active bool) {
	for _, iv := range m.snap.Config.Intervals {
		if iv.Name == "issues" {
			interval = iv.D
		}
	}
	last = m.snap.OpenAsOf
	for _, t := range m.snap.Ticks {
		if t.Loop == "issues" {
			active = t.Active
			if t.Err == "" && !t.End.IsZero() {
				last = t.End
			}
		}
	}
	return
}

// refreshRights are the header candidates for view 6, plus whether to warn.
func refreshRights(m Model, w int) ([]string, bool) {
	if m.view != 6 || w < 40 {
		return nil, false
	}
	iv, last, active := refreshInputs(m)
	now := m.snap.TakenAt
	return refreshCandidates(iv, last, active, now, m.ascii), !active && refreshStale(iv, last, now)
}
