// Package transcript groups agent display lines into blocks and renders them
// as plain text, like a Claude Code session. It has no UI dependencies and
// never filters or redacts: callers decide what they may show.
package transcript

import (
	"fmt"
	"strings"
	"time"

	"github.com/albertcbrown/ard/internal/agent"
)

// Defaults of Options.
const (
	DefaultResultLines = 20
	DefaultToolLines   = 5
)

// Options are the limits and the display zone.
type Options struct {
	Loc         *time.Location // display zone; nil means UTC
	ResultLines int            // tool result lines kept; 0 means DefaultResultLines
	ToolLines   int            // tool input lines kept; 0 means DefaultToolLines
}

func (o Options) resultLines() int {
	if o.ResultLines > 0 {
		return o.ResultLines
	}
	return DefaultResultLines
}

func (o Options) toolLines() int {
	if o.ToolLines > 0 {
		return o.ToolLines
	}
	return DefaultToolLines
}

// Block kinds besides the agent.Kind* ones.
const (
	KindDetail agent.LineKind = "detail" // Edit/Write outcome under a tool call
	KindHeader agent.LineKind = "header" // the "controller output" divider
)

// Block is one rendered group of lines.
type Block struct {
	Kind   agent.LineKind // text, tool, detail, result, error, thinking, done, header, plain, malformed
	Time   time.Time      // zero for controller output and before any known time
	Stamp  string         // "[HH:MM:SS]" in Options.Loc, or ""
	Seq    uint64         // the Entry's Seq
	Gap    bool           // a blank line goes before the block
	Nested bool           // result or detail shown under its tool call
	Err    bool
	Lines  []string // the text, one string per source line
	More   int      // lines left out after Lines
	Tokens int      // thinking: output tokens, 0 when unknown
	Footer []string // done: the full footer, one string per line
}

// Entry is one raw stream line and the display lines parsed from it.
type Entry struct {
	Seq   uint64
	Raw   string
	Lines []agent.DisplayLine
	At    time.Time // used when neither the line nor an earlier one has a time
}

// Builder groups entries into blocks one entry at a time.
type Builder struct {
	o            Options
	last         time.Time
	prev         agent.LineKind
	skipResult   bool
	sawDone, hdr bool
	started      bool
}

// NewBuilder returns a Builder with o.
func NewBuilder(o Options) *Builder { return &Builder{o: o} }

// Build groups all entries.
func Build(entries []Entry, o Options) []Block {
	b := NewBuilder(o)
	var out []Block
	for _, e := range entries {
		out = append(out, b.Add(e)...)
	}
	return out
}

// Add returns the blocks of one entry.
func (b *Builder) Add(e Entry) []Block {
	var out []Block
	emit := func(bl Block, gap bool) {
		bl.Seq = e.Seq
		bl.Gap = gap && b.started
		if !bl.Time.IsZero() {
			bl.Stamp = b.stamp(bl.Time)
		}
		b.started = true
		out = append(out, bl)
	}
	for _, l := range e.Lines {
		if l.Kind != agent.KindPlain && l.Kind != agent.KindMalformed {
			b.sawDone, b.hdr = b.sawDone && l.Kind == agent.KindDone, b.hdr && l.Kind == agent.KindDone
		}
		t := l.Time
		if t.IsZero() && l.Kind != agent.KindPlain && l.Kind != agent.KindMalformed {
			t = b.last
			if t.IsZero() {
				t = e.At
			}
		}
		if !l.Time.IsZero() {
			b.last = l.Time
		}
		switch l.Kind {
		case agent.KindText:
			emit(Block{Kind: l.Kind, Time: t, Lines: split(l.Text)}, true)
		case agent.KindTool:
			in := l.Input
			if in == "" {
				in = l.Arg
			}
			lines, more := agent.HeadLines(in, b.o.toolLines())
			call := l.Tool + "(" + strings.Join(lines, "\n")
			if more == 0 {
				call += ")"
			}
			emit(Block{Kind: l.Kind, Time: t, Lines: split(call), More: more}, true)
			b.skipResult = l.Detail != ""
			if b.skipResult {
				emit(Block{Kind: KindDetail, Nested: true, Lines: []string{l.Detail}}, false)
			}
		case agent.KindResult, agent.KindError:
			body := l.Body
			if body == "" {
				body = l.Text
			}
			isErr := l.Kind == agent.KindError
			if b.skipResult && !isErr && b.prev == agent.KindTool {
				b.skipResult = false
				break
			}
			b.skipResult = false
			nested := b.prev == agent.KindTool
			lines, more := agent.ResultPreview(body, b.o.resultLines())
			bl := Block{Kind: l.Kind, Err: isErr, Nested: nested, Lines: lines, More: more}
			if !nested {
				bl.Time = t
			}
			emit(bl, !nested)
		case agent.KindThinking:
			if b.prev == agent.KindThinking {
				continue
			}
			emit(Block{Kind: l.Kind, Time: t, Tokens: l.Tokens}, true)
		case agent.KindDone:
			emit(Block{Kind: l.Kind, Time: t, Lines: []string{l.Text}, Footer: footer(l)}, true)
			b.sawDone = true
		case agent.KindPlain, agent.KindMalformed:
			if b.sawDone && !b.hdr {
				emit(Block{Kind: KindHeader, Lines: []string{"controller output"}}, true)
				b.hdr = true
			}
			emit(Block{Kind: l.Kind, Lines: split(l.Text)}, false)
		default:
			continue // system and meta events show only in the raw view
		}
		b.prev = l.Kind
	}
	return out
}

