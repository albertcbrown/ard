package local

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/albertcbrown/ard/internal/executor"
	"github.com/albertcbrown/ard/internal/executor/workspace"
)

// imageTag is a content-addressed tag: it changes when any file or mode in
// the role directory changes.
func imageTag(stage, role, roleDir string) (string, error) {
	var files []string
	err := filepath.WalkDir(roleDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(files)
	h := sha256.New()
	for _, p := range files {
		rel, _ := filepath.Rel(roleDir, p)
		st, err := os.Stat(p)
		if err != nil {
			return "", err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return "", err
		}
		// hash.Hash writes never return an error.
		_, _ = fmt.Fprintf(h, "%s\x00%o\x00%d\x00", filepath.ToSlash(rel), st.Mode().Perm(), len(b))
		_, _ = h.Write(b)
	}
	return fmt.Sprintf("ard-role-%s-%s:%s", stage, role, hex.EncodeToString(h.Sum(nil))[:12]), nil
}

// runArgv builds the `docker run` argv. Secret values never appear: entries
// in modelEnv are passed by name and the value travels in the CLI's env.
func (l *Local) runArgv(h executor.Handle, cmd executor.Command, stdin bool) []string {
	a := []string{"run", "--rm", "--name", h.Container, "--init",
		"--user", fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid()),
		"--cap-drop", "ALL", "--security-opt", "no-new-privileges", "--tmpfs", "/tmp",
		"--label", "ard.job=" + h.JobID,
		"--label", "ard.issue=" + strconv.Itoa(h.Issue),
		"--label", "ard.stage=" + h.Stage,
		"--label", "ard.role=" + h.Role,
	}
	if h.Network == executor.NetworkNone {
		a = append(a, "--network", "none")
	}
	work := h.Worktree + ":/work"
	if h.ReadOnly {
		work += ":ro"
	}
	a = append(a, "-v", work, "-v", h.RoleDir+":/role:ro")
	if h.SidecarDir != "" {
		a = append(a, "-v", h.SidecarDir+":/sidecar:ro")
	}
	if h.HistoryDir != "" {
		// Never writable. git needs safe.directory for a mount owned by another user.
		a = append(a, "-v", h.HistoryDir+":/history:ro",
			"-e", "GIT_CONFIG_COUNT=1", "-e", "GIT_CONFIG_KEY_0=safe.directory", "-e", "GIT_CONFIG_VALUE_0=/history")
	}
	if h.View.ConfigDir != "" {
		a = append(a, "-v", filepath.Join(h.Home, workspace.ConfigDirName)+":/ard-config")
	}
	if h.OutDir != "" {
		// Writable even when the worktree is :ro (Job.Output).
		a = append(a, "-v", h.OutDir+":/out")
	}
	a = append(a, "-w", "/work", "-e", "HOME=/tmp", "-e", "GOFLAGS=-buildvcs=false", "-e", "LANG=C.UTF-8", "-e", "GIT_TERMINAL_PROMPT=0")
	for _, kv := range executor.ArdEnv(h) {
		a = append(a, "-e", kv)
	}
	for _, kv := range cmd.Fixed {
		a = append(a, "-e", kv)
	}
	for _, kv := range cmd.Env {
		name, _, _ := strings.Cut(kv, "=")
		a = append(a, "-e", name)
	}
	if stdin {
		a = append(a, "-i")
	}
	a = append(a, h.Image, cmd.Path)
	return append(a, cmd.Args...)
}

func (l *Local) docker(ctx context.Context, args ...string) ([]byte, error) {
	c := exec.CommandContext(ctx, l.dockerBin, args...)
	c.Env = os.Environ()
	return c.CombinedOutput()
}

