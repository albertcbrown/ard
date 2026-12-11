package agent

import (
	"strconv"
	"strings"
	"time"
)

// LineKind classifies a DisplayLine.
type LineKind string

// The kinds of display line.
const (
	KindThinking LineKind = "thinking"
	KindText     LineKind = "text"
	KindTool     LineKind = "tool"
	KindResult   LineKind = "result"
	KindError    LineKind = "error"
	KindMeta     LineKind = "meta"
)

// DisplayLine is one human-readable line of agent output. Text is the full
// text; the UI wraps it. Stream-json carries no time, so Time is usually zero.
type DisplayLine struct {
	Kind LineKind
	Time time.Time
	Text string
	Tool string // KindTool: the tool name
	Arg  string // KindTool: a short one-line summary of the arguments
}

// Displayer turns one raw stream-json line into display lines. It is pure.
// A malformed line gives one KindMeta line; a line with nothing to show gives
// none.
type Displayer interface {
	Display(line []byte) []DisplayLine
}

// MaxArg is the longest Arg a Displayer produces, in bytes before cutting.
const MaxArg = 80

// Summary returns the first non-empty line of s, cut to n runes with "…".
func Summary(s string, n int) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	r := []rune(s)
	if len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

// ResultSummary describes a tool result: its first line, plus the line count
// when it has several.
func ResultSummary(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "(empty)"
	}
	if n := strings.Count(s, "\n") + 1; n > 1 {
		return Summary(s, MaxArg) + " (" + strconv.Itoa(n) + " lines)"
	}
	return Summary(s, MaxArg)
}