func (b *Builder) stamp(t time.Time) string {
	loc := b.o.Loc
	if loc == nil {
		loc = time.UTC
	}
	return "[" + t.In(loc).Format("15:04:05") + "]"
}

func split(s string) []string {
	return strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
}

// footer is the full result footer of a done line.
func footer(l agent.DisplayLine) []string {
	head := "Done"
	if l.Status != "" {
		head += ": " + l.Status
	}
	var parts []string
	if l.Turns > 0 {
		parts = append(parts, fmt.Sprintf("%d turns", l.Turns))
	}
	if l.DurationMS > 0 {
		parts = append(parts, (time.Duration(l.DurationMS) * time.Millisecond).Round(time.Second).String())
	}
	if len(parts) > 0 {
		head += " · " + strings.Join(parts, " · ")
	}
	out := []string{head}
	if l.InputTokens > 0 || l.OutputTokens > 0 || l.CacheTokens > 0 || l.CostUSD > 0 {
		out = append(out, fmt.Sprintf("tokens: %d in · %d out · %d cache · $%.2f", l.InputTokens, l.OutputTokens, l.CacheTokens, l.CostUSD))
	}
	if strings.TrimSpace(l.Result) != "" {
		out = append(out, split(strings.TrimRight(l.Result, "\n"))...)
	}
	return out
}

// Render is the plain text of the blocks: no ANSI, one "[HH:MM:SS] " prefix
// per timed block. It does not filter or redact anything.
func Render(blocks []Block) string {
	const pad = "           " // the width of "[HH:MM:SS] "
	var sb strings.Builder
	w := func(s string) { sb.WriteString(strings.TrimRight(s, " ") + "\n") }
	for _, b := range blocks {
		if b.Gap {
			sb.WriteString("\n")
		}
		pre := pad
		if b.Stamp != "" {
			pre = b.Stamp + " "
		}
		// lines writes ls after head on the first line, then rest.
		lines := func(head, rest string, ls []string) {
			for i, l := range ls {
				if i == 0 {
					w(pre + head + l)
				} else {
					w(pad + rest + l)
				}
			}
		}
		switch b.Kind {
		case agent.KindPlain, agent.KindMalformed:
			for _, l := range b.Lines {
				sb.WriteString(l + "\n")
			}
		case KindHeader:
			w(pad + "── " + b.Lines[0] + " ──")
		case agent.KindText, agent.KindTool:
			lines("● ", "  ", b.Lines)
			if b.More > 0 {
				w(pad + fmt.Sprintf("  … +%d lines)", b.More))
			}
		case KindDetail:
			lines("  ⎿  ", "     ", b.Lines)
		case agent.KindResult, agent.KindError:
			head, rest := "● ", "  "
			if b.Nested {
				head, rest = "  ⎿  ", "     "
			}
			if b.Err {
				head += "[error] "
			}
			lines(head, rest, b.Lines)
			if b.More > 0 {
				w(pad + rest + fmt.Sprintf("… +%d lines", b.More))
			}
		case agent.KindThinking:
			t := "✻ thinking"
			if b.Tokens > 0 {
				t += fmt.Sprintf(" (%d tokens)", b.Tokens)
			}
			w(pre + t)
		case agent.KindDone:
			lines("✻ ", "  ", b.Footer)
		}
	}
	return sb.String()
}
