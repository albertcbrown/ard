package ui

import (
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
// FullScreen and Wrap are always off until their parts land.
func (v logViewport) indicator(grows bool, w int) string {
	item := func(name string, on bool) string {
		s, state := name+":", "Off"
		if on {
			return s + "On"
		}
		return dimStyle.Render(s + state)
	}
	out := strings.Join([]string{item("Autoscroll", grows && !v.off), item("FullScreen", false), item("Wrap", false)}, "  ")
	return ansi.Truncate(out, max(w, 0), "")
}

// logAct is the log scroll action key triggers, or "".
func (m Model) logAct(key string) string {
	a := m.act(keymap.ScreenLog, key)
	switch a {
	case "autoscroll", "scroll_top", "scroll_bottom", "scroll_up", "scroll_down", "scroll_page_up", "scroll_page_down":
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
