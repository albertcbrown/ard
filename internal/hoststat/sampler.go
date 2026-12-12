package hoststat

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"
)

// Sampling intervals and history size.
const (
	CPUMemInterval = 2 * time.Second
	DiskInterval   = 10 * time.Second
	HistoryLen     = 60
	cpuWindow      = 5
)

// Sampler polls a Probe and publishes the latest HostView. Latest never
// blocks, whatever the probe is doing.
type Sampler struct {
	probe Probe
	paths []string
	now   func() time.Time
	log   *slog.Logger

	pub atomic.Pointer[HostView]

	mu       sync.Mutex // guards the fields below (used by the sample methods)
	cpuWin   []float64
	cpuHist  []float64
	memHist  []float64
	cpuT     tracker
	memT     tracker
	diskT    map[string]*tracker
	cpuAt    time.Time
	memAt    time.Time
	diskAt   time.Time
	cpuVal   float64
	memUsed  uint64
	memTotal uint64
	vols     []Volume
	worst    int
	warned   map[string]bool
}

// NewSampler samples CPU, memory and the filesystems holding paths. A nil
// now means time.Now; a nil log discards.
func NewSampler(p Probe, paths []string, now func() time.Time, log *slog.Logger) *Sampler {
	if now == nil {
		now = time.Now
	}
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	s := &Sampler{probe: p, paths: paths, now: now, log: log, diskT: map[string]*tracker{}, warned: map[string]bool{}, worst: -1}
	s.publish()
	return s
}

// Latest returns the last published view. Readings older than three
// intervals, or whose probe failed, are LevelUnknown.
func (s *Sampler) Latest() HostView {
	v := *s.pub.Load()
	now := s.now()
	stale := func(at time.Time, iv time.Duration) bool { return at.IsZero() || now.Sub(at) > 3*iv }
	s.mu.Lock()
	cpuOld, memOld, diskOld := stale(s.cpuAt, CPUMemInterval), stale(s.memAt, CPUMemInterval), stale(s.diskAt, DiskInterval)
	s.mu.Unlock()
	if cpuOld {
		v.CPULevel = LevelUnknown
	}
	if memOld {
		v.MemLevel = LevelUnknown
	}
	if diskOld {
		v.Disk = LevelUnknown
		vols := append([]Volume(nil), v.Volumes...)
		for i := range vols {
			vols[i].Level = LevelUnknown
		}
		v.Volumes = vols
	}
	return v
}

// Run samples until ctx ends.
func (s *Sampler) Run(ctx context.Context) {
	s.SampleCPUMem(ctx)
	s.SampleDisk(ctx)
	t := time.NewTicker(CPUMemInterval)
	defer t.Stop()
	n := 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.SampleCPUMem(ctx)
			n++
			if n%int(DiskInterval/CPUMemInterval) == 0 {
				s.SampleDisk(ctx)
			}
		}
	}
}

func (s *Sampler) warnOnce(key string, err error) {
	if err == nil {
		delete(s.warned, key)
		return
	}
	if !s.warned[key] {
		s.warned[key] = true
		s.log.Warn("hoststat.probe_failed", "probe", key, "err", err.Error())
	}
}

// SampleCPUMem takes one CPU and memory reading.
func (s *Sampler) SampleCPUMem(ctx context.Context) {
	c, cerr := s.probe.CPUPercent(ctx)
	used, total, merr := s.probe.Mem(ctx)
	now := s.now()
	s.mu.Lock()
	s.warnOnce("cpu", cerr)
	s.warnOnce("mem", merr)
	if cerr == nil {
		s.cpuWin = append(s.cpuWin, c)
		if len(s.cpuWin) > cpuWindow {
			s.cpuWin = s.cpuWin[len(s.cpuWin)-cpuWindow:]
		}
		var sum float64
		for _, x := range s.cpuWin {
			sum += x
		}
		s.cpuVal = sum / float64(len(s.cpuWin))
		up, down := CPULevels(s.cpuVal)
		s.cpuT.step(now, up, down)
		s.cpuHist = pushHist(s.cpuHist, s.cpuVal)
		s.cpuAt = now
	}
	if merr == nil && total > 0 {
		s.memUsed, s.memTotal = used, total
		up, down := MemLevels(pct(used, total))
		s.memT.step(now, up, down)
		s.memHist = pushHist(s.memHist, pct(used, total))
		s.memAt = now
	}
	s.mu.Unlock()
	s.publish()
}

// SampleDisk takes one reading of every path, de-duplicated by filesystem.
func (s *Sampler) SampleDisk(ctx context.Context) {
	type rd struct {
		v    Volume
		fsid uint64
	}
	var got []rd
	errs := map[string]error{}
	for _, p := range s.paths {
		free, total, fsid, err := s.probe.Disk(ctx, p)
		errs[p] = err
		if err != nil {
			continue
		}
		dup := false
		for _, g := range got {
			if fsid != 0 && g.fsid == fsid {
				dup = true
			}
		}
		if !dup {
			got = append(got, rd{Volume{Path: p, Free: free, Total: total}, fsid})
		}
	}
	now := s.now()
	s.mu.Lock()
	for p, err := range errs {
		s.warnOnce("disk:"+p, err)
	}
	if len(got) > 0 {
		var vols []Volume
		worst := 0
		for i, g := range got {
			t := s.diskT[g.v.Path]
			if t == nil {
				t = &tracker{}
				s.diskT[g.v.Path] = t
			}
			up, down := DiskLevels(g.v.Free, g.v.Total)
			g.v.Level = t.step(now, up, down)
			vols = append(vols, g.v)
			if g.v.Level > vols[worst].Level || (g.v.Level == vols[worst].Level && g.v.Free < vols[worst].Free) {
				worst = i
			}
		}
		s.vols, s.worst, s.diskAt = vols, worst, now
	}
	s.mu.Unlock()
	s.publish()
}

func (s *Sampler) publish() {
	s.mu.Lock()
	v := HostView{
		Present: true, CPU: s.cpuVal, CPULevel: s.cpuT.level,
		MemUsed: s.memUsed, MemTotal: s.memTotal, MemPct: pct(s.memUsed, s.memTotal), MemLevel: s.memT.level,
		Volumes: append([]Volume(nil), s.vols...), Worst: s.worst,
		CPUHist: append([]float64(nil), s.cpuHist...), MemHist: append([]float64(nil), s.memHist...),
	}
	if s.worst >= 0 && s.worst < len(s.vols) {
		v.Disk = s.vols[s.worst].Level
	}
	s.mu.Unlock()
	s.pub.Store(&v)
}

func pct(a, b uint64) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b) * 100
}

func pushHist(h []float64, v float64) []float64 {
	h = append(h, v)
	if len(h) > HistoryLen {
		h = h[len(h)-HistoryLen:]
	}
	return h
}
