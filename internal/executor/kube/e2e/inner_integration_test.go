//go:build integration && unix

package e2e

import (
	"bytes"
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/albertcbrown/ard/internal/closeout"
	"github.com/albertcbrown/ard/internal/committer"
	"github.com/albertcbrown/ard/internal/effects"
	"github.com/albertcbrown/ard/internal/executor"
	"github.com/albertcbrown/ard/internal/executor/kube"
	"github.com/albertcbrown/ard/internal/executor/kube/api"
	"github.com/albertcbrown/ard/internal/executor/local"
	"github.com/albertcbrown/ard/internal/executor/workspace"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/gitx"
	"github.com/albertcbrown/ard/internal/gitx/gittest"
	"github.com/albertcbrown/ard/internal/jobpod"
	"github.com/albertcbrown/ard/internal/redact"
	"github.com/albertcbrown/ard/internal/worker"
)

// stubAgent (testdata/stub-agent.sh) runs in the agent image's sh; its first
// argument picks the mode (hello, sleep, probe, net).
//
//go:embed testdata/stub-agent.sh
var stubAgent string

func stubCmd(mode string, args ...string) executor.Command {
	return executor.Command{Path: "/bin/sh", Args: append([]string{"-c", stubAgent, "stub-agent", mode}, args...)}
}

// fakeTokens mints random read tokens and tracks which are live.
type fakeTokens struct {
	mu      sync.Mutex
	live    map[string]bool
	minted  []string
	revoked []string
}

func (f *fakeTokens) MintReadToken(_ context.Context, _ []github.Repo) (github.ScopedToken, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return github.ScopedToken{}, err
	}
	v := hex.EncodeToString(b)
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.live == nil {
		f.live = map[string]bool{}
	}
	f.live[v] = true
	f.minted = append(f.minted, v)
	return github.ScopedToken{Value: v, ExpiresAt: time.Now().Add(time.Hour)}, nil
}

func (f *fakeTokens) RevokeToken(_ context.Context, v string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.live, v)
	f.revoked = append(f.revoked, v)
	return nil
}

func (f *fakeTokens) valid(v string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return v != "" && f.live[v]
}

func needInner(t *testing.T) {
	t.Helper()
	if os.Getenv("ARD_E2E_INNER") != "1" {
		t.Skip("runs only in the harness pod (ARD_E2E_INNER=1)")
	}
}

// syncBuffer is a log sink the executor's goroutines write while the test reads.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

const (
	roleDir     = ".ard/workers/engineer"
	reviewerDir = ".ard/reviewers/eng-review"
)

// rig is the controller side of one inner test: the fixture repository, the
// harness's git server, the workspace and the Kubernetes executor.
type rig struct {
	t       *testing.T
	root    string // scratch: srv/, clone/, ard/
	clone   string
	sha     string
	ns      string
	client  api.Client
	toks    *fakeTokens // the job's read tokens (the executor mints them)
	push    *fakeTokens // the controller's push token (the installation token's stand-in)
	git     gitSrv
	gitBase string
	log     *syncBuffer // the executor's slog output (also on stderr)
	ex      *kube.Executor
}

