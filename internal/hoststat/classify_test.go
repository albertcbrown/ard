package hoststat

import (
	"testing"
	"time"
)

func TestPctEdges(t *testing.T) {
	for _, c := range []struct {
		v        float64
		cpu, mem Level
	}{
		{69.9, LevelOK, LevelWarn}, {70, LevelWarn, LevelWarn}, {79.9, LevelWarn, LevelWarn}, {80, LevelWarn, LevelWarn},
		{89.9, LevelWarn, LevelWarn}, {90, LevelCrit, LevelCrit}, {90.1, LevelCrit, LevelCrit},
	} {
		if up, _ := CPULevels(c.v); up != c.cpu {
			t.Errorf("cpu %v = %v want %v", c.v, up, c.cpu)
		}
	}
	if up, _ := MemLevels(79.9); up != LevelOK {
		t.Error("mem 79.9")
	}
	if up, _ := MemLevels(80); up != LevelWarn {
		t.Error("mem 80")
	}
	if up, _ := MemLevels(90); up != LevelCrit {
		t.Error("mem 90")
	}
}

func TestDiskLevels(t *testing.T) {
	g := uint64(1 << 30)
	tb := uint64(1 << 40)
	check := func(free, total uint64, want Level) {
		t.Helper()
		if up, _ := DiskLevels(free, total); up != want {
			t.Errorf("free %d total %d = %v want %v", free, total, up, want)
		}
	}
	check(20*g, tb, LevelOK)
	check(20*g-1, tb, LevelWarn)
	check(5*g, tb, LevelWarn)
	check(5*g-1, tb, LevelCrit)
	check(2*tb/10, 2*tb, LevelOK)
	check(80*g, 500*g, LevelOK)
	check(70*g, 500*g, LevelWarn)  // 14%
	check(45*g, 500*g, LevelCrit)  // 9%
	check(10*g, 100*g, LevelWarn)  // percent 10 not crit; GiB under 20 warn
	check(4*g, 100*g, LevelCrit)   // GiB stricter
	check(90*g, 1000*g, LevelCrit) // 9%, under 1 TiB: percent
	check(90*g, 2*tb, LevelOK)     // 1 TiB and up: GiB only
}

func TestTrackerHysteresisAndHold(t *testing.T) {
	t0 := time.Unix(1000, 0)
	var tr tracker
	step := func(at time.Duration, v float64) Level {
		up, down := CPULevels(v)
		return tr.step(t0.Add(at), up, down)
	}
	if step(0, 95) != LevelCrit {
		t.Fatal("crit")
	}
	if step(20*time.Second, 86) != LevelCrit {
		t.Fatal("86 stays red")
	}
	if step(21*time.Second, 84.9) != LevelWarn {
		t.Fatal("84.9 yellow after hold")
	}
	if step(22*time.Second, 50) != LevelWarn {
		t.Fatal("min hold")
	}
	if step(40*time.Second, 66) != LevelWarn {
		t.Fatal("66 stays yellow")
	}
	if step(41*time.Second, 64.9) != LevelOK {
		t.Fatal("64.9 green")
	}
	if step(42*time.Second, 95) != LevelCrit {
		t.Fatal("immediate escalation")
	}
}
