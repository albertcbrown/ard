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
	// KindDone is the final successful result event: Text is the footer.
	KindDone LineKind = "done"
	// KindPlain is a non-JSON line (ard's own step output); Text is the line.
	KindPlain LineKind = "plain"
	// KindMalformed is a line that starts like JSON but does not parse.
	KindMalformed LineKind = "malformed"
)

// DisplayLine is one human-readable line of agent output. Text is the full
// text; the UI wraps it. Claude events carry timestamp or written_at, which
// become Time. Kimi events carry none, so Time is zero there and the transcript
// renderer lets the line inherit the last known time.
type DisplayLine struct {
	Kind LineKind
	Time time.Time
	Text string
	Tool string // KindTool: the tool name
	Arg  string // KindTool: a short one-line summary of the arguments

	Input  string // KindTool: the full command, pattern or path
	Detail string // KindTool: for Edit/Write, such as "Wrote 42 lines" or "+12 −3"
	Body   string // KindResult, KindError: the full result text
	Tokens int    // KindThinking: output tokens, 0 when unknown

	// KindDone footer details; all optional, zero when unknown. Text stays
	// the one-line footer the UI shows.
	Status       string
	Turns        int
	DurationMS   int64
	InputTokens  int
	OutputTokens int
	CacheTokens  int
	CostUSD      float64
	Result       string
}

// Displayer turns one raw stream-json line into display lines. It is pure.
// A non-JSON line gives one KindPlain line with its text; a line starting with
// "{" that does not parse gives one KindMalformed line with its text. A line
// with nothing to show gives none.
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

// PlainOrMalformed classifies a line that is not a stream event: a line
// starting with "{" is malformed JSON, anything else is plain text.
func PlainOrMalformed(line []byte) []DisplayLine {
	t := strings.TrimRight(string(line), " \t\r\n")
	if strings.HasPrefix(strings.TrimSpace(t), "{") {
		return []DisplayLine{{Kind: KindMalformed, Text: t}}
	}
	return []DisplayLine{{Kind: KindPlain, Text: t}}
}

// HeadLines returns the first n lines of s and how many lines were left out.
func HeadLines(s string, n int) (lines []string, more int) {
	s = strings.TrimRight(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	if s == "" {
		return nil, 0
	}
	all := strings.Split(s, "\n")
	if len(all) <= n {
		return all, 0
	}
	return all[:n], len(all) - n
}

// ResultPreview is HeadLines for a tool result; an empty body is "(empty)".
func ResultPreview(body string, max int) (lines []string, more int) {
	if strings.TrimSpace(body) == "" {
		return []string{"(empty)"}, 0
	}
	return HeadLines(body, max)
}
