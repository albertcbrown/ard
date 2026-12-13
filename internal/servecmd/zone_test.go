package servecmd

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/timefmt"
)

func zoneCfg(name string) *config.Resolved {
	c := &config.Resolved{}
	c.Display.Timezone = name
	return c
}

func TestDisplayZoneReload(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name     string
		env      string
		startCfg string // "" with startOK false: the startup config load failed
		startOK  bool
		reloads  []string
		wantZone string // zone installed last
		wantSets int
		wantWarn int // display.timezone.changed records
	}{
		{name: "startup failed, first reload applies config", reloads: []string{"America/Los_Angeles"}, wantZone: "America/Los_Angeles", wantSets: 1},
		{name: "startup failed, second reload with other zone warns", reloads: []string{"America/Los_Angeles", "Asia/Kolkata"}, wantZone: "America/Los_Angeles", wantSets: 1, wantWarn: 1},
		{name: "same zone is silent", startCfg: "Asia/Kolkata", startOK: true, reloads: []string{"Asia/Kolkata", "Asia/Kolkata"}, wantZone: "Asia/Kolkata", wantSets: 1},
		{name: "changed zone warns once", startCfg: "Asia/Kolkata", startOK: true, reloads: []string{"Europe/Berlin", "America/Los_Angeles"}, wantZone: "Asia/Kolkata", wantSets: 1, wantWarn: 1},
		{name: "bad name is silent", startCfg: "Asia/Kolkata", startOK: true, reloads: []string{"Not/AZone"}, wantZone: "Asia/Kolkata", wantSets: 1},
		{name: "env wins over config", env: "UTC", startCfg: "Asia/Kolkata", startOK: true, reloads: []string{"Europe/Berlin"}, wantZone: "UTC", wantSets: 1},
		{name: "unset config keeps system zone", startOK: true, reloads: []string{""}, wantZone: "Europe/Berlin", wantSets: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			log := slog.New(slog.NewTextHandler(&buf, nil))
			var installed []timefmt.Zone
			dz := &displayZone{env: tc.env, local: berlin, set: func(z timefmt.Zone) { installed = append(installed, z) }}
			if tc.startOK {
				if err := dz.apply(zoneCfg(tc.startCfg)); err != nil {
					t.Fatal(err)
				}
			}
			for _, r := range tc.reloads {
				dz.reload(log, zoneCfg(r))
			}
			if len(installed) != tc.wantSets {
				t.Fatalf("zone installed %d times, want %d", len(installed), tc.wantSets)
			}
			if got := installed[len(installed)-1].Name(); got != tc.wantZone {
				t.Errorf("installed zone = %s, want %s", got, tc.wantZone)
			}
			if got := dz.current().Name(); got != tc.wantZone {
				t.Errorf("current zone = %s, want %s", got, tc.wantZone)
			}
			if got := strings.Count(buf.String(), "display.timezone.changed"); got != tc.wantWarn {
				t.Errorf("changed warnings = %d, want %d\n%s", got, tc.wantWarn, buf.String())
			}
		})
	}
}
