package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/snapshot"
	"github.com/charmbracelet/x/ansi"
)

func TestAsOfLevel(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	iv := 30 * time.Second
	for _, c := range []struct {
		age  time.Duration
		want int
	}{{0, asOfOK}, {60 * time.Second, asOfOK}, {61 * time.Second, asOfYellow}, {90 * time.Second, asOfYellow}, {91 * time.Second, asOfRed}} {
		if got := asOfLevel(iv, now.Add(-c.age), now); got != c.want {
			t.Errorf("age %v: level %d, want %d", c.age, got, c.want)
		}
	}
	if asOfLevel(0, now.Add(-time.Hour), now) != asOfOK || asOfLevel(iv, time.Time{}, now) != asOfOK {
		t.Error("unknown interval or poll must not colour")
	}
}

func asOfSnap(age time.Duration, loaded bool) snapshot.Snapshot {
	taken := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	return snapshot.Snapshot{TakenAt: taken, OpenAsOf: taken.Add(-age), MirrorInterval: 30 * time.Second, IssuesLoaded: loaded}
}

func TestAsOfStampInEveryViewAndWidth(t *testing.T) {
	stamp := "as of " + tz().ShortSec(asOfSnap(5*time.Second, true).OpenAsOf)
	for view := 1; view <= 6; view++ {
		for _, w := range []int{60, 80, 120} {
			m := model(w, 30, asOfSnap(5*time.Second, true))
			m.view = view
			row := strings.Split(ansi.Strip(Render(m)), "\n")[1]
			if !strings.Contains(row, stamp) {
				t.Errorf("view %d width %d: row 2 %q lacks %q", view, w, row, stamp)
			}
		}
	}
	m := model(39, 30, asOfSnap(5*time.Second, true))
	if strings.Contains(ansi.Strip(Render(m)), "as of") {
		t.Error("stamp shown below 40 columns")
	}
}

func TestAsOfColours(t *testing.T) {
	for _, c := range []struct {
		age         time.Duration
		yellow, red bool
	}{{10 * time.Second, false, false}, {70 * time.Second, true, false}, {100 * time.Second, false, true}} {
		m := model(100, 30, asOfSnap(c.age, true))
		rights, level := asOfRights(m, 100)
		if len(rights) == 0 || (level == asOfYellow) != c.yellow || (level == asOfRed) != c.red {
			t.Errorf("age %v: level %d", c.age, level)
		}
	}
}

func TestLoadingUntilFirstListing(t *testing.T) {
	for view := 2; view <= 6; view++ {
		m := model(100, 30, asOfSnap(0, true))
		m.snap.IssuesLoaded = false
		m.view = view
		out := ansi.Strip(Render(m))
		if !strings.Contains(out, "loading") {
			t.Errorf("view %d shows no loading placeholder:\n%s", view, out)
		}
		m.snap.IssuesLoaded = true
		if strings.Contains(ansi.Strip(Render(m)), "loading") {
			t.Errorf("view %d still loading after the first listing", view)
		}
	}
}

func TestAsOfClaimsPausedWhenStale(t *testing.T) {
	for _, c := range []struct {
		w     int
		ascii bool
		want  string
	}{{120, false, "claims paused"}, {120, true, "- claims paused"}, {60, false, "claims paused"}} {
		s := asOfSnap(100*time.Second, true)
		s.MirrorStale = true
		m := model(c.w, 30, s)
		m.ascii = c.ascii
		if row := strings.Split(ansi.Strip(Render(m)), "\n")[1]; !strings.Contains(row, c.want) {
			t.Errorf("width %d ascii %v: row 2 %q lacks %q", c.w, c.ascii, row, c.want)
		}
	}
	s := asOfSnap(100*time.Second, true)
	if got := strings.Join(asOfCandidates(model(120, 30, s)), "|"); strings.Contains(got, "paused") {
		t.Errorf("fresh snapshot mentions pause: %s", got)
	}
	if rights, _ := asOfRights(model(39, 30, s), 39); rights != nil {
		t.Error("stamp shown below 40 columns")
	}
}
