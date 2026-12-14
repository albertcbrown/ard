package ui

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/agent"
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
	prev := ""          // kind of the previous rendered line group
	skipResult := false // the call's Detail already shows its outcome
	sawDone, header := false, false
	for i := range entries {
		e := &entries[i]
		seq = e.Seq
		flushEvents(e)
		for _, l := range e.Lines {
			if l.Kind != "plain" && l.Kind != "malformed" {
				sawDone, header = sawDone && l.Kind == "done", header && l.Kind == "done"
			}
			switch l.Kind {
			case "text":
				blank()
				block(" "+dot+" ", "   ", l.Text, id)
			case "tool":
				blank()
				in := l.Input
				if in == "" {
					in = l.Arg
				}
				lines, more := agent.HeadLines(in, transcriptToolLines)
				call := l.Tool + "(" + strings.Join(lines, "\n") + ")"
				if more > 0 {
					call = l.Tool + "(" + strings.Join(lines, "\n")
				}
				block(" "+dot+" ", "   ", call, id)
				if more > 0 {
					add("   " + dimStyle.Render(fmt.Sprintf("%s +%d lines)", ell, more)))
				}
				skipResult = l.Detail != ""
				if skipResult {
					add("   " + dimStyle.Render(elbow+"  "+Clean(l.Detail)))
				}
			case "result", "error":
				body := l.Body
				if body == "" {
					body = l.Text
				}
				isErr := l.Kind == "error"
				if skipResult && !isErr && prev == "tool" {
					skipResult = false
					break
				}
				skipResult = false
				st := id
				if isErr {
					st = errorStyle.Render
				}
				head, pad := "   "+elbow+"  ", "      "
				if prev != "tool" {
					blank()
					head, pad = " "+dot+" ", "   "
				}
				lines, more := agent.ResultPreview(body, transcriptResultLines)
				block(head, pad, strings.Join(lines, "\n"), st)
				if more > 0 {
					add(pad + dimStyle.Render(fmt.Sprintf("%s +%d lines", ell, more)))
				}
			case "thinking":
				if prev == "thinking" {
					continue
				}
				blank()
				t := think + " Thinking" + ell
				if l.Tokens > 0 {
					t += fmt.Sprintf(" (%d tokens)", l.Tokens)
				}
				add(" " + dimStyle.Render(t))
			case "done":
				blank()
				add(" " + dimStyle.Render(think+" "+Clean(l.Text)))
				sawDone = true
			case "plain", "malformed":
				if sawDone && !header {
					blank()
					add(" " + dimStyle.Render(rule+" controller output "+rule))
					header = true
				}
				txt, pad := l.Text, "   "
				head := " "
				if l.Kind == "malformed" {
					head, pad = " ? ", "   "
				}
				block(head, pad, txt, dimStyle.Render)
			default:
				continue // system and meta events show only in the raw view
			}
			prev = l.Kind
		}
	}
	seq = 0
	if k := len(entries); k > 0 {
		seq = entries[k-1].Seq
	}
	flushEvents(nil)
	return out, seqs
}
