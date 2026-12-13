package budget

import (
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/pool"
	"github.com/albertcbrown/ard/internal/state"
	"github.com/albertcbrown/ard/internal/timefmt"
)

// The budget day is the local day in the display zone, so a cap clears at
// local midnight, not 00:00 UTC; DST days are 23 or 25 hours long.
func TestBudgetDayFollowsDisplayZone(t *testing.T) {
	la, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		t.Skip(err)
	}
	timefmt.Set(timefmt.Zone{Loc: la, Source: timefmt.SourceEnv})
	t.Cleanup(func() { timefmt.Set(timefmt.Zone{}) })

	r := &fakeReader{repo: state.Spend{USD: 50}}
	g, _, now := setup(r)
	// 23:59 UTC on 2026-03-04 is 15:59 PST on the same local day.
	if d, why := g.Denied(cand(pool.ClassWorker, "free")); !d || !strings.Contains(why, "(PST)") {
		t.Errorf("denied = %v, %q", d, why)
	}
	if want := time.Date(2026, 3, 4, 0, 0, 0, 0, la); !r.since.Equal(want) {
		t.Errorf("day start = %v, want %v", r.since, want)
	}
	// 07:30 UTC on 03-05 is 23:30 PST on 03-04: still the same budget day.
	*now = time.Date(2026, 3, 5, 7, 30, 0, 0, time.UTC)
	g.Denied(cand(pool.ClassWorker, "free"))
	if want := time.Date(2026, 3, 4, 0, 0, 0, 0, la); !r.since.Equal(want) {
		t.Errorf("23:30 PST day start = %v, want %v", r.since, want)
	}
	// Spring-forward day is 23 h long.
	z := timefmt.Current()
	d := time.Date(2026, 3, 8, 12, 0, 0, 0, time.UTC)
	if got := z.NextDayStart(d).Sub(z.DayStart(d)); got != 23*time.Hour {
		t.Errorf("DST day = %v", got)
	}
	if got := Render(Cap{Scope: "repo"}, "2026-03-04"); !strings.Contains(got, "(PST)") || !strings.Contains(got, "00:00 PST") {
		t.Errorf("render lacks zone:\n%s", got)
	}
}
