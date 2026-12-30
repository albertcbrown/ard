// Package executor defines the contract for running one agent job somewhere
// and reporting back. It holds plain data types only and imports nothing from
// config, state, agent or github, so other executors (Kubernetes, Phase 3)
// can implement the same five calls.
package executor

import (
	"context"
	"io"
	"time"
)

// Executor runs one agent job. The controller keeps the Handle (as JSON) and
// passes it back on every call; the executor keeps no durable state.
type Executor interface {
	// Prepare creates the workspace, writes inputs and opens log files. It
	// starts no process.
	Prepare(ctx context.Context, j Job) (Handle, error)
	// Start launches c without blocking. The ctx does not bound the process:
	// only the job deadline and Cleanup stop it.
	Start(ctx context.Context, h Handle, c Command) (Handle, error)
	Status(ctx context.Context, h Handle) (Status, error)
	Logs(ctx context.Context, h Handle, o LogsOptions) (io.ReadCloser, error)
	// Cleanup stops the process if needed and removes the workspace. It never
	// deletes logs and is idempotent.
	Cleanup(ctx context.Context, h Handle, o CleanupOptions) error
}

// Restarter is an optional Executor capability: Restart runs c on a job that
// has exited normally, in the same worktree and logs (appended), with the
// remaining time of the original deadline. An executor that cannot do this
// does not implement it, or returns ErrNoRestart.
type Restarter interface {
	Restart(ctx context.Context, h Handle, c Command) (Handle, error)
}

// Job describes one run.
// Network is the role's network setting as the executor sees it.
type Network string

const (
	NetworkOn       Network = ""         // zero value: today's behaviour
	NetworkAdvisory Network = "advisory" // role says false; not enforced
	NetworkNone     Network = "none"     // role says false; enforced (part 2)
)

// Job describes one unit of work for an Executor: the repository and ref to
// check out, the role and stage to run, its inputs, network setting and timeout.
type Job struct {
	ID         string  // ULID minted at claim; ^[0-9A-Za-z]{1,64}$
	Repo       string  // "owner/repo"
	Issue      int     // 0 = scanner run with no issue
	Stage      string  // "scanner" | "triage" | "worker" | "review"
	Role       string  // ^[a-z0-9][a-z0-9-]*$
	RepoDir    string  // abs path of the controller's clone, already fetched
	Ref        string  // commit-ish resolved in RepoDir; the worktree is detached at it
	RoleDir    string  // abs host path of the role directory
	Dockerfile string  // abs host path; "" = host subprocess
	Sidecar    Sidecar // zero = none; the executor clones, pins and mounts it read-only
	ReadOnly   bool    // worktree read-only: Docker mounts :ro, host chmod -R a-w after Prepare
	Network    Network // from the role's network setting; never from the agent
	Inputs     []File  // written into the worktree by Prepare
	// Scrub lists repo-relative paths Prepare removes from the worktree after
	// checkout and before Start, so a file at Ref cannot pass for this job's
	// own output. Use it for the job's role file: close-out then trusts that
	// file only if it exists, because the agent wrote it. Each path must be a
	// file directly under .ard/<Issue>/ (Issue >= 1).
	Scrub []string
	// ScrubDirs lists repo-relative directories Prepare removes whole, after
	// checkout, so the agent never sees them. Each must be exactly
	// .ard/<Issue>/logs (Issue >= 1).
	ScrubDirs []string
	Timeout   time.Duration // > 0
	// TrustedInput: the job reads no untrusted input (a deterministic
	// scanner); only valid with Stage "scanner". The zero value means it
	// does, so a builder that forgets the field gets the host-mode warning.
	TrustedInput bool
	// RequireContainer: the job's agent runs only in a container (kimi). A
	// local executor that would run it on the host fails Prepare with
	// ErrContainerRequired.
	RequireContainer bool
	// History: the job may read the repository's full git history, read-only
	// (Docker only; host mode does not enforce it),
	// at Paths.History (and $ARD_HISTORY). Only valid with Stage "scanner".
	History bool
	// Output: create an empty, job-owned output directory the job can write
	// even when ReadOnly (Paths.Out, $ARD_OUT). Only valid with Stage
	// "scanner": an LLM scanner writes its findings there.
	Output bool
	// RoleSource is where the role directory lives in the config repository
	// at the config commit. Only the Kubernetes executor reads it: its pod
	// fetches the role itself instead of mounting RoleDir.
	RoleSource RoleSource
}

// RoleSource names the role directory in the repository: the config commit
// and the directory within it.
type RoleSource struct{ SHA, Path string }

// Sidecar is a read-only companion repo the executor clones for the job.
type Sidecar struct {
	Name string // config key, for messages
	Repo string // "owner/name"
	Ref  string // branch, tag or full 40-hex SHA (gitref.Check)
}

// File is a worktree-relative file written 0644 by Prepare.
type File struct {
	Path string
	Data []byte
}

