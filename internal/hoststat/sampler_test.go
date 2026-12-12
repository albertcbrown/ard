package hoststat

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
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

type fakeProc struct {
	mu      sync.Mutex
	sec     map[int]float64 // pid -> cumulative seconds; missing = vanished
	dock    map[string]float64
	derr    error
	ncpu    int
	block   chan struct{}
	entered chan struct{} // signalled when TreeCPU blocks
}

func (f *fakeProc) NumCPU() int { return f.ncpu }
func (f *fakeProc) TreeCPU(_ context.Context, pid int) (float64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.block != nil {
		f.mu.Unlock()
		if f.entered != nil {
			f.entered <- struct{}{}
		}
		<-f.block
		f.mu.Lock()
	}
	v, ok := f.sec[pid]
	if !ok {
		return 0, errors.New("no such process")
	}
	return v, nil
}
func (f *fakeProc) ContainerCPU(context.Context, []string) (map[string]float64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.dock, f.derr
}

func procSampler(ck *clock, p *fakeProc, targets []JobTarget, log *slog.Logger) *Sampler {
	s := NewSampler(&fakeProbe{cpu: []float64{1}}, nil, ck.now, log)
	s.SetProcs(p, func() []JobTarget { return targets })
	return s
}

func TestSampleProcsTable(t *testing.T) {
	self := os.Getpid()
	ctx := context.Background()
	tests := []struct {
		name  string
		ncpu  int
		steps []float64 // cumulative seconds of the job per 2 s step
		want  float64
		ok    bool
	}{
		{"first sample gives none", 4, []float64{10}, 0, false},
		{"steady half a core on 4 cpus", 4, []float64{10, 11, 12}, 12.5, true},
		{"zero cpu count counts as one", 0, []float64{0, 1}, 50, true},
		{"counter going backwards gives none", 4, []float64{10, 5}, 0, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ck := &clock{time.Unix(1000, 0)}
			p := &fakeProc{ncpu: tc.ncpu, sec: map[int]float64{self: 0, 77: 0}}
			s := procSampler(ck, p, []JobTarget{{ID: "j1", PID: 77}}, nil)
			for _, x := range tc.steps {
				p.sec[77] = x
				s.SampleProcs(ctx)
				ck.t = ck.t.Add(2 * time.Second)
			}
			ck.t = ck.t.Add(-2 * time.Second)
			got := s.Latest().Jobs["j1"]
			if got.OK != tc.ok || (tc.ok && (got.Pct < tc.want-0.01 || got.Pct > tc.want+0.01)) {
				t.Fatalf("got %+v want %v ok=%v", got, tc.want, tc.ok)
			}
		})
	}
}

func TestSampleProcsArdVanishedAndDocker(t *testing.T) {
	self := os.Getpid()
	ctx := context.Background()
	ck := &clock{time.Unix(1000, 0)}
	p := &fakeProc{ncpu: 2, sec: map[int]float64{self: 0, 5: 0}, dock: map[string]float64{"ard-c": 100}}
	s := procSampler(ck, p, []JobTarget{{ID: "h", PID: 5}, {ID: "d", Container: "ard-c"}, {ID: "z"}}, nil)
	s.SampleProcs(ctx)
	ck.t = ck.t.Add(2 * time.Second)
	p.sec[self], p.sec[5] = 1, 2
	s.SampleProcs(ctx)
	v := s.Latest()
	if !v.ArdCPUOK || v.ArdCPU != 25 {
		t.Fatalf("ard %v %v", v.ArdCPU, v.ArdCPUOK)
	}
	if j := v.Jobs["d"]; !j.OK || j.Pct != 50 {
		t.Fatalf("docker %+v", j)
	}
	if v.Jobs["h"].Pct != 50 || v.Jobs["z"].OK {
		t.Fatalf("jobs %+v", v.Jobs)
	}
	delete(p.sec, 5) // pid vanished
	ck.t = ck.t.Add(2 * time.Second)
	s.SampleProcs(ctx)
	if s.Latest().Jobs["h"].OK {
		t.Fatal("vanished pid still ok")
	}
}

func TestSampleProcsDockerErrorOneWarningAndGone(t *testing.T) {
	var buf bytes.Buffer
	ck := &clock{time.Unix(1000, 0)}
	p := &fakeProc{ncpu: 1, sec: map[int]float64{os.Getpid(): 0}, derr: errors.New("no docker")}
	s := procSampler(ck, p, []JobTarget{{ID: "d", Container: "c"}}, slog.New(slog.NewTextHandler(&buf, nil)))
	s.SampleProcs(context.Background())
	s.SampleProcs(context.Background())
	if s.Latest().Jobs["d"].OK {
		t.Fatal("docker error must not be ok")
	}
	if n := strings.Count(buf.String(), "hoststat.probe_failed"); n != 1 {
		t.Fatalf("logged %d: %s", n, buf.String())
	}
	s.SetProcs(p, func() []JobTarget { return nil }) // job left
	s.SampleProcs(context.Background())
	if _, ok := s.Latest().Jobs["d"]; ok {
		t.Fatal("departed job kept")
	}
}

func TestSampleProcsStaleAndNonBlocking(t *testing.T) {
	ck := &clock{time.Unix(1000, 0)}
	p := &fakeProc{ncpu: 1, sec: map[int]float64{os.Getpid(): 0}}
	s := procSampler(ck, p, nil, nil)
	s.SampleProcs(context.Background())
	ck.t = ck.t.Add(2 * time.Second)
	p.sec[os.Getpid()] = 1
	s.SampleProcs(context.Background())
	if !s.Latest().ArdCPUOK {
		t.Fatal("fresh reading missing")
	}
	ck.t = ck.t.Add(7 * time.Second)
	if v := s.Latest(); v.ArdCPUOK || v.Jobs != nil {
		t.Fatalf("stale reading kept: %+v", v)
	}
	p.block = make(chan struct{})
	p.entered = make(chan struct{})
	go s.SampleProcs(context.Background())
	<-p.entered
	done := make(chan struct{})
	go func() { s.Latest(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Latest blocked")
	}
	close(p.block)
}
