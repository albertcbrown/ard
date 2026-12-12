package snapshot

import (
	"context"
	"testing"

	"github.com/albertcbrown/ard/internal/hoststat"
)

type fakeHost struct{ v hoststat.HostView }

func (f fakeHost) Host() hoststat.HostView { return f.v }

func hostView(disk hoststat.Level) hoststat.HostView {
	return hoststat.HostView{CPU: 10, CPULevel: hoststat.LevelCrit, MemLevel: hoststat.LevelCrit, Disk: disk, Worst: 0,
		Volumes: []hoststat.Volume{{Path: "/x", Free: 1 << 30, Total: 1 << 40, Level: disk}}}
}

func hasCode(s Snapshot, code string) bool {
	for _, n := range s.NeedsYou {
		if n.Code == code {
			return true
		}
	}
	return false
}

func TestHostDiskLowOnlyWhenRed(t *testing.T) {
	for _, c := range []struct {
		lv   hoststat.Level
		want bool
	}{{hoststat.LevelOK, false}, {hoststat.LevelWarn, false}, {hoststat.LevelCrit, true}} {
		snap := New(Sources{Host: fakeHost{hostView(c.lv)}}).Take(context.Background())
		if got := hasCode(snap, "disk-low"); got != c.want {
			t.Errorf("level %v: disk-low=%v want %v", c.lv, got, c.want)
		}
		if snap.Host.Hidden || snap.Host.CPULevel != hoststat.LevelCrit {
			t.Errorf("host should show all: %+v", snap.Host)
		}
	}
}

func TestHostHiddenUnderK8s(t *testing.T) {
	snap := New(Sources{Host: fakeHost{hostView(hoststat.LevelCrit)}, Info: func() Config { return Config{ExecutorMode: ModeK8s} }}).Take(context.Background())
	if !snap.Host.Hidden || hasCode(snap, "disk-low") {
		t.Fatalf("k8s: hidden=%v needs=%+v", snap.Host.Hidden, snap.NeedsYou)
	}
	if len(snap.Host.Volumes) == 0 {
		t.Fatal("volumes kept for the config screen")
	}
}

func TestHostCPUClearedUnderK8s(t *testing.T) {
	v := hostView(hoststat.LevelOK)
	v.ArdCPU, v.ArdCPUOK, v.Jobs = 18, true, map[string]hoststat.JobCPU{"j": {Pct: 5, OK: true}}
	snap := New(Sources{Host: fakeHost{v}, Info: func() Config { return Config{ExecutorMode: ModeK8s} }}).Take(context.Background())
	if snap.Host.ArdCPUOK || snap.Host.Jobs != nil {
		t.Fatalf("k8s keeps ard cpu: %+v", snap.Host)
	}
	snap = New(Sources{Host: fakeHost{v}}).Take(context.Background())
	if !snap.Host.ArdCPUOK || snap.Host.Jobs["j"].Pct != 5 {
		t.Fatalf("local drops ard cpu: %+v", snap.Host)
	}
}
