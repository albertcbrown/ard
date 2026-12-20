package ui

import (
	"fmt"
	"regexp"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/rivo/uniseg"
)

// maxFilterRunes caps a filter pattern, as view 6's search is capped.
const maxFilterRunes = 200

// filterMode says what an active pattern does to the log.
type filterMode uint8

const (
	filterHide filterMode = iota // lines that do not match are hidden
	filterMark                   // every line stays; matches are highlighted
)

// logFilter is the filter and search state the three log views share for the
// session. The zero value is no filter and no input.
type logFilter struct {
	typing bool       // the input is open: it takes every key
	input  string     // the pattern being typed
	tmode  filterMode // the mode the input will set
	mode   filterMode
	pat    string // the kept pattern
	re     *regexp.Regexp
	err    string // the last compile error, cleaned; the old filter stays
}

// matchStyle highlights a match.
var matchStyle = lipgloss.NewStyle().Bold(true).Reverse(true)

// hlOpen is the escape sequence matchStyle starts a match with.
var hlOpen = strings.SplitN(matchStyle.Render("x"), "x", 2)[0]

// compileFilter cleans, caps and compiles a pattern, case-insensitively. An
// empty pattern gives (nil, ""); a bad one gives a cleaned error message.
func compileFilter(s string) (*regexp.Regexp, string) {
	s = capRunes(Clean(s), maxFilterRunes)
	if s == "" {
		return nil, ""
	}
	re, err := regexp.Compile("(?i)" + s)
	if err != nil {
		return nil, capRunes(Clean(err.Error()), maxFilterRunes)
	}
	return re, ""
}

