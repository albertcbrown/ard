package hoststat

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeProbe struct {
	mu        sync.Mutex
	cpu       []float64
	used, tot uint64
	err       error
	disks     map[string][3]uint64 // free, total, fsid
	block     chan struct{}
}

func (f *fakeProbe) CPUPercent(context.Context) (float64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return 0, f.err
	}
	v := f.cpu[0]
	if len(f.cpu) > 1 {
		f.cpu = f.cpu[1:]
	}
	return v, nil
}
func (f *fakeProbe) Mem(context.Context) (uint64, uint64, error) { return f.used, f.tot, f.err }
func (f *fakeProbe) Disk(_ context.Context, p string) (uint64, uint64, uint64, error) {
	if f.block != nil {
		<-f.block
	}
	d := f.disks[p]
	return d[0], d[1], d[2], f.err
}

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func TestRollingMean(t *testing.T) {
	ck := &clock{time.Unix(1000, 0)}
	p := &fakeProbe{cpu: []float64{100, 0, 100, 0, 100}, used: 1, tot: 2}
	s := NewSampler(p, nil, ck.now, nil)
	for i := 0; i < 5; i++ {
		s.SampleCPUMem(context.Background())
	}
	v := s.Latest()
	if v.CPU != 60 || v.CPULevel != LevelCrit { // first 100 escalates; frozen clock holds it
		t.Fatalf("cpu %v level %v", v.CPU, v.CPULevel)
	}
}

func TestStaleAndErrorUnknownOneLog(t *testing.T) {
	var buf bytes.Buffer
	ck := &clock{time.Unix(1000, 0)}
	p := &fakeProbe{cpu: []float64{10}, used: 1, tot: 4, err: errors.New("boom")}
	s := NewSampler(p, nil, ck.now, slog.New(slog.NewTextHandler(&buf, nil)))
	s.SampleCPUMem(context.Background())
	s.SampleCPUMem(context.Background())
	if v := s.Latest(); v.CPULevel != LevelUnknown || v.MemLevel != LevelUnknown {
		t.Fatalf("want unknown: %+v", v)
	}
	if n := strings.Count(buf.String(), "hoststat.probe_failed"); n != 2 { // cpu and mem, once each
		t.Fatalf("logged %d times: %s", n, buf.String())
	}
	p.err = nil
	s.SampleCPUMem(context.Background())
	if s.Latest().CPULevel != LevelOK {
		t.Fatal("ok after recovery")
	}
	ck.t = ck.t.Add(7 * time.Second)
	if s.Latest().CPULevel != LevelUnknown {
		t.Fatal("stale gives unknown")
	}
}

func TestDedupAndWorst(t *testing.T) {
	ck := &clock{time.Unix(1000, 0)}
	g := uint64(1 << 30)
	p := &fakeProbe{cpu: []float64{1}, disks: map[string][3]uint64{
		"/a": {100 * g, 500 * g, 7}, "/b": {100 * g, 500 * g, 7}, "/c": {4 * g, 500 * g, 9},
	}}
	s := NewSampler(p, []string{"/a", "/b", "/c"}, ck.now, nil)
	s.SampleDisk(context.Background())
	v := s.Latest()
	if len(v.Volumes) != 2 {
		t.Fatalf("volumes %d", len(v.Volumes))
	}
	w, ok := v.WorstVolume()
	if !ok || w.Path != "/c" || v.Disk != LevelCrit {
		t.Fatalf("worst %+v %v", w, v.Disk)
	}
}

func TestHistoryBound(t *testing.T) {
	ck := &clock{time.Unix(1000, 0)}
	s := NewSampler(&fakeProbe{cpu: []float64{5}, used: 1, tot: 2}, nil, ck.now, nil)
	for i := 0; i < HistoryLen+20; i++ {
		s.SampleCPUMem(context.Background())
	}
	if v := s.Latest(); len(v.CPUHist) != HistoryLen || len(v.MemHist) != HistoryLen {
		t.Fatalf("hist %d %d", len(v.CPUHist), len(v.MemHist))
	}
}

func TestBlockingProbeDoesNotStallLatest(t *testing.T) {
	ck := &clock{time.Unix(1000, 0)}
	p := &fakeProbe{cpu: []float64{1}, block: make(chan struct{}), disks: map[string][3]uint64{}}
	s := NewSampler(p, []string{"/a"}, ck.now, nil)
	go s.SampleDisk(context.Background())
	done := make(chan struct{})
	go func() { s.Latest(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Latest blocked")
	}
	close(p.block)
}
