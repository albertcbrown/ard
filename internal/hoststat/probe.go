package hoststat

import (
	"context"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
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