// Paths are the locations as the job process sees them. ConfigDir is the
// job's empty agent-CLI config dir (host: <home>/.claude; Docker:
// /ard-config); it is empty on a handle stored before it existed.
//
// History is the bare clone with all fetched refs, read-only (enforced only by
// the Docker mount; host mode gives the writable live clone); empty when the
// job has no History. Out is the job's writable output dir (host: <home>/out;
// Docker and Kubernetes: /out); empty when the job has no Output. A Kubernetes executor must supply a read-only copy
// (for example an init container running git clone --mirror, or a bundle
// volume) at the same place.
type Paths struct{ Work, Role, Sidecar, ConfigDir, History, Out string }

// Command is what to run. Paths must come from Handle.View.
type Command struct {
	Path string
	Args []string
	Env  []string // "NAME=value" secrets; only names the executor allows (AllowEnv)
	// Fixed holds non-secret "NAME=value" settings the CLI needs (for example
	// an agent adapter's config dir). Only names on the executor's AllowFixed
	// list are accepted; the executor's own names, GitHub credentials and
	// secret-shaped names are always refused.
	Fixed []string
	Stdin io.Reader
}

// Handle identifies a prepared or running job. It is JSON-serialisable and
// holds no env values or secrets.
type Handle struct {
	JobID, Kind         string // Kind: "host" | "docker"
	Issue               int
	Stage, Role         string
	Worktree, Home      string
	RepoDir             string
	BaseSHA             string
	LogPath, StdoutPath string
	View                Paths
	Image, Container    string
	PID                 int
	ProcStart           string
	PreparedAt          time.Time
	StartedAt, Deadline time.Time
	ReadOnly            bool
	Network             Network // copied from Job by Prepare
	Timeout             time.Duration
	RoleDir, SidecarDir string  // host paths; SidecarDir is the executor's output (<Home>/sidecar), "" = none
	Sidecar             Sidecar // copied from Job; zero on a handle stored before sidecars
	SidecarSHA          string  // the commit the job sees; "" = no sidecar
	TrustedInput        bool    // copied from Job by Prepare
	HistoryDir          string  // host path of the git history mounted read-only, "" = none
	OutDir              string  // host path of the job's output dir (Job.Output), "" = none or stored before it existed
	// Scrubbed lists the Job.Scrub paths Prepare removed from the worktree.
	// Close-out trusts an unchanged role file only if it is listed here.
	Scrubbed []string
}

// WorkEntry is one entry of an executor's shared work directory.
type WorkEntry struct {
	Name, Path string
	ModTime    time.Time
}

// State is the lifecycle state of a job.
type State string

// The State values below are the lifecycle states of a job, from Prepared to Gone.
const (
	Prepared State = "prepared"
	Running  State = "running"
	Exited   State = "exited"
	TimedOut State = "timed_out"
	// Orphaned: alive with a verified start time but not tracked by this
	// process (the controller restarted).
	Orphaned State = "orphaned"
	// Gone: not tracked and not alive; no exit code known.
	Gone State = "gone"
)

// Terminal reports whether the job will not change state again.
func (s State) Terminal() bool { return s == Exited || s == TimedOut || s == Gone }

// Status is a snapshot of a job.
type Status struct {
	State      State
	ExitCode   int    // -1 if killed by a signal
	Signal     string // e.g. "killed"; "" if exited normally
	Alive      bool
	LastOutput time.Time // mtime of the combined log
	StartedAt  time.Time
	FinishedAt time.Time
	Reason     string
	// End says why a Gone job ended without an exit code from the agent.
	// Empty for every other state.
	End End
	// OutsideWrites lists stray entries a host job left in the shared work
	// directory outside its worktree; the executor has removed them.
	OutsideWrites []string
}

// End is the reason a job is Gone with no agent exit.
type End string

const (
	EndEvicted     End = "evicted"      // pod evicted, deleted, never scheduled or image not pulled
	EndCloneFailed End = "clone_failed" // the pre step could not fetch inputs (transient)
	EndPrepFailed  End = "prep_failed"  // the pre step failed permanently
	EndNoResult    End = "no_result"    // the agent ended but its result never arrived
	EndBadResult   End = "bad_result"   // the result archive was unsafe or over a limit
)

// LogStream selects which log file Logs reads.
type LogStream int

// Combined and Stdout select which log file Logs reads: Combined is the
// combined log (Handle.LogPath), Stdout is the stdout-only file (Handle.StdoutPath).
const (
	Combined LogStream = iota
	Stdout
)

// LogsOptions selects a stream and an optional tail.
type LogsOptions struct {
	Stream    LogStream
	TailLines int // 0 = whole file
}

// CleanupOptions tunes Cleanup.
type CleanupOptions struct {
	KeepWorktree bool
	// WithSteps also removes the job's step entries (<id>t<n>, <id>f<n> and
	// their homes), found by name. Only retention sets it: a worker's own
	// mid-run cleanups must not touch steps that are still in use.
	WithSteps bool
}

// WaitFor polls Status until the state is terminal or ctx ends.
func WaitFor(ctx context.Context, ex Executor, h Handle, every time.Duration) (Status, error) {
	if every <= 0 {
		every = 100 * time.Millisecond
	}
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		st, err := ex.Status(ctx, h)
		if err != nil {
			return st, err
		}
		if st.State.Terminal() {
			return st, nil
		}
		select {
		case <-ctx.Done():
			return st, ctx.Err()
		case <-t.C:
		}
	}
}
