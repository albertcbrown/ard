package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/albertcbrown/ard/internal/budget"
	"github.com/albertcbrown/ard/internal/snapshot"
)

func jobsSp(usd float64) snapshot.SpendPeriod { return snapshot.SpendPeriod{USD: usd, Any: true} }

func jobsModel(roles []snapshot.RoleSpend, jobs []snapshot.RoleJobs) Model {
	s := dashIdle()
	s.SessionFrom = s.TakenAt.Add(-time.Hour)
	s.Spend.Roles = roles
	s.SessionJobs = jobs
	return dashModel(120, 40, s)
}

func TestJobsRowsBands(t *testing.T) {
	one := []snapshot.RoleSpend{{Stage: "worker", Role: "engineer", Session: jobsSp(0.82), Last24h: jobsSp(2.9), Last7d: jobsSp(12.1), Last30d: jobsSp(40.2)}}
	var six []snapshot.RoleSpend
	for i := 0; i < 6; i++ {
		six = append(six, snapshot.RoleSpend{Stage: "worker", Role: fmt.Sprintf("r%d", i), Session: jobsSp(float64(6 - i)), Last24h: jobsSp(1)})
	}
	long := []snapshot.RoleSpend{{Stage: "a-very-long-stage", Role: "a-very-long-role-name", Session: jobsSp(1), Last24h: jobsSp(1)}}
	unpriced := []snapshot.RoleSpend{{Stage: "w", Role: "u", Session: snapshot.SpendPeriod{USD: 0.82, Unpriced: 1, Any: true}, Last24h: jobsSp(0)}}
	fails := []snapshot.RoleJobs{{Stage: "worker", Role: "engineer", Done: 3, Failed: 1}}
	for name, c := range map[string]struct {
		roles []snapshot.RoleSpend
		jobs  []snapshot.RoleJobs
	}{"none": {}, "one": {one, nil}, "six": {six, nil}, "long": {long, nil}, "unpriced": {unpriced, nil}, "failed": {one, fails}, "jobs-only": {nil, fails}} {
		for _, w := range []int{26, 41, 52} {
			for _, h := range []int{4, 10, 15} {
				t.Run(fmt.Sprintf("%s-%dx%d", name, w, h), func(t *testing.T) {
					rows := jobsRows(jobsModel(c.roles, c.jobs), w, h)
					if len(rows) > h {
						t.Errorf("%d rows, box has %d", len(rows), h)
					}
					for _, r := range rows {
						if ansi.StringWidth(r) > w {
							t.Errorf("row %q is wider than %d", ansi.Strip(r), w)
						}
					}
				})
			}
		}
	}
}

func TestJobsRowsContent(t *testing.T) {
	plain := func(rows []string) string { return ansi.Strip(strings.Join(rows, "\n")) }
	roles := []snapshot.RoleSpend{
		{Stage: "worker", Role: "engineer", Session: jobsSp(0.82), Last24h: jobsSp(2.9), Last7d: jobsSp(12.1), Last30d: jobsSp(40.2)},
		{Stage: "w", Role: "u", Session: snapshot.SpendPeriod{USD: 0.5, Unpriced: 1, Any: true}, Last24h: jobsSp(0)},
		{Stage: "triage", Role: "engineer", Last30d: jobsSp(3)},
	}
	jobs := []snapshot.RoleJobs{{Stage: "worker", Role: "engineer", Done: 3, Failed: 1}}
	m := jobsModel(roles, jobs)
	m.snap.Spend.CappedNow = []budget.Cap{{Scope: "role", Stage: "triage", Role: "engineer"}}
	out := plain(jobsRows(m, 52, 15))
	for _, want := range []string{"worker:engineer", "4 1!", "$0.82", "$0.50+", "$0.00", "$40.20", "running now: 0 (see Running)", "jobs = ended this session"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	lines := strings.Split(out, "\n")
	col := strings.Index(lines[0], "30d") + 3
	for _, l := range lines[1:4] { // the data rows end on the same column
		if len(l) != 0 && ansi.StringWidth(strings.TrimRight(l, " ")) != col && !strings.HasSuffix(strings.TrimRight(l, " "), "-") {
			t.Errorf("30d column misaligned: %q", l)
		}
	}
	// narrow band: only session and 24h, no jobs column
	if n := plain(jobsRows(m, 26, 15)); strings.Contains(n, "7d") || strings.Contains(n, "30d") || strings.Contains(n, "jobs") {
		t.Errorf("narrow band:\n%s", n)
	}
	// overflow folds into a count
	if f := plain(jobsRows(m, 52, 3)); !strings.Contains(f, "+2 more roles") {
		t.Errorf("fold:\n%s", f)
	}
	// unknown session start: no job counts
	m.snap.SessionFrom = time.Time{}
	if n := plain(jobsRows(m, 52, 15)); strings.Contains(n, "4 1!") {
		t.Errorf("counts shown without a session start:\n%s", n)
	}
}

func TestJobsTitleCount(t *testing.T) {
	s := dashBusy()
	if n := jobsTitleCount(s); n != 4+1+3+2 {
		t.Errorf("count %d", n)
	}
}
