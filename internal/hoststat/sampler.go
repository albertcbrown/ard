package hoststat

import (
	"context"
	"log/slog"
	"os"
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

	procs   ProcProbe
	jobsFn  func() []JobTarget
	trees   map[string]treePrev // "ard" or job ID
	procWin map[string][]float64
	procAt  time.Time
	ardVal  float64
	ardOK   bool
	jobVal  map[string]JobCPU
}

type treePrev struct {
	sec float64
	at  time.Time
}

// SetProcs enables the ard and job CPU share. jobs lists the running jobs
// and is called from the sampler goroutine only.
func (s *Sampler) SetProcs(p ProcProbe, jobs func() []JobTarget) {
	s.mu.Lock()
	s.procs, s.jobsFn = p, jobs
	s.mu.Unlock()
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
	procOld := stale(s.procAt, CPUMemInterval)
	s.mu.Unlock()
	if procOld {
		v.ArdCPUOK, v.Jobs = false, nil
	}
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
	go s.runProcs(ctx)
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

// runProcs samples process CPU on its own ticker, so a slow `docker stats`
// never delays the CPU and memory readings.
func (s *Sampler) runProcs(ctx context.Context) {
	s.SampleProcs(ctx)
	t := time.NewTicker(CPUMemInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.SampleProcs(ctx)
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

// share turns a percent-of-one-core figure into a share of the machine.
func share(pctOfCore float64, ncpu int) float64 {
	if ncpu < 1 {
		ncpu = 1
	}
	return max(0, pctOfCore/float64(ncpu))
}

// smooth adds v to the window of key and returns the mean.
func (s *Sampler) smooth(key string, v float64) float64 {
	w := append(s.procWin[key], v)
	if len(w) > cpuWindow {
		w = w[len(w)-cpuWindow:]
	}
	s.procWin[key] = w
	var sum float64
	for _, x := range w {
		sum += x
	}
	return sum / float64(len(w))
}

// treePct returns the CPU of a process tree since the previous call; ok is
// false on the first reading or when the tree cannot be read.
// The probe read happens before, without the lock; this only updates state.
func (s *Sampler) treePct(key string, sec float64, err error, now time.Time, ncpu int) (float64, bool) {
	if err != nil {
		delete(s.trees, key)
		return 0, false
	}
	prev, had := s.trees[key]
	s.trees[key] = treePrev{sec, now}
	dt := now.Sub(prev.at).Seconds()
	if !had || dt <= 0 || sec < prev.sec {
		return 0, false
	}
	return s.smooth(key, share((sec-prev.sec)/dt*100, ncpu)), true
}

// SampleProcs takes one reading of the controller's and every job's CPU
// share. Under no ProcProbe it does nothing.
func (s *Sampler) SampleProcs(ctx context.Context) {
	s.mu.Lock()
	p, fn := s.procs, s.jobsFn
	if p == nil {
		s.mu.Unlock()
		return
	}
	if s.trees == nil {
		s.trees, s.procWin = map[string]treePrev{}, map[string][]float64{}
	}
	s.mu.Unlock()
	var targets []JobTarget
	if fn != nil {
		targets = fn()
	}
	ncpu := p.NumCPU()
	var names []string
	for _, t := range targets {
		if t.Container != "" {
			names = append(names, t.Container)
		}
	}
	// Probe without the lock: every call may be slow.
	type reading struct {
		sec float64
		err error
	}
	reads := map[string]reading{}
	rd := func(key string, pid int) {
		sec, err := p.TreeCPU(ctx, pid)
		reads[key] = reading{sec, err}
	}
	rd("ard", os.Getpid())
	for _, t := range targets {
		if t.Container == "" && t.PID > 1 {
			rd(t.ID, t.PID)
		}
	}
	var dock map[string]float64
	var derr error
	if len(names) > 0 {
		dock, derr = p.ContainerCPU(ctx, names)
	}
	now := s.now()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.warnOnce("docker-stats", derr)
	s.ardVal, s.ardOK = s.treePct("ard", reads["ard"].sec, reads["ard"].err, now, ncpu)
	jobs := map[string]JobCPU{}
	for _, t := range targets {
		switch {
		case t.Container != "":
			v, ok := dock[t.Container]
			if derr != nil || !ok {
				delete(s.procWin, t.ID)
				jobs[t.ID] = JobCPU{}
				continue
			}
			jobs[t.ID] = JobCPU{Pct: s.smooth(t.ID, share(v, ncpu)), OK: true}
		case t.PID > 1:
			v, ok := s.treePct(t.ID, reads[t.ID].sec, reads[t.ID].err, now, ncpu)
			jobs[t.ID] = JobCPU{Pct: v, OK: ok}
		default:
			jobs[t.ID] = JobCPU{}
		}
	}
	for k := range s.trees {
		if _, ok := jobs[k]; !ok && k != "ard" {
			delete(s.trees, k)
		}
	}
	for k := range s.procWin {
		if _, ok := jobs[k]; !ok && k != "ard" {
			delete(s.procWin, k)
		}
	}
	s.jobVal, s.procAt = jobs, now
	s.publishLocked()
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
	s.publishLocked()
	s.mu.Unlock()
}

// publishLocked is publish with s.mu already held.
func (s *Sampler) publishLocked() {
	v := HostView{
		Present: true, CPU: s.cpuVal, CPULevel: s.cpuT.level,
		MemUsed: s.memUsed, MemTotal: s.memTotal, MemPct: pct(s.memUsed, s.memTotal), MemLevel: s.memT.level,
		Volumes: append([]Volume(nil), s.vols...), Worst: s.worst,
		CPUHist: append([]float64(nil), s.cpuHist...), MemHist: append([]float64(nil), s.memHist...),
	}
	if s.worst >= 0 && s.worst < len(s.vols) {
		v.Disk = s.vols[s.worst].Level
	}
	if s.jobVal != nil {
		v.Jobs = make(map[string]JobCPU, len(s.jobVal))
		for k, j := range s.jobVal {
			v.Jobs[k] = j
		}
	}
	v.ArdCPU, v.ArdCPUOK = s.ardVal, s.ardOK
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
