package limits

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/agent"
)

func summarize(t *testing.T, five, week float64, fiveReset, weekReset time.Time) (Summary, bool) {
	t.Helper()
	b, _ := open(t, &fakeMeta{}, &clock{t0})
	ws := []agent.Window{
		{Type: "five_hour", Utilization: five, ResetsAt: fiveReset},
		{Type: "seven_day", Utilization: week, ResetsAt: weekReset},
	}
	if err := b.Observe(context.Background(), ws); err != nil {
		t.Fatal(err)
	}
	return b.Summarize(defaultPolicy)
}

func TestSummarizeEpisode(t *testing.T) {
	r5 := t0.Add(3 * time.Hour)
	wk := t0.Add(5 * 24 * time.Hour)
	s75, ok := summarize(t, 75, 10, r5, wk)
	if !ok || s75.Episode != "five_hour:"+itoa(r5) || s75.Percent != 75 {
		t.Fatalf("75%%: %+v %v", s75, ok)
	}
	s90, _ := summarize(t, 90, 10, r5, wk)
	if s90.Episode != s75.Episode || s90.Reason == s75.Reason {
		t.Errorf("escalation must keep the episode and change the reason: %+v vs %+v", s75, s90)
	}
	fr, _ := summarize(t, 0.9, 10, r5, wk)
	if fr.Percent != 90 {
		t.Errorf("fraction form percent = %v", fr.Percent)
	}
	both, _ := summarize(t, 80, 95, r5, wk)
	if both.Window != WindowFiveHour {
		t.Errorf("deciding window = %s", both.Window)
	}
	w, ok := summarize(t, 10, 95, r5, wk)
	if !ok || w.Episode != "seven_day:"+itoa(wk) {
		t.Errorf("weekly: %+v %v", w, ok)
	}
	if _, ok := summarize(t, 10, 10, r5, wk); ok {
		t.Error("low usage must not be an episode")
	}
	if _, ok := summarize(t, 80, 10, t0.Add(-time.Minute), wk); ok {
		t.Error("a reading past its reset must not count")
	}
	z, ok := summarize(t, 80, 10, time.Time{}, wk)
	if !ok || z.Episode != "five_hour:0" {
		t.Errorf("zero reset: %+v", z)
	}
}

func TestSummarizeWeeklyDayRolloverKeepsEpisode(t *testing.T) {
	wk := t0.Add(5 * 24 * time.Hour)
	a, ok1 := summarize(t, 10, 90, t0.Add(time.Hour), wk)
	b, _ := open(t, &fakeMeta{}, &clock{t0.Add(26 * time.Hour)})
	_ = b.Observe(context.Background(), []agent.Window{{Type: "seven_day", Utilization: 90, ResetsAt: wk}})
	c, ok2 := b.Summarize(defaultPolicy)
	if !ok1 || !ok2 || a.Episode != c.Episode {
		t.Errorf("episodes %q vs %q", a.Episode, c.Episode)
	}
}

func TestSummaryTextHasNoAt(t *testing.T) {
	s, _ := summarize(t, 80, 10, t0.Add(time.Hour), t0.Add(time.Hour))
	if got := s.Text(); !strings.Contains(got, "five-hour window at 80%") || strings.Contains(got, "@") {
		t.Errorf("text = %q", got)
	}
}

func itoa(t time.Time) string { return strconv.FormatInt(t.Unix(), 10) }
