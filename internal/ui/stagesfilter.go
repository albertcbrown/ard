package ui

import (
	"strconv"
	"strings"

	"github.com/albertcbrown/ard/internal/labels"
)

// stageFilter is the set of issues view 2 shows.
type stageFilter int

// The filters, in the order f cycles them.
const (
	fltArd stageFilter = iota
	fltWorkable
	fltOpen
	fltAll
	fltCount
)

var filterNames = [fltCount]string{"ard", "workable", "open", "all"}

func (f stageFilter) String() string {
	if f < 0 || f >= fltCount {
		return filterNames[0]
	}
	return filterNames[f]
}

func (f stageFilter) next() stageFilter { return (f + 1) % fltCount }
func (f stageFilter) prev() stageFilter { return (f + fltCount - 1) % fltCount }

// filterHelp says what each filter covers.
const filterHelp = "ard: open issues with an ard: label; workable: ard can pick these up (labels only, not a promise); open, all: open issues ard has seen"

// filterCards narrows the columns to filter f and search query q. Cards with
// no issue (slot and PR-hold cards) stay under every filter. A card whose
// issue is not in the open cache (a job that ended today) counts as ard's.
func filterCards(cols [stageCount]stageCol, f stageFilter, q string, requireApproval bool) [stageCount]stageCol {
	var out [stageCount]stageCol
	for i, c := range cols {
		out[i] = c
		out[i].Cards = nil
		for _, cd := range c.Cards {
			if keepCard(cd, f, requireApproval) && matchCard(cd, q) {
				out[i].Cards = append(out[i].Cards, cd)
			}
		}
	}
	return out
}

func keepCard(c stageCard, f stageFilter, requireApproval bool) bool {
	if c.Issue <= 0 {
		return true
	}
	switch f {
	case fltArd:
		return !c.Known || labels.HasArd(c.Labels)
	case fltWorkable:
		if !c.Known {
			return c.Running
		}
		return labels.Workable(c.Labels, requireApproval, c.Running)
	}
	return true
}

// matchCard reports whether c matches query q: a prefix of the issue number
// (a leading # is optional) or a case-insensitive substring of the cleaned title.
func matchCard(c stageCard, q string) bool {
	q = strings.TrimSpace(Clean(q))
	if q == "" {
		return true
	}
	if n, ok := strings.CutPrefix(q, "#"); ok {
		q = n
	}
	if q == "" {
		return true
	}
	if c.Issue > 0 && strings.HasPrefix(strconv.Itoa(c.Issue), q) {
		return true
	}
	return strings.Contains(strings.ToLower(Clean(c.Title)), strings.ToLower(q))
}

// addUnlabelled puts open issues without an ard: label that no card shows in
// the Intake column, for the open and all filters.
func addUnlabelled(cols *[stageCount]stageCol, open []unlabelled) {
	shown := map[int]bool{}
	for _, c := range cols {
		for _, cd := range c.Cards {
			shown[cd.Issue] = true
		}
	}
	for _, o := range open {
		if shown[o.n] || labels.HasArd(o.labels) {
			continue
		}
		cols[stIntake].Cards = append(cols[stIntake].Cards, stageCard{Issue: o.n, Mark: '~', State: "no ard label", Title: o.title,
			Progress: -1, Labels: o.labels, Known: true, Why: "no ard: label; ard ignores it"})
	}
}

type unlabelled struct {
	n      int
	title  string
	labels []string
}

// stageCols is view 2's columns after the active filter and search.
func (m Model) stageCols() [stageCount]stageCol {
	cols := buildStages(m.snap, m.clock())
	if m.filter == fltOpen || m.filter == fltAll {
		var u []unlabelled
		for _, o := range m.snap.Open {
			u = append(u, unlabelled{o.Number, o.Title, o.Labels})
		}
		addUnlabelled(&cols, u)
	}
	return filterCards(cols, m.filter, m.search, m.snap.RequireApproval)
}

// cardTotal counts the cards across the columns.
func cardTotal(cols [stageCount]stageCol) int {
	n := 0
	for _, c := range cols {
		n += len(c.Cards)
	}
	return n
}

// searchKey handles a key while the search line is open. It takes every key.
func (m *Model) searchKey(key string, text string) {
	switch key {
	case "enter":
		m.searching = false
	case "esc":
		m.searching, m.search = false, ""
	case "backspace":
		if r := []rune(m.search); len(r) > 0 {
			m.search = string(r[:len(r)-1])
		}
	default:
		if t := []rune(text); len(t) == 1 && t[0] >= 0x20 && t[0] != 0x7f {
			m.search += Clean(text)
		}
	}
	m.reselect()
}
