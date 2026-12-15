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
	if !strings.Contains(buf.String(), "time=") || (!strings.Contains(buf.String(), "-08:00") && !strings.Contains(buf.String(), "-07:00")) {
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

func TestClockSec(t *testing.T) {
	la := Zone{Loc: loc(t, "America/Los_Angeles")}
	tests := []struct {
		name string
		z    Zone
		in   time.Time
		want string
	}{
		{"winter", la, time.Date(2026, 1, 15, 20, 4, 5, 0, time.UTC), "12:04:05 PST"},
		{"summer", la, time.Date(2026, 7, 15, 20, 4, 5, 0, time.UTC), "13:04:05 PDT"},
		{"zero zone", Zone{}, time.Date(2026, 1, 15, 20, 4, 5, 0, time.UTC), "20:04:05 UTC"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.z.ClockSec(tc.in); got != tc.want {
				t.Fatalf("ClockSec = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestIsSet(t *testing.T) {
	old := current.Load()
	t.Cleanup(func() { current.Store(old) })
	current.Store(nil)
	if IsSet() {
		t.Fatal("IsSet = true before Set")
	}
	Set(Zone{})
	if !IsSet() {
		t.Fatal("IsSet = false after Set")
	}
}

func TestLogReplaceAttrCurrent(t *testing.T) {
	old := current.Load()
	t.Cleanup(func() { current.Store(old) })
	current.Store(nil)

	ts := time.Date(2026, 1, 15, 20, 4, 5, 0, time.UTC)
	fn := LogReplaceAttrCurrent()

	got := fn(nil, slog.Time(slog.TimeKey, ts)).Value.Time()
	if got.Location() != time.UTC {
		t.Fatalf("unset: location = %v, want UTC", got.Location())
	}

	// The func was built before Set and must follow it.
	Set(Zone{Loc: time.FixedZone("X", 3600)})
	got = fn(nil, slog.Time(slog.TimeKey, ts)).Value.Time()
	if s := got.Format("15:04 MST"); s != "21:04 X" {
		t.Fatalf("set: time = %q, want %q", s, "21:04 X")
	}

	other := slog.String("msg", "hi")
	if a := fn(nil, other); !a.Equal(other) {
		t.Fatalf("non-time attr changed: %v", a)
	}
	grouped := slog.Time(slog.TimeKey, ts)
	if a := fn([]string{"g"}, grouped); a.Value.Time().Location() != time.UTC {
		t.Fatalf("grouped attr converted: %v", a)
	}
}

func TestDateTimeSecDay(t *testing.T) {
	la := Zone{Loc: loc(t, "America/Los_Angeles")}
	tests := []struct {
		name     string
		z        Zone
		in       time.Time
		dts, day string
	}{
		{"la winter", la, time.Date(2026, 1, 15, 20, 30, 45, 0, time.UTC), "2026-01-15 12:30:45 PST", "2026-01-15"},
		{"la summer", la, time.Date(2026, 7, 15, 20, 30, 45, 0, time.UTC), "2026-07-15 13:30:45 PDT", "2026-07-15"},
		{"day rolls back", la, time.Date(2026, 1, 15, 3, 0, 0, 0, time.UTC), "2026-01-14 19:00:00 PST", "2026-01-14"},
		{"zero zone is UTC", Zone{}, time.Date(2026, 1, 15, 23, 30, 45, 0, time.FixedZone("X", -8*3600)), "2026-01-16 07:30:45 UTC", "2026-01-16"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.z.DateTimeSec(tc.in); got != tc.dts {
				t.Errorf("DateTimeSec = %q, want %q", got, tc.dts)
			}
			if got := tc.z.Day(tc.in); got != tc.day {
				t.Errorf("Day = %q, want %q", got, tc.day)
			}
		})
	}
}

func TestDayAbbr(t *testing.T) {
	la := Zone{Loc: loc(t, "America/Los_Angeles")}
	tests := []struct {
		name string
		z    Zone
		day  string
		want string
	}{
		{"winter", la, "2026-01-15", "PST"},
		{"summer", la, "2026-07-15", "PDT"},
		{"dst switch day", la, "2026-03-08", "PDT"},
		{"zero zone", Zone{}, "2026-07-15", "UTC"},
		{"bad day", la, "not-a-day", "America/Los_Angeles"},
		{"empty day", la, "", "America/Los_Angeles"},
		{"bad day zero zone", Zone{}, "not-a-day", "UTC"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.z.DayAbbr(tc.day); got != tc.want {
				t.Errorf("DayAbbr(%q) = %q, want %q", tc.day, got, tc.want)
			}
		})
	}
}

func TestShortSec(t *testing.T) {
	at := time.Date(2026, 1, 2, 7, 30, 45, 0, time.UTC)
	zeroSec := time.Date(2026, 1, 2, 7, 30, 0, 0, time.UTC)
	tests := []struct {
		name string
		zone func(t *testing.T) Zone
		at   time.Time
		want string
	}{
		{"los angeles", func(t *testing.T) Zone { return Zone{Loc: loc(t, "America/Los_Angeles")} }, at, "23:30:45"},
		{"berlin", func(t *testing.T) Zone { return Zone{Loc: loc(t, "Europe/Berlin")} }, at, "08:30:45"},
		{"zero zone", func(*testing.T) Zone { return Zone{} }, at, "07:30:45"},
		{"zero seconds", func(*testing.T) Zone { return Zone{} }, zeroSec, "07:30:00"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.zone(t).ShortSec(tc.at); got != tc.want {
				t.Errorf("ShortSec = %q, want %q", got, tc.want)
			}
		})
	}
}