// fixture builds the fixture repository under root: a bare remote served as
// srv/<fixtureRep>.git and a clone whose main holds the role directory.
func fixture(t *testing.T, root string) (clone, sha string) {
	t.Helper()
	bare, seed := filepath.Join(root, "remote.git"), filepath.Join(root, "seed")
	clone = filepath.Join(root, "clone")
	gittest.Run(t, root, "init", "--bare", "--initial-branch=main", bare)
	gittest.Run(t, root, "init", "--initial-branch=main", seed)
	if err := os.MkdirAll(filepath.Join(seed, roleDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(seed, roleDir, "prompt.txt"), []byte("prompt\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A reviewer role too, for the read-only job.
	if err := os.MkdirAll(filepath.Join(seed, reviewerDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(seed, reviewerDir, "prompt.txt"), []byte("review\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gittest.Run(t, seed, "add", "-A")
	gittest.Run(t, seed, "commit", "-m", "role")
	gittest.Run(t, seed, "push", bare, "main")
	gittest.Run(t, root, "clone", bare, clone)
	sha = strings.TrimSpace(gittest.Run(t, clone, "rev-parse", "HEAD"))
	srv := filepath.Join(root, "srv", filepath.Dir(fixtureRep))
	if err := os.MkdirAll(srv, 0o755); err != nil {
		t.Fatal(err)
	}
	served := filepath.Join(srv, filepath.Base(fixtureRep)+".git")
	gittest.Run(t, root, "clone", "--bare", bare, served)
	// Pushes (the server lets only the push token reach receive-pack): no
	// deletes, no force-pushes, and only worker branches of issue 7.
	for _, kv := range [][2]string{{"http.receivepack", "true"}, {"receive.denyDeletes", "true"}, {"receive.denyNonFastForwards", "true"}} {
		gittest.Run(t, served, "config", kv[0], kv[1])
	}
	if err := os.WriteFile(filepath.Join(served, "hooks", "pre-receive"), []byte(preReceive), 0o755); err != nil {
		t.Fatal(err)
	}
	return clone, sha
}

// preReceive is the served repository's hook: it refuses every ref but the
// worker branches of issue 7, and any delete or non-fast-forward update.
const preReceive = `#!/bin/sh
z=0000000000000000000000000000000000000000
while read old new ref; do
	case $ref in
	refs/heads/worker/engineer-7-*) ;;
	*) echo "e2e: refusing a push to $ref" >&2; exit 1 ;;
	esac
	if [ "$new" = "$z" ]; then echo "e2e: refusing to delete $ref" >&2; exit 1; fi
	if [ "$old" != "$z" ] && ! git merge-base --is-ancestor "$old" "$new"; then
		echo "e2e: refusing a force-push to $ref" >&2; exit 1
	fi
done
`

// newRig builds a rig. With a fresh root it builds the fixture and starts the
// git server; with fresh=false (a restarted controller) it reuses root's
// fixture and serves nothing, as no new pod needs to fetch. httpc, if set, is
// the executor's result-pull client.
func newRig(t *testing.T, root string, fresh bool, httpc *http.Client) *rig {
	t.Helper()
	r := &rig{t: t, root: root, ns: os.Getenv("ARD_K8S_NAMESPACE"), toks: &fakeTokens{}, push: &fakeTokens{}, log: &syncBuffer{}}
	if fresh {
		r.clone, r.sha = fixture(t, root)
		r.git = gitServer(t, filepath.Join(root, "srv"), r.toks.valid, r.push.valid)
		r.gitBase = r.git.Base
	} else {
		r.clone = filepath.Join(root, "clone")
		r.sha = strings.TrimSpace(gittest.Run(t, r.clone, "rev-parse", "HEAD"))
		r.gitBase = "http://" + net.JoinHostPort(os.Getenv("ARD_E2E_POD_IP"), fmt.Sprint(gitPort))
	}
	var err error
	if r.client, err = api.InCluster(api.RESTOptions{}); err != nil {
		t.Fatal(err)
	}
	ws, err := workspace.New(workspace.Options{Root: filepath.Join(root, "ard"), Git: local.ExecGit(""), CloneDir: r.clone,
		Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	if err != nil {
		t.Fatal(err)
	}
	r.ex, err = kube.New(kube.Options{Client: r.client, Tokens: r.toks, WS: ws, Namespace: r.ns,
		Instance: os.Getenv("ARD_K8S_INSTANCE"), Repo: fixtureRep, AgentImage: os.Getenv("ARD_K8S_AGENT_IMAGE"),
		PodImage: os.Getenv("ARD_K8S_POD_IMAGE"), GitBase: r.gitBase, HTTP: httpc,
		PreBudget: 2 * time.Minute, ResultGrace: 30 * time.Second, Poll: 2 * time.Second,
		Log: slog.New(slog.NewTextHandler(io.MultiWriter(os.Stderr, r.log), nil))})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// start prepares and starts one stub-agent job. It registers no cleanup.
func (r *rig) start(id string, network executor.Network, timeout time.Duration, c executor.Command) executor.Handle {
	t := r.t
	t.Helper()
	ctx := context.Background()
	h, err := r.ex.Prepare(ctx, executor.Job{ID: id, Repo: fixtureRep, Issue: 7, Stage: "worker", Role: "engineer",
		RepoDir: r.clone, Ref: "HEAD", RoleDir: filepath.Join(r.clone, roleDir), Network: network,
		RoleSource: executor.RoleSource{SHA: r.sha, Path: roleDir}, Scrub: []string{".ard/7/worker-engineer.md"},
		Timeout: timeout})
	if err != nil {
		t.Fatal(err)
	}
	if h, err = r.ex.Start(ctx, h, c); err != nil {
		t.Fatal(err)
	}
	return h
}

// cleanupOnce registers Cleanup for h and returns it for an earlier call.
func (r *rig) cleanupOnce(h executor.Handle) func() {
	var once sync.Once
	f := func() {
		once.Do(func() {
			if err := r.ex.Cleanup(context.Background(), h, executor.CleanupOptions{}); err != nil {
				r.t.Errorf("cleanup %s: %v", h.JobID, err)
			}
		})
	}
	r.t.Cleanup(f)
	return f
}

// wait polls Status until the job is terminal.
func (r *rig) wait(h executor.Handle, d time.Duration) executor.Status {
	r.t.Helper()
	var st executor.Status
	var err error
	for deadline := time.Now().Add(d); time.Now().Before(deadline); time.Sleep(3 * time.Second) {
		if st, err = r.ex.Status(context.Background(), h); err != nil {
			r.t.Fatal(err)
		}
		if st.State.Terminal() {
			if st.End != "" {
				r.podLogs(h)
			}
			return st
		}
	}
	r.t.Fatalf("job %s not terminal after %s: %+v", h.JobID, d, st)
	return st
}

// podLogs logs the pre and post containers' output of h's pod, if it still
// exists, for a job that ended without a result.
func (r *rig) podLogs(h executor.Handle) {
	for _, c := range []string{jobpod.ContainerPre, jobpod.ContainerPost} {
		rc, err := r.client.PodLogs(context.Background(), r.ns, jobpod.PodName(h.JobID), c, time.Time{})
		if err != nil {
			r.t.Logf("%s log of %s: %v", c, h.JobID, err)
			continue
		}
		b, _ := io.ReadAll(io.LimitReader(rc, 64<<10))
		rc.Close()
		r.t.Logf("%s log of %s:\n%s", c, h.JobID, b)
	}
}

// waitAgentRunning waits until the agent container of h's pod is running and
// returns the pod.
func (r *rig) waitAgentRunning(h executor.Handle, d time.Duration) *api.Pod {
	r.t.Helper()
	for deadline := time.Now().Add(d); time.Now().Before(deadline); time.Sleep(2 * time.Second) {
		p, err := r.client.GetPod(context.Background(), r.ns, jobpod.PodName(h.JobID))
		if err != nil {
			continue
		}
		for _, c := range p.Status.ContainerStatuses {
			if c.Name == jobpod.ContainerAgent && c.State.Running != nil {
				return p
			}
		}
	}
	r.t.Fatalf("agent of %s not running after %s", h.JobID, d)
	return nil
}

// waitPodGone waits until the pod named name is not found.
func (r *rig) waitPodGone(name string, d time.Duration) {
	r.t.Helper()
	for deadline := time.Now().Add(d); time.Now().Before(deadline); time.Sleep(2 * time.Second) {
		if _, err := r.client.GetPod(context.Background(), r.ns, name); errors.Is(err, api.ErrNotFound) {
			return
		}
	}
	r.t.Fatalf("pod %s still exists after %s", name, d)
}

func (r *rig) stdout(h executor.Handle) string {
	r.t.Helper()
	rc, err := r.ex.Logs(context.Background(), h, executor.LogsOptions{Stream: executor.Stdout})
	if err != nil {
		r.t.Fatal(err)
	}
	defer rc.Close()
	b, _ := io.ReadAll(rc)
	return string(b)
}

// TestInnerHold keeps the harness pod, and with it the -home claim, alive for the
// ReadWriteOncePod scenario.
func TestInnerHold(t *testing.T) {
	needInner(t)
	time.Sleep(75 * time.Second)
}

func scratch(t *testing.T) string {
	t.Helper()
	d, err := os.MkdirTemp("/var/tmp", "e2e-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { workspace.RemoveAllWritable(d) })
	return d
}

// TestInnerHappyPath runs one stub-agent job through the Kubernetes executor: the
// pod fetches (pre) from the fixture remote with a read token, the agent runs with no
// token or key, the controller pulls the result, and Cleanup removes the pod, its
// Secret and the token.
func TestInnerHappyPath(t *testing.T) {
	needInner(t)
	ctx := context.Background()
	r := newRig(t, scratch(t), true, nil)
	h := r.start("01E2EHAPPYPATH00000000000", executor.NetworkAdvisory, 3*time.Minute, stubCmd("hello"))
	cleanup := r.cleanupOnce(h)
	podName := jobpod.PodName(h.JobID)

	st := r.wait(h, 8*time.Minute)
	if st.State != executor.Exited || st.ExitCode != 0 {
		t.Fatalf("status = %+v, want Exited 0", st)
	}
	if b, err := os.ReadFile(filepath.Join(h.Worktree, "hello.txt")); err != nil || strings.TrimSpace(string(b)) != "hello" {
		t.Fatalf("pulled result lacks hello.txt: %q %v", b, err)
	}
	if _, err := os.Stat(filepath.Join(h.Worktree, ".ard/7/worker-engineer.md")); err != nil {
		t.Fatalf("pulled result lacks the role file: %v", err)
	}

	// AgentHasNoToken: the agent's stdout (teed) holds none of the secrets.
	out := r.stdout(h)
	if !strings.Contains(out, "== done") {
		t.Fatalf("the agent's output is missing or truncated:\n%s", out)
	}
	r.toks.mu.Lock()
	minted := append([]string(nil), r.toks.minted...)
	r.toks.mu.Unlock()
	if len(minted) != 1 {
		t.Fatalf("minted %d tokens, want 1", len(minted))
	}
	for _, secret := range []string{minted[0], b64(minted[0])} {
		if strings.Contains(out, secret) {
			t.Fatalf("the agent's output contains the read token (or its base64 form)")
		}
	}
	sec := out[strings.Index(out, "== secrets"):]
	for _, bad := range []string{"/var/run/ard", "/var/run/secrets"} {
		if strings.Contains(sec, bad+"\n") {
			t.Errorf("%s exists in the agent container:\n%s", bad, sec)
		}
	}
	if m := out[strings.Index(out, "== mountinfo"):strings.Index(out, "== proc")]; strings.Contains(m, "tmpfs") && strings.Contains(m, "secret") {
		t.Errorf("a secret-backed mount is visible to the agent:\n%s", m)
	}

	// The Pod spec: the agent container mounts no Secret volume and no token.
	pod, err := r.client.GetPod(ctx, r.ns, podName)
	if err != nil {
		t.Fatal(err)
	}
	secretVols := map[string]bool{}
	for _, v := range pod.Spec.Volumes {
		if v.Secret != nil {
			secretVols[v.Name] = true
		}
	}
	for _, c := range pod.Spec.Containers {
		if c.Name != jobpod.ContainerAgent {
			continue
		}
		for _, m := range c.VolumeMounts {
			if secretVols[m.Name] {
				t.Errorf("agent mounts Secret volume %s", m.Name)
			}
		}
	}
	if pod.Spec.AutomountServiceAccountToken == nil || *pod.Spec.AutomountServiceAccountToken {
		t.Errorf("automountServiceAccountToken is not false")
	}

	// Cleanup removes the pod, the Secret and the token.
	cleanup()
	r.waitPodGone(podName, 2*time.Minute)
	if r.toks.valid(minted[0]) {
		t.Errorf("the read token is still live after Cleanup")
	}
	if err := exec.Command("git", "ls-remote", strings.Replace(r.gitBase, "http://", "http://x-access-token:"+minted[0]+"@", 1)+"/"+fixtureRep+".git").Run(); err == nil {
		t.Errorf("the git server still accepts the revoked token")
	}
}

// wrongKey replaces the bearer key of every result pull with another valid-looking
// key, and records the real key and each response status.
type wrongKey struct {
	mu     sync.Mutex
	wrong  string
	real   []string
	status []int
}

func (w *wrongKey) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	w.mu.Lock()
	w.real = append(w.real, strings.TrimPrefix(req.Header.Get("Authorization"), "Bearer "))
	w.mu.Unlock()
	req.Header.Set("Authorization", "Bearer "+w.wrong)
	resp, err := http.DefaultTransport.RoundTrip(req)
	if err == nil {
		w.mu.Lock()
		w.status = append(w.status, resp.StatusCode)
		w.mu.Unlock()
	}
	return resp, err
}

// TestInnerWrongKey runs a job whose controller pulls the result with a key that
// is not the pod's: post refuses every pull with 401, nothing is unpacked, the
// job ends Gone (no_result) once the result grace runs out, and neither key
// appears in the executor's log, the job's logs, the done reason or post's log.
func TestInnerWrongKey(t *testing.T) {
	needInner(t)
	ctx := context.Background()
	wrong, err := jobpod.NewKey()
	if err != nil {
		t.Fatal(err)
	}
	wk := &wrongKey{wrong: wrong}
	r := newRig(t, scratch(t), true, &http.Client{Transport: wk, Timeout: time.Minute})
	h := r.start("01E2EWRONGKEY000000000000", executor.NetworkAdvisory, time.Minute, stubCmd("hello"))
	r.cleanupOnce(h)
	podName := jobpod.PodName(h.JobID)

	st := r.wait(h, 8*time.Minute)
	wk.mu.Lock()
	real, status := append([]string(nil), wk.real...), append([]int(nil), wk.status...)
	wk.mu.Unlock()
	t.Logf("status = %+v; pulls: %d, response codes: %v", st, len(status), status)
	if st.State != executor.Gone || st.End != executor.EndNoResult {
		t.Errorf("status = %+v, want Gone with end %q", st, executor.EndNoResult)
	}
	// The reason is the last pull's error: a 401, or a refused connection when
	// post's own deadline (also Deadline+ResultGrace) ended it first.
	if len(status) == 0 {
		t.Fatal("the controller never reached post")
	}
	for _, c := range status {
		if c != http.StatusUnauthorized {
			t.Errorf("post answered %d to a wrong key, want 401 every time", c)
		}
	}
	if len(real) == 0 || real[0] == "" || real[0] == wrong {
		t.Fatalf("the executor's own key was not seen (%d pulls)", len(real))
	}
	// Nothing unpacked: the worktree is the prepared one, and no result is left.
	if _, err := os.Stat(filepath.Join(h.Worktree, "hello.txt")); err == nil {
		t.Errorf("hello.txt reached the worktree although every pull was refused")
	}
	if _, err := os.Stat(h.Worktree + ".input"); err == nil {
		t.Errorf("the result swap ran: %s.input exists", h.Worktree)
	}
	if ents, err := os.ReadDir(h.Worktree + ".result"); err == nil && len(ents) > 0 {
		t.Errorf("%s.result holds %d entries, want none", h.Worktree, len(ents))
	}
	// The key never appears in a log.
	logs := map[string]string{"executor log": r.log.String(), "done reason": st.Reason}
	for name, p := range map[string]string{"job log": h.LogPath, "stdout log": h.StdoutPath} {
		b, _ := os.ReadFile(p)
		logs[name] = string(b)
	}
	if rc, err := r.client.PodLogs(ctx, r.ns, podName, jobpod.ContainerPost, time.Time{}); err == nil {
		b, _ := io.ReadAll(io.LimitReader(rc, 1<<20))
		rc.Close()
		logs["post log"] = string(b)
	} else {
		t.Logf("post log not read: %v", err)
	}
	for name, s := range logs {
		for _, k := range []string{real[0], wrong} {
			if strings.Contains(s, k) {
				t.Errorf("a result key appears in the %s", name)
			}
		}
	}
}

// restartRoot is on the chart's -home claim, so it outlives the harness pod.
const restartRoot = "/home/ard/e2e-restart"

const (
	restartTracked   = "01E2ERESTARTTRACKED000000"
	restartUntracked = "01E2ERESTARTUNTRACKED0000"
)

// handoff is what the first controller leaves for the second: the job's handle
// as ard serve stores it in state, and the pod's UID to show it was not replaced.
type handoff struct {
	Handle executor.Handle
	UID    string
}

// TestInnerRestartBefore is the first controller: it starts a long job that
// state records (tracked) and one it does not (untracked), waits until both
// agents run, saves the tracked handle on the claim and exits without cleanup,
// as a crashed or restarted ard serve does.
func TestInnerRestartBefore(t *testing.T) {
	needInner(t)
	workspace.RemoveAllWritable(restartRoot)
	if err := os.MkdirAll(restartRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	r := newRig(t, restartRoot, true, nil)
	tracked := r.start(restartTracked, executor.NetworkAdvisory, 10*time.Minute, stubCmd("sleep", "540"))
	untracked := r.start(restartUntracked, executor.NetworkAdvisory, 10*time.Minute, stubCmd("sleep", "540"))
	p := r.waitAgentRunning(tracked, 5*time.Minute)
	r.waitAgentRunning(untracked, 5*time.Minute)
	b, err := json.Marshal(handoff{Handle: tracked, UID: p.Meta.UID})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(restartRoot, "handoff.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Logf("tracked %s (uid %s) and untracked %s are running; exiting without cleanup", tracked.JobID, p.Meta.UID, untracked.JobID)
}

// TestInnerRestartAfter is the restarted controller. A new executor over the
// same workspace runs the pool-adopt sweep with only the tracked job in state:
// the untracked pod goes, the tracked pod stays (same UID, no second pod) and
// reports Orphaned, as keys are not persisted. The Reaper's orphan path then
// kills it (Cleanup, keeping the worktree) and the job reads Gone.
func TestInnerRestartAfter(t *testing.T) {
	needInner(t)
	ctx := context.Background()
	t.Cleanup(func() { workspace.RemoveAllWritable(restartRoot) })
	b, err := os.ReadFile(filepath.Join(restartRoot, "handoff.json"))
	if err != nil {
		t.Fatal(err)
	}
	var ho handoff
	if err := json.Unmarshal(b, &ho); err != nil {
		t.Fatal(err)
	}
	h := ho.Handle
	r := newRig(t, restartRoot, false, nil)

	// pool-adopt: servecmd.sweepOrphans keeps the ids of running state jobs.
	if err := r.ex.Sweep(ctx, func(id string) bool { return id == h.JobID }); err != nil {
		t.Fatalf("sweep: %v", err)
	}
	r.waitPodGone(jobpod.PodName(restartUntracked), 2*time.Minute)
	sel := jobpod.LabelPartOf + "=ard," + jobpod.LabelComponent + "=" + jobpod.ComponentJob
	pods, err := r.client.ListPods(ctx, r.ns, sel)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, p := range pods {
		names = append(names, p.Meta.Name)
		if p.Meta.Name == jobpod.PodName(h.JobID) && p.Meta.UID != ho.UID {
			t.Errorf("tracked pod was replaced: uid %s, was %s", p.Meta.UID, ho.UID)
		}
	}
	if len(pods) != 1 || names[0] != jobpod.PodName(h.JobID) {
		t.Fatalf("job pods after the sweep = %v, want only %s", names, jobpod.PodName(h.JobID))
	}

	st, err := r.ex.Status(ctx, h)
	if err != nil {
		t.Fatal(err)
	}
	if st.State != executor.Orphaned || !st.Alive {
		t.Fatalf("tracked job after restart: %+v, want Orphaned and alive", st)
	}
	// The Reaper's actFinishOrphan: kill (Cleanup, keep the worktree), then close out.
	if err := r.ex.Cleanup(ctx, h, executor.CleanupOptions{KeepWorktree: true}); err != nil {
		t.Fatalf("reaper kill: %v", err)
	}
	r.waitPodGone(jobpod.PodName(h.JobID), 2*time.Minute)
	if st, err = r.ex.Status(ctx, h); err != nil || st.State != executor.Gone {
		t.Errorf("after the kill: %+v %v, want Gone", st, err)
	}
	// The close-out's final Cleanup removes the job's directories.
	if err := r.ex.Cleanup(ctx, h, executor.CleanupOptions{}); err != nil {
		t.Errorf("final cleanup: %v", err)
	}
	if _, err := os.Stat(h.Worktree); err == nil {
		t.Errorf("worktree %s still exists after the final cleanup", h.Worktree)
	}
}

// probes parses "probe <name> <code>" lines; 000 is no connection.
func probes(out string) map[string]string {
	m := map[string]string{}
	for _, l := range strings.Split(out, "\n") {
		if f := strings.Fields(l); len(f) == 3 && f[0] == "probe" {
			m[f[1]] = f[2]
		}
	}
	return m
}

// TestInnerNetwork runs a network: false and a network: true job (agent: the
// harness image, net mode) against the targets in ARD_E2E_TARGETS. The outer
// test has checked that an unrestricted pod reaches every target. Expected:
//   - neither job reaches a private range (10/8 echo pod, the API server on
//     172.16/12 and its ClusterIP) or 169.254.169.254;
//   - only the network: true job reaches the internet;
//   - the controller (this pod) reaches each job's result port (the pull) but
//     not the agent's listener on :9090, nor the echo pod in another namespace.
func TestInnerNetwork(t *testing.T) {
	needInner(t)
	targets := strings.Fields(os.Getenv("ARD_E2E_TARGETS"))
	if len(targets) == 0 {
		t.Fatal("ARD_E2E_TARGETS is empty")
	}
	r := newRig(t, scratch(t), true, nil)
	httpc := &http.Client{Timeout: 4 * time.Second}
	reach := func(u string) bool {
		resp, err := httpc.Get(u)
		if err != nil {
			return false
		}
		resp.Body.Close()
		return true
	}
	for _, tc := range []struct {
		name     string
		id       string
		network  executor.Network
		internet bool
	}{
		{"NetworkFalse", "01E2ENETWORKOFF0000000000", executor.NetworkNone, false},
		{"NetworkTrue", "01E2ENETWORKON00000000000", executor.NetworkOn, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r.t = t
			h := r.start(tc.id, tc.network, 4*time.Minute, stubCmd("net", targets...))
			r.cleanupOnce(h)
			pod := r.waitAgentRunning(h, 5*time.Minute)
			// The controller probes the agent's listener while the agent stays up.
			agentPort := "http://" + net.JoinHostPort(pod.Status.PodIP, "9090") + "/"
			var ctlReached []string
			for end := time.Now().Add(40 * time.Second); time.Now().Before(end); time.Sleep(2 * time.Second) {
				if reach(agentPort) {
					ctlReached = append(ctlReached, "agent:9090")
					break
				}
			}
			for _, tg := range targets {
				if n, u, _ := strings.Cut(tg, "="); n == "echo" && reach(u) {
					ctlReached = append(ctlReached, "echo")
				}
			}
			st := r.wait(h, 6*time.Minute)
			if st.State != executor.Exited || st.ExitCode != 0 {
				t.Fatalf("status = %+v, want Exited 0 (the controller pulls through the result port)", st)
			}
			out := r.stdout(h)
			got := probes(out)
			t.Logf("agent probes: %v; controller reached: %v", got, ctlReached)
			if got["self"] != "200" {
				t.Fatalf("the agent's own listener did not answer inside the pod (self=%q):\n%s", got["self"], out)
			}
			for _, tg := range targets {
				n, _, _ := strings.Cut(tg, "=")
				code, ok := got[n]
				if !ok {
					t.Errorf("no probe result for %s", n)
					continue
				}
				want := n == "internet" && tc.internet
				if reached := code != "000"; reached != want {
					t.Errorf("agent reached %s = %v (code %s), want %v", n, reached, code, want)
				}
			}
			if len(ctlReached) > 0 {
				t.Errorf("the controller reached %v; it may reach only the result port", ctlReached)
			}
		})
	}
}

// TestEcho is a plain HTTP listener: the Network scenario's echo target pod and
// the agent's own listener. It serves 200 on ARD_E2E_ECHO_PORT for
// ARD_E2E_ECHO_FOR (default 10m), and skips without the port.
func TestEcho(t *testing.T) {
	port := os.Getenv("ARD_E2E_ECHO_PORT")
	if port == "" {
		t.Skip("set ARD_E2E_ECHO_PORT to serve")
	}
	d, err := time.ParseDuration(envOr("ARD_E2E_ECHO_FOR", "10m"))
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "ok\n") })}
	go srv.Serve(ln)
	time.Sleep(d)
	srv.Close()
}

func b64(s string) string {
	return base64.StdEncoding.EncodeToString([]byte(s))
}

// keyRecorder passes result pulls through unchanged and records the bearer
// key, so a test can look for it where it must not be.
type keyRecorder struct {
	mu   sync.Mutex
	keys []string
}

func (k *keyRecorder) RoundTrip(req *http.Request) (*http.Response, error) {
	k.mu.Lock()
	k.keys = append(k.keys, strings.TrimPrefix(req.Header.Get("Authorization"), "Bearer "))
	k.mu.Unlock()
	return http.DefaultTransport.RoundTrip(req)
}

// codeFiles lists what the worker's code lane would commit from a pulled
// worktree: every changed path outside .ard/ and .ard-input/.
func codeFiles(t *testing.T, wt string) []committer.CodeFile {
	t.Helper()
	var out []committer.CodeFile
	for _, e := range strings.Split(gittest.Run(t, wt, "status", "--porcelain=v1", "-z", "-uall", "--no-renames"), "\x00") {
		if len(e) < 4 {
			continue
		}
		xy, p := e[:2], e[3:]
		if strings.HasPrefix(p, ".ard/") || strings.HasPrefix(p, ".ard-input/") {
			continue
		}
		if strings.Contains(xy, "D") {
			out = append(out, committer.CodeFile{Path: p, Delete: true})
			continue
		}
		out = append(out, committer.CodeFile{Path: p, Src: filepath.Join(wt, p)})
	}
	return out
}

var closeoutLogRE = regexp.MustCompile(`^\.ard/7/logs/worker-engineer-[0-9]{8}T[0-9]{6}(\.[0-9]{3})?Z\.log$`)

// TestInnerCloseOut runs a stub-agent job, then commits its result the way a
// worker does: the code lane (committer.Branches.CommitCode) pushes the code
// and close-out (committer.Branches.Commit) the role file and the log after
// close-out's own redactor, both through effects.Live and gitx with the
// controller's push token, to the fixture remote over HTTPS. It checks what
// landed, then that the server refuses every other push.
func TestInnerCloseOut(t *testing.T) {
	needInner(t)
	ctx := context.Background()
	keys := &keyRecorder{}
	r := newRig(t, scratch(t), true, &http.Client{Transport: keys, Timeout: time.Minute})
	const id = "01E2ECLOSEOUT000000000000"
	h := r.start(id, executor.NetworkAdvisory, 3*time.Minute, stubCmd("hello"))
	r.cleanupOnce(h)
	if st := r.wait(h, 8*time.Minute); st.State != executor.Exited || st.ExitCode != 0 {
		t.Fatalf("status = %+v, want Exited 0", st)
	}
	served := filepath.Join(r.root, "srv", fixtureRep+".git")
	remote := r.git.TLSBase + "/" + fixtureRep + ".git"
	git := func(args ...string) string { return strings.TrimSpace(gittest.Run(t, served, args...)) }
	mainBefore := git("rev-parse", "refs/heads/main")
	if mainBefore != h.BaseSHA {
		t.Fatalf("fixture main %s is not the job's BaseSHA %s", mainBefore, h.BaseSHA)
	}

	// The controller: its push token, a clone that trusts the test CA, and
	// the per-branch committer on the live effect layer, as ard serve wires it.
	pushTok, err := r.push.MintReadToken(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	gittest.Run(t, r.clone, "config", "http.sslCAInfo", r.git.CAFile)
	log := slog.New(slog.NewTextHandler(io.MultiWriter(os.Stderr, r.log), nil))
	g := gitx.New("")
	b := committer.NewBranches(committer.Config{RepoDir: r.clone, WorkDir: filepath.Join(r.root, "lanes"), RemoteURL: remote,
		Bot:   github.Identity{Login: "ard-e2e[bot]", ID: 4242},
		Token: func(context.Context) (string, error) { return pushTok.Value, nil }, Log: log},
		effects.NewLive(nil, g, log), g)
	t.Cleanup(func() { b.Close(context.Background()) })
	const title = "Say hello"
	branch := worker.BranchName("engineer", 7, title)

	// The worker's code push.
	code := committer.CodeRequest{Issue: 7, Role: "engineer", JobID: id, Type: "feat", Title: title, Body: "stub",
		Base: h.BaseSHA, Create: true, Files: codeFiles(t, h.Worktree)}
	if len(code.Files) == 0 {
		t.Fatal("the pulled worktree has no code change")
	}
	codeRes, err := b.CommitCode(ctx, branch, code)
	if err != nil {
		t.Fatalf("code commit: %v", err)
	}

	// Close-out: the role file and the log, through close-out's redactor with
	// the executor's live secrets, as ard serve's environ adds them.
	environ := func() []string {
		env := os.Environ()
		for i, v := range r.ex.Secrets() {
			env = append(env, fmt.Sprintf("ARD_K8S_TOKEN_%d=%s", i, v))
		}
		return env
	}
	red, err := closeout.JobRedactor(environ, closeout.HostPaths{Home: os.Getenv("HOME"), ArdRoot: filepath.Join(r.root, "ard"), TempDir: os.TempDir()}, nil)(
		closeout.Job{Worktree: h.Worktree, Home: h.Home})
	if err != nil {
		t.Fatal(err)
	}
	lr, err := red.Log(ctx, h.LogPath, filepath.Join(r.root, "redacted.log"))
	if err != nil || lr.Flagged {
		t.Fatalf("redact the log: flagged=%v err=%v", lr.Flagged, err)
	}
	logPath, err := redact.CommitPath(7, h.LogPath)
	if err != nil {
		t.Fatal(err)
	}
	roleRaw, err := os.ReadFile(filepath.Join(h.Worktree, ".ard/7/worker-engineer.md"))
	if err != nil {
		t.Fatal(err)
	}
	role, err := red.Text(ctx, roleRaw)
	if err != nil || role.Flagged {
		t.Fatalf("redact the role file: flagged=%v err=%v", role.Flagged, err)
	}
	outRes, err := b.Commit(ctx, branch, committer.Request{Issue: 7, Stage: "worker", Role: "engineer", Summary: "stub", JobID: id,
		Files: []committer.File{{Path: ".ard/7/worker-engineer.md", Data: role.Clean}, {Path: logPath, Data: lr.Clean}}})
	if err != nil {
		t.Fatalf("close-out commit: %v", err)
	}

	// What landed: main untouched, one new branch, two commits on BaseSHA.
	if refs := strings.Fields(git("for-each-ref", "--format=%(refname)")); len(refs) != 2 || refs[0] != "refs/heads/main" || refs[1] != "refs/heads/"+branch {
		t.Errorf("remote refs = %v, want main and %s", refs, branch)
	}
	if m := git("rev-parse", "refs/heads/main"); m != mainBefore {
		t.Errorf("main moved: %s, was %s", m, mainBefore)
	}
	head := git("rev-parse", "refs/heads/"+branch)
	if head != outRes.SHA {
		t.Errorf("branch head %s, close-out commit %s", head, outRes.SHA)
	}
	if got := strings.Fields(git("rev-list", "--reverse", h.BaseSHA+".."+head)); len(got) != 2 || got[0] != codeRes.SHA || got[1] != outRes.SHA {
		t.Fatalf("commits on the branch = %v, want [code %s, close-out %s]", got, codeRes.SHA, outRes.SHA)
	}
	for c, parent := range map[string]string{codeRes.SHA: h.BaseSHA, outRes.SHA: codeRes.SHA} {
		if ps := strings.Fields(git("rev-list", "--parents", "-n1", c)); len(ps) != 2 || ps[1] != parent {
			t.Errorf("commit %s has parents %v, want only %s", c, ps[1:], parent)
		}
	}
	if d := git("diff", "--name-status", h.BaseSHA, codeRes.SHA); d != "A\thello.txt" {
		t.Errorf("code commit diff = %q, want only hello.txt added", d)
	}
	// git lists paths sorted: the log (.ard/7/logs/...) before the role file.
	diff := strings.Split(git("diff", "--name-status", codeRes.SHA, outRes.SHA), "\n")
	if len(diff) != 2 || !strings.HasPrefix(diff[0], "A\t") || !closeoutLogRE.MatchString(strings.TrimPrefix(diff[0], "A\t")) || diff[1] != "A\t.ard/7/worker-engineer.md" {
		t.Errorf("close-out commit diff = %q, want one worker-engineer log and the role file added", diff)
	}
	if all := strings.Fields(git("diff", "--name-only", h.BaseSHA, head)); len(all) != 3 {
		t.Errorf("branch diff from BaseSHA = %v, want exactly 3 paths", all)
	}
	if c := gittest.Run(t, served, "show", head+":hello.txt"); c != "hello\n" {
		t.Errorf("hello.txt = %q", c)
	}
	if c := gittest.Run(t, served, "show", head+":.ard/7/worker-engineer.md"); c != "---\nrole: engineer\nstatus: done\nattempt: 1\n---\nstub\n" {
		t.Errorf("worker-engineer.md = %q", c)
	}
	logBlob := gittest.Run(t, served, "show", head+":"+logPath)
	if len(logBlob) > 1<<20 {
		t.Errorf("committed log is %d bytes, over 1 MiB", len(logBlob))
	}
	if !strings.Contains(logBlob, "== done") {
		t.Errorf("committed log lacks the agent's output:\n%s", logBlob)
	}
	r.toks.mu.Lock()
	secrets := append([]string(nil), r.toks.minted...)
	r.toks.mu.Unlock()
	keys.mu.Lock()
	secrets = append(secrets, keys.keys...)
	keys.mu.Unlock()
	secrets = append(secrets, pushTok.Value)
	for _, s := range secrets {
		if s != "" && (strings.Contains(logBlob, s) || strings.Contains(logBlob, b64(s))) {
			t.Errorf("the committed log holds a token or result key")
		}
	}
	if strings.Contains(logBlob, "/var/tmp") {
		t.Errorf("the committed log holds a /var/tmp host path")
	}

	// Refusals, checked against a clone of the result.
	work := filepath.Join(r.root, "pushcheck")
	gittest.Run(t, r.root, "clone", "-q", served, work)
	gittest.Run(t, work, "checkout", "-q", branch)
	gittest.Run(t, work, "commit", "-q", "--allow-empty", "-m", "next")
	push := func(tok string, args ...string) (string, error) {
		cmd := exec.Command("git", append([]string{"-c", "http.sslCAInfo=" + r.git.CAFile}, args...)...)
		if tok != "" {
			cmd.Args = append(cmd.Args[:1], append([]string{"-c", "http.extraheader=Authorization: Basic " + b64("x-access-token:"+tok)}, cmd.Args[1:]...)...)
		}
		cmd.Dir = work
		cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	readTok, err := r.toks.MintReadToken(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := push(readTok.Value, "ls-remote", remote); err != nil {
		t.Errorf("a live read token cannot fetch (control): %v\n%s", err, out)
	}
	refusals := []struct {
		name, tok string
		args      []string
		want      string // in git's output; "" = any failure
	}{
		{"ReadTokenPush", readTok.Value, []string{"push", remote, "HEAD:refs/heads/" + branch}, "403"},
		{"PushToMain", pushTok.Value, []string{"push", remote, "HEAD:refs/heads/main"}, "refusing a push to refs/heads/main"},
		{"PushOtherRef", pushTok.Value, []string{"push", remote, "HEAD:refs/heads/other"}, "refusing a push to refs/heads/other"},
		{"ForcePush", pushTok.Value, []string{"push", "--force", remote, h.BaseSHA + ":refs/heads/" + branch}, ""},
		{"Delete", pushTok.Value, []string{"push", remote, ":refs/heads/" + branch}, ""},
		{"NoToken", "", []string{"push", remote, "HEAD:refs/heads/" + branch}, ""},
	}
	for _, c := range refusals {
		if out, err := push(c.tok, c.args...); err == nil || !strings.Contains(out, c.want) {
			t.Errorf("%s: push not refused as expected (err %v, want %q):\n%s", c.name, err, c.want, out)
		}
	}
	if hd := git("rev-parse", "refs/heads/"+branch); hd != head {
		t.Errorf("the branch moved during the refusal checks: %s, was %s", hd, head)
	}
	// A fast-forward with the live push token lands (control), and the same
	// push after revoking it does not.
	if out, err := push(pushTok.Value, "push", remote, "HEAD:refs/heads/"+branch); err != nil {
		t.Errorf("a live push token cannot fast-forward the branch (control): %v\n%s", err, out)
	}
	gittest.Run(t, work, "commit", "-q", "--allow-empty", "-m", "after revoke")
	r.push.RevokeToken(ctx, pushTok.Value)
	if out, err := push(pushTok.Value, "push", remote, "HEAD:refs/heads/"+branch); err == nil {
		t.Errorf("RevokedPushToken: push accepted:\n%s", out)
	}
	if m := git("rev-parse", "refs/heads/main"); m != mainBefore {
		t.Errorf("main moved during the refusal checks: %s", m)
	}
}

// TestInnerReadOnly runs a read-only, reviewer-shaped job (stage review,
// Manifest.ReadOnly) whose agent tries to write under /work (#556): pre must
// succeed although /work is a mount point it cannot chmod, the job completes,
// every write fails, and the pulled tree holds none of them.
func TestInnerReadOnly(t *testing.T) {
	needInner(t)
	ctx := context.Background()
	r := newRig(t, scratch(t), true, nil)
	const id = "01E2EREADONLY000000000000"
	h, err := r.ex.Prepare(ctx, executor.Job{ID: id, Repo: fixtureRep, Issue: 7, Stage: "review", Role: "eng-review",
		RepoDir: r.clone, Ref: "HEAD", RoleDir: filepath.Join(r.clone, reviewerDir), Network: executor.NetworkAdvisory,
		RoleSource: executor.RoleSource{SHA: r.sha, Path: reviewerDir}, ReadOnly: true, Timeout: 3 * time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	if h, err = r.ex.Start(ctx, h, stubCmd("readonly")); err != nil {
		t.Fatal(err)
	}
	r.cleanupOnce(h)
	st := r.wait(h, 8*time.Minute)
	if st.State != executor.Exited || st.ExitCode != 0 {
		t.Fatalf("status = %+v, want Exited 0 (pre must succeed on a read-only job)", st)
	}
	pod, err := r.client.GetPod(ctx, r.ns, jobpod.PodName(id))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range pod.Spec.Containers {
		for _, m := range c.VolumeMounts {
			if m.MountPath == jobpod.MountWork && !m.ReadOnly {
				t.Errorf("%s mounts %s read-write", c.Name, m.MountPath)
			}
		}
	}
	out := r.stdout(h)
	t.Logf("agent:\n%s", out)
	if !strings.Contains(out, "== done") {
		t.Fatalf("the agent's output is missing or truncated:\n%s", out)
	}
	for _, what := range []string{"root", "subdir", "overwrite", "mkdir"} {
		if !strings.Contains(out, "write "+what+" denied: ") {
			t.Errorf("the agent's %s write under /work was not refused", what)
		}
	}
	for _, p := range []string{"ro-probe.txt", ".ard/ro-probe.txt", "ro-dir"} {
		if _, err := os.Lstat(filepath.Join(h.Worktree, p)); err == nil {
			t.Errorf("%s reached the pulled worktree", p)
		}
	}
	if b, err := os.ReadFile(filepath.Join(h.Worktree, reviewerDir, "prompt.txt")); err != nil || string(b) != "review\n" {
		t.Errorf("the reviewer prompt changed: %q %v", b, err)
	}
}
