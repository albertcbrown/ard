package hoststat

import (
	"context"
	"runtime"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/process"
)

// Probe reads the machine. It is an interface so tests need no real host.
type Probe interface {
	// CPUPercent is the busy percent since the previous call (first call may be 0).
	CPUPercent(ctx context.Context) (float64, error)
	Mem(ctx context.Context) (used, total uint64, err error)
	Disk(ctx context.Context, path string) (free, total, fsid uint64, err error)
}

// NewProbe returns the real probe.
func NewProbe() Probe { return gopsutilProbe{} }

type gopsutilProbe struct{}

func (gopsutilProbe) CPUPercent(ctx context.Context) (float64, error) {
	p, err := cpu.PercentWithContext(ctx, 0, false)
	if err != nil || len(p) == 0 {
		return 0, err
	}
	return p[0], nil
}

func (gopsutilProbe) Mem(ctx context.Context) (uint64, uint64, error) {
	v, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return 0, 0, err
	}
	return v.Total - v.Available, v.Total, nil
}

func (gopsutilProbe) Disk(ctx context.Context, path string) (uint64, uint64, uint64, error) {
	u, err := disk.UsageWithContext(ctx, path)
	if err != nil {
		return 0, 0, 0, err
	}
	return u.Free, u.Total, fsidFor(path), nil
}

// ProcProbe reads per-process CPU. It is separate from Probe so a slow
// `docker stats` never delays the machine readings.
type ProcProbe interface {
	// TreeCPU is the cumulative CPU seconds (user+system) of pid and all its
	// descendants. A vanished pid is an error.
	TreeCPU(ctx context.Context, pid int) (float64, error)
	// ContainerCPU is the current CPU of each named container, in percent of
	// one core. A container that is not listed is simply absent.
	ContainerCPU(ctx context.Context, names []string) (map[string]float64, error)
	// NumCPU is the logical CPU count.
	NumCPU() int
}

// NewProcProbe returns the real process probe. containers reads Docker
// containers through the executor (never from the UI); nil means none.
func NewProcProbe(containers func(ctx context.Context, names []string) (map[string]float64, error)) ProcProbe {
	return gopsutilProc{containers: containers}
}

type gopsutilProc struct {
	containers func(ctx context.Context, names []string) (map[string]float64, error)
}

func (gopsutilProc) NumCPU() int { return runtime.NumCPU() }

func (g gopsutilProc) ContainerCPU(ctx context.Context, names []string) (map[string]float64, error) {
	if g.containers == nil {
		return nil, nil
	}
	return g.containers(ctx, names)
}

func (gopsutilProc) TreeCPU(ctx context.Context, pid int) (float64, error) {
	root, err := process.NewProcessWithContext(ctx, int32(pid))
	if err != nil {
		return 0, err
	}
	var total float64
	seen := map[int32]bool{}
	queue := []*process.Process{root}
	for len(queue) > 0 && len(seen) < 4096 {
		p := queue[0]
		queue = queue[1:]
		if seen[p.Pid] {
			continue
		}
		seen[p.Pid] = true
		t, err := p.TimesWithContext(ctx)
		if err != nil {
			if p == root {
				return 0, err
			}
			continue // a child that exited meanwhile
		}
		total += t.User + t.System
		kids, _ := p.ChildrenWithContext(ctx)
		queue = append(queue, kids...)
	}
	return total, nil
}
