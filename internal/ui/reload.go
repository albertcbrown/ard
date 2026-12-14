package ui

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/albertcbrown/ard/internal/snapshot"
)

// issuesLoopName is the controller loop that polls issues into the mirror.
const issuesLoopName = "mirror"

// reloadTimeout frees the R key when a refresh never reports back.
const reloadTimeout = 2 * time.Minute

// issueReload is a pending "reload issues from GitHub" request: when R was
// pressed and which issues were open then, for the (+added −removed) counts.
type issueReload struct {
	At   time.Time
	Open map[int]bool
}

// reloadKey handles R: wake the issues loop through run-now. The UI makes no
// GitHub call; it waits for the loop's next tick to end (see reloadCheck).
func (m *Model) reloadKey() tea.Cmd {
	if m.runNow == nil {
		return nil
	}
	now := m.clock()
	if p := m.reload; p != nil {
		if now.Sub(p.At) < reloadTimeout {
			m.setToast(fmt.Sprintf("already refreshing (started %ds ago)", int(now.Sub(p.At).Seconds())))
			return nil
		}
		m.reload = nil
	}
	open := map[int]bool{}
	for _, o := range m.snap.Open {
		open[o.Number] = true
	}
	m.reload = &issueReload{At: now, Open: open}
	m.setToast("refreshing issues from GitHub…")
	return m.runNowCmd("loop", issuesLoopName)
}

// reloadCheck looks at the issues loop's last tick in a new snapshot: one
// that ended after the press finishes the pending reload with a toast.
func (m *Model) reloadCheck(snap snapshot.Snapshot) {
	p := m.reload
	if p == nil {
		return
	}
	for _, t := range snap.Ticks {
		if t.Loop != issuesLoopName || t.Active || t.End.IsZero() || !t.End.After(p.At) || !t.Start.After(p.At) {
			continue
		}
		m.reload = nil
		if t.Err != "" {
			m.setToast("issue refresh failed: " + Clean(t.Err))
			return
		}
		added, removed := 0, 0
		seen := map[int]bool{}
		for _, o := range snap.Open {
			seen[o.Number] = true
			if !p.Open[o.Number] {
				added++
			}
		}
		for n := range p.Open {
			if !seen[n] {
				removed++
			}
		}
		m.setToast(fmt.Sprintf("issues refreshed: %d open (+%d −%d)", len(snap.Open), added, removed))
		return
	}
}
