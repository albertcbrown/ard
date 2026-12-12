package hoststat

import "time"

// minHold is how long a level must stand before it may fall.
const minHold = 10 * time.Second

// tracker keeps a level with hysteresis and a minimum hold.
type tracker struct {
	level Level
	since time.Time
}

// step moves the level given the raw targets: up is the level the value
// reaches on the enter thresholds, down is the level it keeps on the exit
// thresholds. Escalation is immediate; a fall waits for minHold.
func (t *tracker) step(now time.Time, up, down Level) Level {
	switch {
	case t.level == LevelUnknown:
		t.level, t.since = up, now
	case up > t.level:
		t.level, t.since = up, now
	case down < t.level && now.Sub(t.since) >= minHold:
		t.level, t.since = down, now
	}
	return t.level
}

func pctLevels(v, warnIn, critIn, warnOut, critOut float64) (up, down Level) {
	up, down = LevelOK, LevelOK
	switch {
	case v >= critIn:
		up = LevelCrit
	case v >= warnIn:
		up = LevelWarn
	}
	switch {
	case v >= critOut:
		down = LevelCrit
	case v >= warnOut:
		down = LevelWarn
	}
	return up, down
}

// CPULevels classifies a CPU percent.
func CPULevels(v float64) (up, down Level) {
	return pctLevels(v, CPUWarnEnter, CPUCritEnter, CPUWarnExit, CPUCritExit)
}

// MemLevels classifies a memory percent.
func MemLevels(v float64) (up, down Level) {
	return pctLevels(v, MemWarnEnter, MemCritEnter, MemWarnExit, MemCritExit)
}

// DiskLevels classifies free space on a volume of the given size. Under
// BigVolume the stricter of percent and GiB wins; from BigVolume up only GiB
// counts. The exit level uses the higher exit thresholds.
func DiskLevels(free, total uint64) (up, down Level) {
	freeGiB := float64(free) / GiB
	lv := func(warnGiB, critGiB, warnPct, critPct float64) Level {
		l := LevelOK
		if freeGiB < critGiB {
			l = LevelCrit
		} else if freeGiB < warnGiB {
			l = LevelWarn
		}
		if total > 0 && total < BigVolume {
			p := float64(free) / float64(total) * 100
			if p < critPct {
				l = LevelCrit
			} else if p < warnPct && l < LevelWarn {
				l = LevelWarn
			}
		}
		return l
	}
	return lv(DiskWarnGiB, DiskCritGiB, DiskWarnPct, DiskCritPct),
		lv(DiskWarnGiBExit, DiskCritGiBExit, DiskWarnPctExit, DiskCritPctExit)
}
