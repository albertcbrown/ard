package hoststat

import (
	"context"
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