// ensureImage builds the role image unless the tag already exists. Build
// output is appended to logPath.
func (l *Local) ensureImage(ctx context.Context, j executor.Job, logPath string) (string, error) {
	tag, err := imageTag(j.Stage, j.Role, j.RoleDir)
	if err != nil {
		return "", fmt.Errorf("hash role dir: %w", err)
	}
	if err := l.checkDocker(ctx); err != nil {
		return "", err
	}
	if _, err := l.docker(ctx, "image", "inspect", tag); err == nil {
		return tag, nil
	}
	bctx, cancel := context.WithTimeout(ctx, l.buildTimeout)
	defer cancel()
	args := []string{"build", "-t", tag}
	if l.agentImage != "" {
		// Role Dockerfiles that build on the agent image take it as AGENT_IMAGE.
		args = append(args, "--build-arg", "AGENT_IMAGE="+l.agentImage)
	}
	out, err := l.docker(bctx, append(args, "-f", j.Dockerfile, j.RoleDir)...)
	if f, ferr := os.OpenFile(logPath, os.O_APPEND|os.O_WRONLY, 0o600); ferr == nil {
		// The log is diagnostic; the docker error is returned regardless.
		_, _ = f.Write(out)
		_ = f.Close()
	}
	if err != nil {
		if derr := l.daemonDown(context.WithoutCancel(ctx)); derr != nil {
			return "", derr
		}
		if t := buildTail(ctx, out); t != "" {
			return "", fmt.Errorf("docker build %s: %w: %s", tag, err, t)
		}
		return "", fmt.Errorf("docker build %s: %w", tag, err)
	}
	return tag, nil
}

// ensurePulled makes the default agent image available. A local image (an
// image ID, or a digest already pulled) is used as is; otherwise a digest ref
// is pulled. Output is appended to logPath.
func (l *Local) ensurePulled(ctx context.Context, ref, logPath string) error {
	if err := l.checkDocker(ctx); err != nil {
		return err
	}
	if _, err := l.docker(ctx, "image", "inspect", ref); err == nil {
		return nil
	}
	if !strings.Contains(ref, "@") {
		return fmt.Errorf("agent image %s is not present locally and cannot be pulled", ref)
	}
	pctx, cancel := context.WithTimeout(ctx, l.buildTimeout)
	defer cancel()
	out, err := l.docker(pctx, "pull", ref)
	if f, ferr := os.OpenFile(logPath, os.O_APPEND|os.O_WRONLY, 0o600); ferr == nil {
		// The log is diagnostic; the docker error is returned regardless.
		_, _ = f.Write(out)
		_ = f.Close()
	}
	if err != nil {
		return fmt.Errorf("docker pull %s: %w", ref, err)
	}
	return nil
}

func (l *Local) dockerKill(sig string, h executor.Handle) {
	ctx, cancel := context.WithTimeout(context.Background(), 20e9)
	defer cancel()
	// Best-effort: the container may already be gone.
	_, _ = l.docker(ctx, "kill", "--signal", sig, h.Container)
}

func (l *Local) dockerRunning(ctx context.Context, h executor.Handle) bool {
	out, err := l.docker(ctx, "inspect", "-f", "{{.State.Running}}", h.Container)
	return err == nil && strings.TrimSpace(string(out)) == "true"
}

// ContainerCPU reports each named container's current CPU in percent of one
// core, as `docker stats` prints it. A container that is not running is
// absent from the result. The call is bounded by a short timeout.
func (l *Local) ContainerCPU(ctx context.Context, names []string) (map[string]float64, error) {
	if len(names) == 0 {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(ctx, l.statsTimeout)
	defer cancel()
	args := append([]string{"stats", "--no-stream", "--format", "{{.Name}} {{.CPUPerc}}"}, names...)
	out, err := l.docker(ctx, args...)
	if err != nil {
		return nil, fmt.Errorf("docker stats: %w", err)
	}
	return ParseDockerStats(string(out)), nil
}

// ParseDockerStats parses lines of "name 12.34%". Lines that are not a name
// and a percentage ("--", garbage, blank) are skipped.
func ParseDockerStats(out string) map[string]float64 {
	m := map[string]float64{}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) != 2 || !strings.HasSuffix(f[1], "%") {
			continue
		}
		v, err := strconv.ParseFloat(strings.TrimSuffix(f[1], "%"), 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			continue
		}
		m[f[0]] = v
	}
	return m
}

// VerifiedPID reports whether h is a host job whose recorded process is
// still the one we started (a reused pid has another start time).
func VerifiedPID(h executor.Handle) bool { return h.Kind != "docker" && h.PID > 1 && verified(h) }
