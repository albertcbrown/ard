package hoststat

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"
)

type diskProbe struct {
	free  map[string]uint64
	err   error
	calls int
}

func (*diskProbe) CPUPercent(context.Context) (float64, error) { return 0, nil }
func (*diskProbe) Mem(context.Context) (uint64, uint64, error) { return 0, 0, nil }
func (p *diskProbe) Disk(_ context.Context, path string) (uint64, uint64, uint64, error) {
	p.calls++
	if p.err != nil {
		return 0, 0, 0, p.err
	}
	return p.free[path], 1 << 40, 1, nil
}

func newTestGate(p *diskProbe, paths ...string) (*DiskGate, *time.Time, *bytes.Buffer) {
	now := time.Unix(1000, 0)
	buf := &bytes.Buffer{}
	g := NewDiskGate(p, paths, func() time.Time { return now }, slog.New(slog.NewTextHandler(buf, nil)))
	return g, &now, buf
}

func TestDiskGateThresholds(t *testing.T) {
	g2, g3 := uint64(2<<30), uint64(3<<30)
	steps := []struct {
		name string
		free uint64
		low  bool
	}{
		{"plenty", 5 << 30, false},
		{"just above pause", g2 + 1, false},
		{"exactly pause", g2, false},
		{"below pause", g2 - 1, true},
		{"2.5 stays low", g2 + g2/4, true},
		{"exactly resume stays low", g3, true},
		{"above resume", g3 + 1, false},
		{"2.5 after recovery is fine", g2 + g2/4, false},
		{"second dip", 1 << 30, true},
	}
	p := &diskProbe{free: map[string]uint64{"/a": 0}}
	g, now, buf := newTestGate(p, "/a")
	for _, s := range steps {
		p.free["/a"] = s.free
		*now = now.Add(time.Minute)
		if low, why := g.Low(); low != s.low || (low && !strings.Contains(why, "disk low")) {
			t.Errorf("%s: low=%v (%q) want %v", s.name, low, why, s.low)
		}
	}
	if n := strings.Count(buf.String(), "pool.disk_low"); n != 2 {
		t.Errorf("pool.disk_low logged %d times, want 2 (one per episode):\n%s", n, buf)
	}
	if g.Episode() != 2 {
		t.Errorf("episodes = %d", g.Episode())
	}
}

func TestDiskGateMinOverPaths(t *testing.T) {
	p := &diskProbe{free: map[string]uint64{"/a": 50 << 30, "/b": 1 << 30}}
	g, _, _ := newTestGate(p, "/a", "/b")
	paused, free, path := g.DiskPaused()
	if !paused || free != 1<<30 || path != "/b" {
		t.Errorf("got %v %d %s", paused, free, path)
	}
}

func TestDiskGateCacheAndErrors(t *testing.T) {
	p := &diskProbe{free: map[string]uint64{"/a": 1 << 30}}
	g, now, buf := newTestGate(p, "/a")
	for i := 0; i < 5; i++ {
		g.Low()
	}
	if p.calls != 1 {
		t.Errorf("probe called %d times within the refresh window", p.calls)
	}
	*now = now.Add(time.Minute)
	p.err = errors.New("boom")
	for i := 0; i < 3; i++ {
		*now = now.Add(time.Minute)
		if low, _ := g.Low(); !low {
			t.Fatal("probe error must keep the paused state")
		}
	}
	if n := strings.Count(buf.String(), "probe_failed"); n != 1 {
		t.Errorf("warned %d times", n)
	}
	if low, _ := (*DiskGate)(nil).Low(); low {
		t.Error("nil gate gates")
	}
}