func capRunes(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// start opens the input for mode md, holding the kept pattern.
func (f *logFilter) start(md filterMode) {
	f.typing, f.tmode, f.input = true, md, f.pat
}

// active reports whether a pattern is kept.
func (f logFilter) active() bool { return f.re != nil }

// hides reports whether non-matching lines are dropped.
func (f logFilter) hides() bool { return f.re != nil && f.mode == filterHide }

// clear drops the kept pattern and any error.
func (f *logFilter) clear() { *f = logFilter{} }

// cacheKey is what the filter adds to a line cache key.
func (f logFilter) cacheKey() string { return fmt.Sprint(f.pat, "|", f.mode) }

// key handles a key while the input is open.
func (f *logFilter) key(k tea.KeyPressMsg) {
	switch key := k.String(); key {
	case "enter":
		f.typing = false
		if strings.TrimSpace(f.input) == "" {
			f.pat, f.re, f.err = "", nil, ""
			return
		}
		re, msg := compileFilter(f.input)
		if msg != "" {
			f.err = msg // the old filter stays
			return
		}
		f.re, f.err, f.mode = re, "", f.tmode
		f.pat = capRunes(Clean(f.input), maxFilterRunes)
	case "esc":
		f.typing, f.input = false, ""
	case "tab":
		f.tmode = 1 - f.tmode
	case "backspace":
		if r := []rune(f.input); len(r) > 0 {
			f.input = string(r[:len(r)-1])
		}
	default:
		if k.Text != "" {
			f.input = capRunes(f.input+Clean(k.Text), maxFilterRunes)
		}
	}
}

// label is the text shown beside the footer: the input while typing, else the
// kept pattern or the last error.
func (f logFilter) label() string {
	name := func(md filterMode) string {
		if md == filterMark {
			return "search: "
		}
		return "/"
	}
	switch {
	case f.typing:
		return name(f.tmode) + f.input + "▏"
	case f.err != "":
		return "bad pattern: " + f.err
	case f.re != nil:
		return name(f.mode) + f.pat
	}
	return ""
}

// highlightLine styles the matches of re in the cleaned text s. Empty matches
// are skipped and a match is widened to whole grapheme clusters.
func highlightLine(s string, re *regexp.Regexp) string {
	if re == nil {
		return s
	}
	locs := re.FindAllStringIndex(s, -1)
	var b strings.Builder
	pos, any := 0, false
	var bounds []int // grapheme cluster starts, built on the first match
	for _, loc := range locs {
		a, e := loc[0], loc[1]
		if a == e {
			continue
		}
		if !any {
			any = true
			g := uniseg.NewGraphemes(s)
			for g.Next() {
				st, _ := g.Positions()
				bounds = append(bounds, st)
			}
			bounds = append(bounds, len(s))
		}
		a, e = snapDown(bounds, a), snapUp(bounds, e)
		if a < pos {
			a = pos
		}
		if e <= a {
			continue
		}
		b.WriteString(s[pos:a])
		b.WriteString(matchStyle.Render(s[a:e]))
		pos = e
	}
	if !any {
		return s
	}
	b.WriteString(s[pos:])
	return b.String()
}

// snapDown moves i back to the nearest boundary at or before it.
func snapDown(bounds []int, i int) int {
	r := bounds[0]
	for _, b := range bounds {
		if b > i {
			break
		}
		r = b
	}
	return r
}

// snapUp moves i forward to the nearest boundary at or after it.
func snapUp(bounds []int, i int) int {
	for _, b := range bounds {
		if b >= i {
			return b
		}
	}
	return bounds[len(bounds)-1]
}

// textMatches reports whether any of the strings matches; the strings are cleaned first.
func textMatches(re *regexp.Regexp, ss ...string) bool {
	for _, s := range ss {
		if re.MatchString(Clean(s)) {
			return true
		}
	}
	return false
}

// keepMatching drops the plain lines that do not match, with their seqs.
func keepMatching(lines []string, seqs []uint64, re *regexp.Regexp) ([]string, []uint64) {
	out, oseq := []string{}, []uint64{}
	for i, l := range lines {
		if textMatches(re, l) {
			out, oseq = append(out, l), append(oseq, seqs[i])
		}
	}
	return out, oseq
}

// keepStyledMatching is keepMatching for lines that are already rendered:
// the styling is stripped to match, the line is kept as it is.
func keepStyledMatching(lines []string, seqs []uint64, re *regexp.Regexp) ([]string, []uint64) {
	out, oseq := []string{}, []uint64{}
	for i, l := range lines {
		if re.MatchString(ansi.Strip(l)) {
			out, oseq = append(out, l), append(oseq, seqs[i])
		}
	}
	return out, oseq
}

// matchLines are the indexes of the lines holding a match. Styled lines were
// highlighted when rendered; plain ones are matched here.
func matchLines(lines []string, re *regexp.Regexp, styled bool) []int {
	var out []int
	for i, l := range lines {
		if styled && strings.Contains(l, hlOpen) || !styled && textMatches(re, l) {
			out = append(out, i)
		}
	}
	return out
}

// jumpMatch moves the viewport to the next (d>0) or previous match relative
// to the top line, wrapping around. It does nothing without a match.
func (v *logViewport) jumpMatch(lines []string, seqs []uint64, rows, d int, re *regexp.Regexp, styled bool) {
	if re == nil {
		return
	}
	ms := matchLines(lines, re, styled)
	if len(ms) == 0 {
		return
	}
	top := v.top(seqs, rows)
	pick := ms[0]
	if d > 0 {
		for _, i := range ms {
			if i > top {
				pick = i
				break
			}
		}
	} else {
		pick = ms[len(ms)-1]
		for j := len(ms) - 1; j >= 0; j-- {
			if ms[j] < top {
				pick = ms[j]
				break
			}
		}
	}
	v.setTop(seqs, pick)
}

// filterAct handles the filter actions of a log view. It reports whether act
// was one; the match jumps need the view's lines.
func (m *Model) filterAct(act string, v *logViewport, lines func() ([]string, []uint64), rows int, styled bool) bool {
	switch act {
	case "filter":
		m.logFilter.start(filterHide)
	case "search":
		m.logFilter.start(filterMark)
	case "match_next", "match_prev":
		l, s := lines()
		d := 1
		if act == "match_prev" {
			d = -1
		}
		v.jumpMatch(l, s, rows, d, m.logFilter.re, styled)
	default:
		return false
	}
	return true
}

// logShowing says a log view is on screen, so the filter input may be open.
func (m Model) logShowing() bool {
	if m.help || m.cfgScreen || m.confirmQuit {
		return false
	}
	return m.logActive() || (m.jobPage && m.jobView) || (m.scPage && m.scLog) || m.ctlLog
}

// filterBack is the esc step that clears an active filter; it reports whether
// it did.
func (m *Model) filterBack() bool {
	if m.logFilter.active() || m.logFilter.err != "" {
		m.logFilter.clear()
		return true
	}
	return false
}

// footerFilter is the filter text shown beside the footer, or "".
func (m Model) footerFilter(w int) string {
	l := m.logFilter.label()
	if l == "" || !m.logShowing() {
		return ""
	}
	return Trunc(l, max(w, 1))
}
