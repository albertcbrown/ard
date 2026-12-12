package hoststat

import (
	"context"
	"os"
	"testing"
)

func TestRealProbeSmoke(t *testing.T) {
	p := NewProbe()
	if _, total, err := p.Mem(context.Background()); err != nil || total == 0 {
		t.Fatalf("mem %d %v", total, err)
	}
	if _, total, _, err := p.Disk(context.Background(), t.TempDir()); err != nil || total == 0 {
		t.Fatalf("disk %d %v", total, err)
	}
	if _, err := p.CPUPercent(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestRealTreeCPUSmoke(t *testing.T) {
	p := NewProcProbe(nil)
	if p.NumCPU() < 1 {
		t.Fatal("no cpus")
	}
	if _, err := p.TreeCPU(context.Background(), os.Getpid()); err != nil {
		t.Fatal(err)
	}
	if _, err := p.TreeCPU(context.Background(), 1<<30); err == nil {
		t.Fatal("vanished pid must error")
	}
	if m, err := p.ContainerCPU(context.Background(), []string{"x"}); m != nil || err != nil {
		t.Fatal("nil container reader means none")
	}
}
