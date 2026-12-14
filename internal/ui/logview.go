package ui

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/keymap"
)

// logViewport is the scroll state shared by the three log views: the view 3
// Log tab, the job page file view and the scanner page run log. Lines are
// identified by an entry sequence number (seqs[i] is the entry line i belongs
// to), not by their index, so with autoscroll off the position survives
// buffer trimming and tail replacement. The zero value follows the end.
type logViewport struct {
	off bool   // autoscroll is off: the position is the anchor
	set bool   // the anchor was taken; off without it means the top
	seq uint64 // entry sequence number of the top line
	sub int    // line offset inside that entry
	// hoff is the horizontal offset in cells; it applies only while lines are cut.
	hoff int
}

// wrapMode is the session-wide line wrap preference of the log views.
type wrapMode uint8

const (
	wrapMixed wrapMode = iota // thinking and text wrap, every other line is cut
	wrapOn                    // every line wraps
	wrapOff                   // every line is cut; left and right scroll sideways
)

// defaultWrap is the mode a session starts in.
const defaultWrap = wrapMixed

// logPrefs holds the preferences the three log views share for the session.
type logPrefs struct {
	wrap wrapMode
	full bool // full screen: the log takes the whole body
}

// wraps reports whether a line wraps; mixedWrap is the line's own default.
func (p logPrefs) wraps(mixedWrap bool) bool {
	switch p.wrap {
	case wrapOn:
		return true
	case wrapOff:
		return false
	}
	return mixedWrap
}

// toggleFull is the f key.
func (p *logPrefs) toggleFull() { p.full = !p.full }

// toggleWrap is the w key: the mix goes to on, then on and off alternate.
func (p *logPrefs) toggleWrap() {
	if p.wrap == wrapOn {
		p.wrap = wrapOff
	} else {
		p.wrap = wrapOn
	}
}

// hStep is the sideways scroll step in cells.
const hStep = 8

// scrollX moves the horizontal offset by d cells within 0..maxW.
func (v *logViewport) scrollX(d, maxW int) {
	v.hoff = min(max(v.hoff+d, 0), max(maxW, 0))
}

func (v *logViewport) resetX() { v.hoff = 0 }

