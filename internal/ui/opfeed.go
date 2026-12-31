package ui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// FeedRecord is one cleaned operator feed record the pane shows: a shown or
// wake record, never a silent one. Text is untrusted and passes through
// Clean on display.
type FeedRecord struct {
	Time  time.Time
	Issue int // 0 = none
	Text  string
}

// FeedSource delivers feed records to the pane. The channel is read until it
// closes.
type FeedSource interface {
	Feed() <-chan FeedRecord
}

// feedJoin is how long after a line's first record another record of the same
// issue still joins that line.
const (
	feedJoin     = 30 * time.Second
	feedMaxLines = 200
	feedMaxItems = 3
)

type feedMsg FeedRecord

type feedItem struct {
	text  string
	count int
}

type feedLine struct {
	first   time.Time
	issue   int
	records int
	items   []feedItem // distinct, oldest first
}

// feedState is shared by Model copies. The history starts empty on each
// serve start; nothing reads events.jsonl back.
type feedState struct {
	src   FeedSource
	lines []feedLine
}

// WithFeed shows the operator feed in the pane as dim, batched lines.
func (m Model) WithFeed(src FeedSource) Model {
	if src != nil {
		m.feed = &feedState{src: src}
	}
	return m
}

// waitFeed waits for the next feed record.
func (m Model) waitFeed() tea.Cmd {
	if m.feed == nil {
		return nil
	}
	ch := m.feed.src.Feed()
	return func() tea.Msg {
		r, ok := <-ch
		if !ok {
			return nil
		}
		return feedMsg(r)
	}
}

func (f *feedState) add(r FeedRecord) {
	text := Clean(r.Text)
	for i := len(f.lines) - 1; i >= 0; i-- {
		l := &f.lines[i]
		if l.issue != r.Issue {
			continue
		}
		if d := r.Time.Sub(l.first); d >= -feedJoin && d <= feedJoin {
			if d < 0 {
				l.first = r.Time
			}
			l.records++
			for j := range l.items {
				if l.items[j].text == text {
					l.items[j].count++
					return
				}
			}
			l.items = append(l.items, feedItem{text, 1})
			return
		}
		break
	}
	f.lines = append(f.lines, feedLine{first: r.Time, issue: r.Issue, records: 1, items: []feedItem{{text, 1}}})
	if len(f.lines) > feedMaxLines {
		f.lines = f.lines[len(f.lines)-feedMaxLines:]
	}
}

// feedText renders l without time and issue: "item" or "N events: a · b".
func feedText(l feedLine, ascii bool) string {
	sep, times := glyph(ascii, " · ", " | "), glyph(ascii, "×", "x")
	var parts []string
	shown := 0
	for i, it := range l.items {
		if i == feedMaxItems {
			break
		}
		s := it.text
		if it.count > 1 {
			s += fmt.Sprintf(" %s%d", times, it.count)
		}
		parts = append(parts, s)
		shown += it.count
	}
	if more := l.records - shown; more > 0 {
		parts = append(parts, fmt.Sprintf("+%d more", more))
	}
	body := strings.Join(parts, sep)
	if l.records == 1 {
		return body
	}
	return fmt.Sprintf("%d events: %s", l.records, body)
}

// feedRows renders the lines, wrapped to w with a hanging indent, in dim.
func (m Model) feedRows(w int) []string {
	if m.feed == nil {
		return nil
	}
	var out []string
	for _, l := range m.feed.lines {
		head := tz().Short(l.first) + "  "
		if l.issue > 0 {
			head += fmt.Sprintf("#%d  ", l.issue)
		}
		indent := strings.Repeat(" ", ansi.StringWidth(head))
		wrapped := strings.Split(ansi.Wrap(feedText(l, m.ascii), max(w-len(indent), 1), " "), "\n")
		for i, s := range wrapped {
			p := indent
			if i == 0 {
				p = head
			}
			out = append(out, dimStyle.Render(Trunc(p+s, w)))
		}
	}
	return out
}
