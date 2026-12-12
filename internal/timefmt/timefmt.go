// Package timefmt holds the display time zone and the formatters every
// user-facing time goes through. Storage and machine-facing data stay UTC;
// only rendering and the "today" boundary use the display zone.
package timefmt

import (
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"
)

// Zone sources, in resolution order.
const (
	SourceEnv      = "env"
	SourceConfig   = "config"
	SourceSystem   = "system"
	SourceFallback = "fallback"
)

// Zone is a resolved display time zone. The zero Zone behaves as UTC.
type Zone struct {
	Loc    *time.Location
	Source string
}

// Resolve picks the display zone: env (ARD_TIMEZONE), then cfg
// (display.timezone), then the system zone local, then UTC. An unknown
// name from env or cfg is an error naming its source.
func Resolve(env, cfg string, local *time.Location) (Zone, error) {
	if env != "" {
		loc, err := time.LoadLocation(env)
		if err != nil {
			return Zone{}, fmt.Errorf("ARD_TIMEZONE: unknown time zone %q: %w", env, err)
		}
		return Zone{Loc: loc, Source: SourceEnv}, nil
	}
	if cfg != "" {
		loc, err := time.LoadLocation(cfg)
		if err != nil {
			return Zone{}, fmt.Errorf("display.timezone: unknown time zone %q: %w", cfg, err)
		}
		return Zone{Loc: loc, Source: SourceConfig}, nil
	}
	if local == nil || local.String() == "" || local.String() == "UTC" {
		return Zone{Loc: time.UTC, Source: SourceFallback}, nil
	}
	return Zone{Loc: local, Source: SourceSystem}, nil
}

func (z Zone) loc() *time.Location {
	if z.Loc == nil {
		return time.UTC
	}
	return z.Loc
}

// Name is the zone's IANA name.
func (z Zone) Name() string { return z.loc().String() }

// In converts t to the display zone.
func (z Zone) In(t time.Time) time.Time { return t.In(z.loc()) }

// Abbr is the zone abbreviation in effect at t (PST, PDT, UTC).
func (z Zone) Abbr(t time.Time) string { return z.In(t).Format("MST") }

// Clock is "15:04 MST".
func (z Zone) Clock(t time.Time) string { return z.In(t).Format("15:04 MST") }

// ClockSec is "15:04:05 MST".
func (z Zone) ClockSec(t time.Time) string { return z.In(t).Format("15:04:05 MST") }

// Short is "15:04", for tight cells where the header names the zone.
func (z Zone) Short(t time.Time) string { return z.In(t).Format("15:04") }

// ShortSec is "15:04:05".
func (z Zone) ShortSec(t time.Time) string { return z.In(t).Format("15:04:05") }

// DateTime is "2006-01-02 15:04 MST".
func (z Zone) DateTime(t time.Time) string { return z.In(t).Format("2006-01-02 15:04 MST") }

// DateTimeSec is "2006-01-02 15:04:05 MST".
func (z Zone) DateTimeSec(t time.Time) string { return z.In(t).Format("2006-01-02 15:04:05 MST") }

// Day is "2006-01-02" in the display zone.
func (z Zone) Day(t time.Time) string { return z.In(t).Format("2006-01-02") }

// DayStart is midnight at the start of t's day in the display zone.
func (z Zone) DayStart(t time.Time) time.Time {
	t = z.In(t)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, z.loc())
}

// NextDayStart is the following local midnight; a DST day is 23 or 25 h.
func (z Zone) NextDayStart(t time.Time) time.Time {
	t = z.In(t)
	return time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, z.loc())
}

var current atomic.Pointer[Zone]

// Set installs the process-wide display zone.
func Set(z Zone) { current.Store(&z) }

// Current is the process-wide display zone; UTC until Set is called.
func Current() Zone {
	if z := current.Load(); z != nil {
		return *z
	}
	return Zone{}
}

// Is reports whether a process-wide zone was installed with Set.
func IsSet() bool { return current.Load() != nil }

// LogReplaceAttrCurrent is LogReplaceAttr for the process-wide zone, read at
// each record, so a handler built before the zone is resolved still follows
// it. Until Set is called the record time is left in local time.
func LogReplaceAttrCurrent() func([]string, slog.Attr) slog.Attr {
	return func(groups []string, a slog.Attr) slog.Attr {
		if !IsSet() {
			return a
		}
		return LogReplaceAttr(Current())(groups, a)
	}
}

// LogReplaceAttr renders the record time of a slog handler in z.
func LogReplaceAttr(z Zone) func([]string, slog.Attr) slog.Attr {
	return func(groups []string, a slog.Attr) slog.Attr {
		if len(groups) == 0 && a.Key == slog.TimeKey && a.Value.Kind() == slog.KindTime {
			a.Value = slog.TimeValue(z.In(a.Value.Time()))
		}
		return a
	}
}

// DayAbbr is the zone abbreviation at noon of the "2006-01-02" day, or the
// zone name when day does not parse. Noon avoids a DST switch at midnight.
func (z Zone) DayAbbr(day string) string {
	t, err := time.ParseInLocation("2006-01-02 15:04", day+" 12:00", z.loc())
	if err != nil {
		return z.Name()
	}
	return t.Format("MST")
}
