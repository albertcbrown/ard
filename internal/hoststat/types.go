// Package hoststat samples the machine ard runs on (CPU, memory, disk free)
// and classifies each reading as ok, warn or crit for the command center's
// header. Only probe.go imports the third-party probe library.
package hoststat

// Level is the health of one reading.
type Level int

// LevelUnknown, LevelOK, LevelWarn and LevelCrit are the values of Level, from
// no fresh reading up to critical.
const (
	LevelUnknown Level = iota // no fresh reading
	LevelOK
	LevelWarn
	LevelCrit
)

// Thresholds. Enter values escalate; exit values are where a level may fall
// back (hysteresis). CPU and RAM are percentages; disk mixes percent and GiB.
const (
	CPUWarnEnter, CPUCritEnter = 70.0, 90.0
	CPUWarnExit, CPUCritExit   = 65.0, 85.0
	MemWarnEnter, MemCritEnter = 80.0, 90.0
	MemWarnExit, MemCritExit   = 77.0, 87.0

	// Free-space percent (volumes under BigVolume).
	DiskWarnPct, DiskCritPct         = 15.0, 10.0
	DiskWarnPctExit, DiskCritPctExit = 16.0, 11.0
	// Free-space GiB (all volumes).
	DiskWarnGiB, DiskCritGiB         = 20.0, 5.0
	DiskWarnGiBExit, DiskCritGiBExit = 21.0, 6.0

	// BigVolume is the size from which only the GiB rule applies.
	BigVolume uint64 = 1 << 40

	GiB = float64(1 << 30)
)

// Volume is one filesystem's free space.
type Volume struct {
	Path  string
	Free  uint64
	Total uint64
	Level Level
}

// HostView is the latest sample set. The zero value is all unknown.
type HostView struct {
	// Present is true when a sampler produced this view; a zero HostView
	// (no sampler wired) is not shown at all.
	Present  bool
	CPU      float64 // percent, 10 s mean
	CPULevel Level
	MemUsed  uint64
	MemTotal uint64
	MemPct   float64
	MemLevel Level
	Volumes  []Volume
	Worst    int   // index into Volumes of the headline volume; -1 when none
	Disk     Level // level of the worst volume
	CPUHist  []float64
	MemHist  []float64
	// ArdCPU is the controller process tree's CPU as a share of the whole
	// machine (percent of one core summed over the tree, divided by the
	// logical CPU count, the scale of CPU). Valid only when ArdCPUOK.
	ArdCPU   float64
	ArdCPUOK bool
	// Jobs is the same share per running job, by job ID. Empty under k8s.
	Jobs map[string]JobCPU
	// Hidden is set by the snapshot when meters must not be shown (k8s).
	Hidden bool
}

// WorstVolume returns the headline volume.
func (h HostView) WorstVolume() (Volume, bool) {
	if h.Worst < 0 || h.Worst >= len(h.Volumes) {
		return Volume{}, false
	}
	return h.Volumes[h.Worst], true
}

// JobTarget names one running job for the CPU sampler. Container is set for
// a Docker job; otherwise PID is the verified host process.
type JobTarget struct {
	ID        string
	PID       int
	Container string
}

// JobCPU is one job's CPU share of the machine, in percent. OK is false
// when the job could not be read.
type JobCPU struct {
	Pct float64
	OK  bool
}
