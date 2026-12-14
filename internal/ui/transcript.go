package ui

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/agent"
	"github.com/albertcbrown/ard/internal/agent/transcript"
	"github.com/albertcbrown/ard/internal/timefmt"
)

// logMode is how an agent log is shown. The view key cycles the modes.
type logMode int

// The log modes: transcript is the default.
const (
	modeTranscript logMode = iota
	modeParsed
	modeRaw
)

func (m logMode) String() string {
	switch m {
	case modeParsed:
		return "parsed"
	case modeRaw:
		return "raw"
	}
	return "transcript"
}

func (m logMode) next() logMode { return (m + 1) % 3 }

// errorStyle marks a failed tool call.
var errorStyle = warnStyle

// Preview caps of the transcript.
const (
	transcriptToolLines   = 5
	transcriptResultLines = 4
)

// transcriptLines renders agent entries like a Claude Code session: full
// wrapped text, one block per tool call with a result preview, collapsed
// thinking, a footer and a labelled section for controller output. events are
// timeline rows placed before the first entry that is newer. Every line
// carries the sequence number of its entry.
func transcriptLines(events []logItem, entries []logEntry, trimmed bool, w int, ascii bool) ([]string, []uint64) {
	return transcriptLinesF(events, entries, trimmed, w, ascii, nil)
}

// transcriptLinesF is transcriptLines with the matches of re highlighted.
func transcriptLinesF(events []logItem, entries []logEntry, trimmed bool, w int, ascii bool, re *regexp.Regexp) ([]string, []uint64) {
	dot, elbow, think, ell, rule := "●", "⎿", "✻", "…", "──"
	if ascii {
		dot, elbow, think, ell, rule = "*", "|_", "*", "...", "--"
	}
	var out []string
	var seqs []uint64
	var seq uint64
	add := func(l string) { out, seqs = append(out, l), append(seqs, seq) }
	if trimmed {
		seq = 0
		add(" " + dimStyle.Render("earlier output trimmed"))
	}
	tw := max(w-6, 8)
	blank := func() {
		if len(out) > 0 && out[len(out)-1] != "" {
			add("")
		}
	}
	// block writes text wrapped, the first line after head, the rest after pad.
	block := func(head, pad, text string, style func(...string) string) {
		for i, para := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
			para = highlightLine(Clean(strings.TrimRight(para, " \t\r")), re)
			for j, l := range strings.Split(ansi.Wrap(para, tw, ""), "\n") {
				if i == 0 && j == 0 {
					add(head + style(l))
				} else {
					add(pad + style(l))
				}
			}
		}
	}
	id := func(s ...string) string { return strings.Join(s, "") }
	ei := 0
	flushEvents := func(e *logEntry) {
		for ei < len(events) && (e == nil || !events[ei].t.After(e.At)) {
			it := events[ei]
			ts := "        "
			if !it.t.IsZero() {
				ts = timefmt.Current().ShortSec(it.t)
			}
			add(" " + dimStyle.Render(Trunc(ts+"  · "+Clean(strings.TrimSpace(it.label+" "+it.text)), max(w-2, 4))))
			ei++
		}
	}
	bld := transcript.NewBuilder(transcript.Options{ResultLines: transcriptResultLines, ToolLines: transcriptToolLines})
	const stampW = 10 // "HH:MM:SS" and two spaces
	for i := range entries {
		e := &entries[i]
		seq = e.Seq
		flushEvents(e)
		te := transcript.Entry{Seq: e.Seq, Raw: e.Raw, At: e.At}
		for _, l := range e.Lines {
			te.Lines = append(te.Lines, agent.DisplayLine{Kind: agent.LineKind(l.Kind), Time: l.Time, Text: l.Text,
				Tool: l.Tool, Arg: l.Arg, Input: l.Input, Detail: l.Detail, Body: l.Body, Tokens: l.Tokens})
		}
		for _, b := range bld.Add(te) {
			if b.Gap {
				blank()
			}
			stamp := strings.Repeat(" ", stampW)
			if !b.Time.IsZero() {
				stamp = dimStyle.Render(timefmt.Current().ShortSec(b.Time)) + "  "
			}
			sp := strings.Repeat(" ", stampW)
			tw = max(w-6-stampW, 8)
			text := strings.Join(b.Lines, "\n")
			switch b.Kind {
			case agent.KindText:
				block(" "+stamp+dot+" ", "   "+sp, text, id)
			case agent.KindTool:
				block(" "+stamp+dot+" ", "   "+sp, text, id)
				if b.More > 0 {
					add("   " + sp + dimStyle.Render(fmt.Sprintf("%s +%d lines)", ell, b.More)))
				}
			case transcript.KindDetail:
				add("   " + sp + dimStyle.Render(elbow+"  "+Clean(text)))
			case agent.KindResult, agent.KindError:
				st := id
				if b.Err {
					st = errorStyle.Render
				}
				head, pad := "   "+sp+elbow+"  ", "      "+sp
				if !b.Nested {
					head, pad = " "+stamp+dot+" ", "   "+sp
				}
				block(head, pad, text, st)
				if b.More > 0 {
					add(pad + dimStyle.Render(fmt.Sprintf("%s +%d lines", ell, b.More)))
				}
			case agent.KindThinking:
				t := think + " Thinking" + ell
				if b.Tokens > 0 {
					t += fmt.Sprintf(" (%d tokens)", b.Tokens)
				}
				add(" " + stamp + dimStyle.Render(t))
			case agent.KindDone:
				add(" " + stamp + dimStyle.Render(think+" "+Clean(text)))
			case transcript.KindHeader:
				add(" " + sp + dimStyle.Render(rule+" "+text+" "+rule))
			case agent.KindPlain, agent.KindMalformed:
				head, pad := " "+sp, "   "+sp
				if b.Kind == agent.KindMalformed {
					head = " " + sp + "? "
				}
				block(head, pad, text, dimStyle.Render)
			}
		}
	}
	seq = 0
	if k := len(entries); k > 0 {
		seq = entries[k-1].Seq
	}
	flushEvents(nil)
	return out, seqs
}
