// Package statussummary renders the live summary section of the status issue
// body and splices it between ard-owned markers. It writes only numbers, loop,
// role, stage and label names and times: never agent or issue text, never a
// host name.
package statussummary

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Markers bound the section; text outside them is never touched.
const (
	Begin = "<!-- ard:summary:begin -->"
	End   = "<!-- ard:summary:end -->"
)

// StaleAfter is the age of the refreshed time after which ard is stopped or stuck.
const StaleAfter = 15 * time.Minute

// MaxBytes caps a rendered section.
const MaxBytes = 4096

// Pause sources: the only values PauseSource may take.
var pauseSources = map[string]bool{
	"pause file": true, "local paused": true, "pause label": true,
	"paused on origin/main": true, "low disk": true, "budget": true, "usage limit": true,
}

// Loop outcomes: the only values LoopRow.Outcome may take.
var outcomes = map[string]bool{"ok": true, "error": true, "skipped: paused": true}

var namePat = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,30}$`)

// LoopRow is one loop's last tick. Zero times render as a dash.
type LoopRow struct {
	Name    string
	Last    time.Time
	Outcome string
	Next    time.Time
}

// ScannerRow is a scanner on a failure streak: name and count only.
type ScannerRow struct {
	Name   string
	Streak int
}

// Facts is everything the section shows.
type Facts struct {
	Version, Revision string
	Started           time.Time
	Checkpoint        time.Time // the most recent loop tick end
	Refreshed         time.Time // render time; zero renders a dash
	Paused            bool
	PauseSource       string
	Loops             []LoopRow
	FailingScanners   []ScannerRow
	JobsByStage       map[string]int
	SlotsUsed         int
	SlotsMax          int
	ClosedIssues      int
	ClosedPRs         int
	ClosedCapped      bool // the counts are lower bounds
	ClosedUnknown     bool // the closed search failed
}

var versionPat = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.+_-]{0,63}$`)

func ts(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	return t.UTC().Format("2006-01-02 15:04") + " UTC"
}

func cell(s string) string {
	if !namePat.MatchString(s) {
		return ""
	}
	return s
}

// Render returns the section, markers included. It is pure and deterministic.
func Render(f Facts) string {
	var b strings.Builder
	b.WriteString(Begin + "\n")
	b.WriteString("### ard status\n\n")
	fmt.Fprintf(&b, "**ard is running** since %s. Last refreshed %s. Last checkpoint %s.\n\n", ts(f.Started), ts(f.Refreshed), ts(f.Checkpoint))
	fmt.Fprintf(&b, "ard refreshes this block about every 5 minutes while running; if the refreshed time is older than %d minutes, ard is stopped or stuck.\n\n", int(StaleAfter.Minutes()))
	if v := f.Version; versionPat.MatchString(v) {
		rev := ""
		if r := f.Revision; versionPat.MatchString(r) {
			rev = " (" + r + ")"
		}
		fmt.Fprintf(&b, "Version: %s%s\n\n", v, rev)
	}
	if f.Paused {
		src := f.PauseSource
		if !pauseSources[src] {
			src = "unknown"
		}
		fmt.Fprintf(&b, "Paused: yes, %s\n\n", src)
	} else {
		b.WriteString("Paused: no\n\n")
	}
	b.WriteString("| Loop | Last tick | Outcome | Next tick |\n| --- | --- | --- | --- |\n")
	loops := append([]LoopRow(nil), f.Loops...)
	sort.SliceStable(loops, func(i, j int) bool { return loops[i].Name < loops[j].Name })
	for _, l := range loops {
		n := cell(l.Name)
		if n == "" {
			continue
		}
		o := l.Outcome
		if !outcomes[o] {
			o = "—"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", n, ts(l.Last), o, ts(l.Next))
	}
	b.WriteString("\nScanners failing: ")
	var sc []string
	rows := append([]ScannerRow(nil), f.FailingScanners...)
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
	for _, s := range rows {
		if n := cell(s.Name); n != "" {
			sc = append(sc, fmt.Sprintf("%s (%d in a row)", n, s.Streak))
		}
	}
	if len(sc) == 0 {
		b.WriteString("none")
	} else {
		b.WriteString(strings.Join(sc, ", "))
	}
	fmt.Fprintf(&b, "\n\nJob slots: %d/%d in use", f.SlotsUsed, f.SlotsMax)
	var st []string
	for k, v := range f.JobsByStage {
		if n := cell(k); n != "" && v > 0 {
			st = append(st, fmt.Sprintf("%s %d", n, v))
		}
	}
	sort.Strings(st)
	if len(st) > 0 {
		b.WriteString(" (" + strings.Join(st, ", ") + ")")
	}
	b.WriteString("\n\n")
	if f.ClosedUnknown {
		b.WriteString("Closed in the last 24 hours: unknown\n")
	} else {
		plus := ""
		if f.ClosedCapped {
			plus = "+"
		}
		fmt.Fprintf(&b, "Closed in the last 24 hours: %d%s issues, %d%s PRs\n", f.ClosedIssues, plus, f.ClosedPRs, plus)
	}
	b.WriteString(End)
	out := b.String()
	if len(out) > MaxBytes {
		return Begin + "\n### ard status\n\nsummary too large to show\n" + End
	}
	return out
}

// Splice replaces the text from the first Begin to the End that follows it with
// section. When the markers are absent or malformed it appends section after
// body, so no text outside the markers is lost.
func Splice(body, section string) string {
	if s := strings.Index(body, Begin); s >= 0 {
		if e := strings.Index(body[s:], End); e >= 0 {
			return body[:s] + section + body[s+e+len(End):]
		}
	}
	if body == "" {
		return section
	}
	return body + "\n\n" + section
}
