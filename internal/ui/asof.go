package ui

import "time"

// As-of levels: the stamp turns yellow past twice the mirror's poll interval
// and red past three times it.
const (
	asOfOK = iota
	asOfYellow
	asOfRed
)

// asOfLevel judges the age of the last successful mirror poll against the
// poll interval. An unknown interval or poll is never coloured.
func asOfLevel(interval time.Duration, last, now time.Time) int {
	if interval <= 0 || last.IsZero() {
		return asOfOK
	}
	switch age := now.Sub(last); {
	case age > 3*interval:
		return asOfRed
	case age > 2*interval:
		return asOfYellow
	}
	return asOfOK
}

// asOfCandidates are the stamp forms, longest first. Before the first
// successful poll it reads "loading…".
func asOfCandidates(m Model) []string {
	s := m.snap
	if !s.IssuesLoaded {
		return []string{"as of loading" + glyph(m.ascii, "…", "..."), "loading" + glyph(m.ascii, "…", "...")}
	}
	if s.OpenAsOf.IsZero() {
		return []string{"as of -", "-"}
	}
	t := tz().ShortSec(s.OpenAsOf)
	if s.MirrorStale { // red already; say why claims stop
		sep := glyph(m.ascii, " · ", " - ") + "claims paused"
		return []string{"as of " + t + sep, t + sep, "as of " + t, t}
	}
	return []string{"as of " + t, t}
}

// asOfRights are the frame's row-2 candidates and the colour level of the
// "as of" stamp, shown in every view; hidden below 40 columns.
func asOfRights(m Model, w int) ([]string, int) {
	if w < 40 {
		return nil, asOfOK
	}
	return asOfCandidates(m), asOfLevel(m.snap.MirrorInterval, m.snap.OpenAsOf, m.snap.TakenAt)
}

// loadingRow is the placeholder an issue view draws until the mirror's first
// full listing completes.
func loadingRow(m Model) string {
	return dimStyle.Render("loading" + glyph(m.ascii, "…", "..."))
}