// cutPad returns the cells off..off+w of the cleaned text s. A wide rune cut
// in half at either edge becomes a space so columns stay aligned.
func cutPad(s string, off, w int) string {
	if w <= 0 {
		return ""
	}
	off = max(off, 0)
	end := off + w
	var b strings.Builder
	pos := 0
	for _, r := range s {
		rw := ansi.StringWidth(string(r))
		if rw == 0 { // a combining mark follows its base
			if pos > off && pos <= end {
				b.WriteRune(r)
			}
			continue
		}
		start := pos
		pos += rw
		switch {
		case pos <= off:
		case start >= end:
			return b.String()
		case start < off:
			b.WriteString(strings.Repeat(" ", pos-off))
		case pos > end:
			b.WriteString(strings.Repeat(" ", end-start))
			return b.String()
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// maxTextW is the width of the widest line of ss.
func maxTextW(ss []string) int {
	n := 0
	for _, s := range ss {
		n = max(n, ansi.StringWidth(Clean(s)))
	}
	return n
}

// anchorIndex resolves the anchor to a line index in seqs.
func (v logViewport) anchorIndex(seqs []uint64) int {
	if !v.set {
		return 0
	}
	first := -1
	for i, s := range seqs {
		if s >= v.seq {
			first = i
			break
		}
	}
	if first < 0 {
		return len(seqs) // every entry is older than the anchor: the end
	}
	if seqs[first] != v.seq {
		return first // the anchored entry is gone: the next one
	}
	i := first
	for k := 0; k < v.sub && i+1 < len(seqs) && seqs[i+1] == v.seq; k++ {
		i++
	}
	return i
}

func bottomOf(n, rows int) int { return max(n-rows, 0) }

// top is the index of the first visible line.
func (v logViewport) top(seqs []uint64, rows int) int {
	bottom := bottomOf(len(seqs), rows)
	if !v.off {
		return bottom
	}
	return min(v.anchorIndex(seqs), bottom)
}

// setTop anchors the view at line idx and turns autoscroll off.
func (v *logViewport) setTop(seqs []uint64, idx int) {
	v.off, v.set = true, true
	if len(seqs) == 0 {
		v.seq, v.sub = 0, 0
		return
	}
	idx = min(max(idx, 0), len(seqs)-1)
	first := idx
	for first > 0 && seqs[first-1] == seqs[idx] {
		first--
	}
	v.seq, v.sub = seqs[idx], idx-first
}

// scrollBy moves the view by d lines. Scrolling up turns autoscroll off;
// reaching the bottom does not turn it on again.
func (v *logViewport) scrollBy(seqs []uint64, rows, d int) {
	cur := v.top(seqs, rows)
	next := min(max(cur+d, 0), bottomOf(len(seqs), rows))
	if !v.off && next == cur {
		return
	}
	if !v.off && d > 0 {
		return
	}
	v.setTop(seqs, next)
}

// handle applies a log scroll action; grows says the log can still grow
// (autoscroll applies). It reports whether the action was a log action.
func (v *logViewport) handle(act string, seqs []uint64, rows int, grows bool) bool {
	switch act {
	case "autoscroll":
		switch {
		case !grows:
		case v.off:
			v.off = false
		default:
			v.setTop(seqs, v.top(seqs, rows))
		}
	case "scroll_top":
		v.setTop(seqs, 0)
	case "scroll_bottom":
		if grows {
			v.off = false
		} else {
			v.setTop(seqs, bottomOf(len(seqs), rows))
		}
	case "scroll_up":
		v.scrollBy(seqs, rows, -1)
	case "scroll_down":
		v.scrollBy(seqs, rows, 1)
	case "scroll_page_up":
		v.scrollBy(seqs, rows, -max(rows-1, 1))
	case "scroll_page_down":
		v.scrollBy(seqs, rows, max(rows-1, 1))
	default:
		return false
	}
	return true
}

// indicator is the k9s-style state line. Items that are off are dim.
func (v logViewport) indicator(grows bool, p logPrefs, w int) string {
	item := func(name string, on bool) string {
		s, state := name+":", "Off"
		if on {
			return s + "On"
		}
		return dimStyle.Render(s + state)
	}
	wrap := item("Wrap", p.wrap == wrapOn)
	if p.wrap == wrapMixed {
		wrap = dimStyle.Render("Wrap:Mixed")
	}
	out := strings.Join([]string{item("Autoscroll", grows && !v.off), item("FullScreen", p.full), wrap}, "  ")
	return ansi.Truncate(out, max(w, 0), "")
}

// logAct is the log scroll action key triggers, or "".
func (m Model) logAct(key string) string {
	a := m.act(keymap.ScreenLog, key)
	switch a {
	case "autoscroll", "scroll_top", "scroll_bottom", "scroll_up", "scroll_down", "scroll_page_up", "scroll_page_down", "wrap", "full_screen", "scroll_left", "scroll_right", "filter", "search", "match_next", "match_prev", "mark":
		return a
	}
	return ""
}

// markerRow puts the state text on the left and the indicator on the right of
// one row of width w. The indicator is kept whole; the text gives way.
func markerRow(text string, ind string, w int) string {
	room := w - ansi.StringWidth(ind) - 2
	left := ""
	if room > 0 {
		left = dimStyle.Render(Trunc(text, room))
	}
	if left == "" {
		return ind
	}
	return joinEnds(left, ind, w)
}

// linesCache holds the rendered lines of a view, keyed by everything they
// depend on. It is a pointer on the Model so copies of the Model share it.
type linesCache struct {
	key    string
	lines  []string
	seqs   []uint64
	builds int
}

func (c *linesCache) get(key string, build func() ([]string, []uint64)) ([]string, []uint64) {
	if c == nil {
		return build()
	}
	if c.key != key || c.lines == nil {
		c.lines, c.seqs = build()
		if c.lines == nil {
			c.lines = []string{}
		}
		c.key = key
		c.builds++
	}
	return c.lines, c.seqs
}

// seqRange numbers lines 1..n, for views whose lines never reorder.
func seqRange(n int) []uint64 {
	out := make([]uint64, n)
	for i := range out {
		out[i] = uint64(i + 1)
	}
	return out
}

// hoffFor is the horizontal offset in effect: none while every line wraps.
func (m Model) hoffFor(v logViewport) int {
	if m.logPrefs.wrap == wrapOn {
		return 0
	}
	return v.hoff
}

// wrapAct applies the wrap and sideways actions to the view's viewport; maxW
// is the width of its widest line. It reports whether act was one of them.
func (m *Model) wrapAct(act string, v *logViewport, maxW func() int) bool {
	switch act {
	case "wrap":
		m.logPrefs.toggleWrap()
	case "full_screen":
		m.logPrefs.toggleFull()
	case "scroll_left":
		if m.logPrefs.wrap != wrapOn {
			v.scrollX(-hStep, 0+maxW())
		}
	case "scroll_right":
		if m.logPrefs.wrap != wrapOn {
			v.scrollX(hStep, maxW()-1)
		}
	default:
		return false
	}
	return true
}

// wrapPlain wraps each plain line to w cells, repeating its seq on the
// continuation lines. Text is cleaned first.
func wrapPlain(lines []string, seqs []uint64, w int, re *regexp.Regexp) ([]string, []uint64) {
	var out []string
	var oseq []uint64
	for i, l := range lines {
		for _, p := range strings.Split(ansi.Wrap(highlightLine(Clean(l), re), max(w, 1), ""), "\n") {
			out, oseq = append(out, p), append(oseq, seqs[i])
		}
	}
	return out, oseq
}

// sideLine cuts a plain line to w cells at the viewport offset; at offset 0
// it is Trunc, as before. Matches of re are styled after cleaning and before
// the cut, which keeps the styling (never Trunc or Clean on styled text).
func sideLine(l string, hoff, w int, re *regexp.Regexp) string {
	if re == nil {
		if hoff <= 0 {
			return Trunc(l, w)
		}
		return cutPad(Clean(l), hoff, w)
	}
	s := highlightLine(Clean(l), re)
	if hoff <= 0 {
		return ansi.Truncate(s, max(w, 0), "…")
	}
	return ansi.Cut(s, hoff, hoff+max(w, 0))
}

// viewLine is a plain line of a file or run log as drawn: wrapped lines carry
// their highlight already, the others are cut and highlighted here.
func (m Model) viewLine(l string, hoff, w int) string {
	if m.logPrefs.wrap == wrapOn {
		return ansi.Truncate(l, max(w, 0), "")
	}
	return sideLine(l, hoff, w, m.logFilter.re)
}

// maxMarks is how many marks a log keeps; the oldest is dropped first.
const maxMarks = 50

// logMarks are the marks of one live log: entry sequence numbers, ascending.
// They live outside the held entries (a fake entry would break mergeTail's
// overlap match) and are dropped when the job changes.
type logMarks []uint64

// add records a mark after entry seq. A repeat of the last mark is ignored.
// It reports whether a mark was added.
func (ms *logMarks) add(seq uint64) bool {
	if k := len(*ms); k > 0 && (*ms)[k-1] >= seq {
		return false
	}
	*ms = append(*ms, seq)
	if len(*ms) > maxMarks {
		*ms = append(logMarks(nil), (*ms)[len(*ms)-maxMarks:]...)
	}
	return true
}

// prune drops the marks of entries older than firstSeq, which were trimmed.
func (ms *logMarks) prune(firstSeq uint64) {
	i := 0
	for i < len(*ms) && (*ms)[i] < firstSeq {
		i++
	}
	if i > 0 {
		*ms = append(logMarks(nil), (*ms)[i:]...)
	}
}

// key is the marks as part of a cache key.
func (ms logMarks) key() string { return fmt.Sprint([]uint64(ms)) }

// markLine is the visible marker line for width w.
func markLine(w int, ascii bool) string {
	r := "─"
	if ascii {
		r = "-"
	}
	n := max(w-4-len(" mark "), 4)
	half := strings.Repeat(r, n/2)
	return " " + dimStyle.Render(half+" mark "+half)
}

// insertMarks puts a marker line after the last line of each marked entry.
// The marker carries the entry's seq, so seqs stays aligned with lines and
// the anchored position keeps working.
func insertMarks(lines []string, seqs []uint64, marks logMarks, w int, ascii bool) ([]string, []uint64) {
	if len(marks) == 0 {
		return lines, seqs
	}
	// A mark sits after the last line of its entry. When a filter hid that
	// entry, it moves to the nearest earlier visible entry, or to the top.
	at := map[uint64]bool{}
	top := false
	for _, mk := range marks {
		var best uint64
		for _, s := range seqs {
			if s != 0 && s <= mk && s > best {
				best = s
			}
		}
		if best == 0 {
			top = true
		} else {
			at[best] = true
		}
	}
	var out []string
	var oseq []uint64
	if top && len(lines) > 0 {
		out, oseq = append(out, markLine(w, ascii)), append(oseq, seqs[0])
	}
	for i, l := range lines {
		out, oseq = append(out, l), append(oseq, seqs[i])
		if at[seqs[i]] && seqs[i] != 0 && (i+1 == len(lines) || seqs[i+1] != seqs[i]) {
			out, oseq = append(out, markLine(w, ascii)), append(oseq, seqs[i])
		}
	}
	return out, oseq
}

// markKey is the m key: it marks the end of a live log, last being the
// sequence number of its newest entry.
func (m *Model) markKey(ms *logMarks, live bool, last uint64) {
	switch {
	case !live:
		m.setToast("marks are only for live logs")
	case last == 0:
		m.setToast("nothing to mark yet")
	default:
		ms.add(last)
	}
}
