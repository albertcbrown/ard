package timefmt

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func loc(t *testing.T, n string) *time.Location {
	t.Helper()
	l, err := time.LoadLocation(n)
	if err != nil {
		t.Skipf("no tzdata: %v", err)
	}
	return l
}

func TestResolve(t *testing.T) {
	la := loc(t, "America/Los_Angeles")
	tests := []struct {
		name, env, cfg string
		local          *time.Location
		src, zone, err string
	}{
		{"env wins", "Europe/Berlin", "UTC", la, SourceEnv, "Europe/Berlin", ""},
		{"config", "", "Europe/Berlin", la, SourceConfig, "Europe/Berlin", ""},
		{"bad config", "", "Nope/Zone", la, "", "", "display.timezone"},
		{"bad env", "Nope/Zone", "", la, "", "", "ARD_TIMEZONE"},
		{"system", "", "", la, SourceSystem, "America/Los_Angeles", ""},
		{"utc local", "", "", time.UTC, SourceFallback, "UTC", ""},
		{"nil local", "", "", nil, SourceFallback, "UTC", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			z, err := Resolve(tc.env, tc.cfg, tc.local)
			if tc.err != "" {
				if err == nil || !strings.Contains(err.Error(), tc.err) {
					t.Fatalf("err = %v, want %q", err, tc.err)
				}
				return
			}
			if err != nil || z.Source != tc.src || z.Name() != tc.zone {
				t.Fatalf("got %+v %v, want %s %s", z, err, tc.src, tc.zone)
			}
		})
	}
}

func TestFormatDST(t *testing.T) {
	z := Zone{Loc: loc(t, "America/Los_Angeles")}
	spring := time.Date(2026, 3, 8, 12, 0, 0, 0, time.UTC)
	fall := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		at   time.Time
		abbr string
		hrs  time.Duration
	}{{spring, "PDT", 23}, {fall, "PST", 25}} {
		if got := z.Abbr(c.at); got != c.abbr {
			t.Errorf("abbr %v = %s", c.at, got)
		}
		ds := z.DayStart(c.at)
		if ds.Hour() != 0 || ds.Minute() != 0 {
			t.Errorf("DayStart %v", ds)
		}
		if d := z.NextDayStart(c.at).Sub(ds); d != c.hrs*time.Hour {
			t.Errorf("day length %v, want %dh", d, c.hrs)
		}
	}
	if got := z.Abbr(time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)); got != "PST" {
		t.Errorf("march 1 abbr %s", got)
	}
	at := time.Date(2026, 1, 2, 7, 30, 0, 0, time.UTC)
	if got := z.DateTime(at); got != "2026-01-01 23:30 PST" {
		t.Errorf("DateTime = %q", got)
	}
	var zero Zone
	if got := zero.Clock(at); got != "07:30 UTC" {
		t.Errorf("zero zone Clock = %q", got)
	}
	if got := (Zone{Loc: loc(t, "Europe/Berlin")}).Short(at); got != "08:30" {
		t.Errorf("berlin = %q", got)
	}
}

func TestLogReplaceAttr(t *testing.T) {
	z := Zone{Loc: loc(t, "America/Los_Angeles")}
	var buf bytes.Buffer
	l := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{ReplaceAttr: LogReplaceAttr(z)}))
	l.Info("x")
	if !strings.Contains(buf.String(), "time=") || !(strings.Contains(buf.String(), "-08:00") || strings.Contains(buf.String(), "-07:00")) {
		t.Fatalf("got %q", buf.String())
	}
}

func TestSetCurrent(t *testing.T) {
	t.Cleanup(func() { Set(Zone{}) })
	Set(Zone{Loc: time.FixedZone("X", 3600), Source: SourceEnv})
	if Current().Name() != "X" {
		t.Fatal("Current not set")
	}
}
