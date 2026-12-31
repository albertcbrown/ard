package servecmd

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/albertcbrown/ard/internal/agent"
	"github.com/albertcbrown/ard/internal/agent/claude"
	"github.com/albertcbrown/ard/internal/agent/kimi"
	"github.com/albertcbrown/ard/internal/executor"
	"github.com/albertcbrown/ard/internal/logtail"
	"github.com/albertcbrown/ard/internal/state"
	"github.com/albertcbrown/ard/internal/ui"
)

// committedLogs reads the committed, redacted log of a finished job.
type committedLogs interface {
	// CommittedLog returns the log; ok is false when none is committed (yet).
	CommittedLog(ctx context.Context, jobID string) (content string, ok bool, err error)
}

// CommittedLog implements committedLogs on the job page's source. It returns
// the raw .jsonl when one is committed, so transcript, parsed and raw modes work.
func (s *jobInfoSource) CommittedLog(ctx context.Context, jobID string) (string, bool, error) {
	_, files, err := s.Job(ctx, jobID)
	if err != nil {
		return "", false, err
	}
	for _, f := range files {
		if f.Label == "log" && f.Present {
			// A job closed out since #1042 has the raw stream beside its
			// readable .log. An older job has only a JSONL .log, which the
			// parser reads as it is; a readable .log without a .jsonl shows
			// as plain text.
			if raw, ok, err := s.rawSibling(ctx, f.Path); err != nil || ok {
				return raw, ok, err
			}
			return s.File(ctx, jobID, f.Path)
		}
	}
	return "", false, nil
}

// agentLogSource implements ui.AgentLogSource. A running job is read only
// through the host-local <log>.tail file the controller keeps; the job log
// itself is never opened. A finished job is read only from the committed,
// redacted copy.
type agentLogSource struct {
	store     jobStore
	committed committedLogs
	displayer map[string]agent.Displayer // by stream format: "claude", "kimi"
}

func newAgentLogSource(store jobStore, committed committedLogs) *agentLogSource {
	return &agentLogSource{store: store, committed: committed, displayer: map[string]agent.Displayer{
		"claude": claude.New(claude.Options{}), "kimi": kimi.New(kimi.Options{}),
	}}
}

// AgentLog serves two callers: the Log tab and the job page, which tails a
// running job live through it.
func (s *agentLogSource) AgentLog(ctx context.Context, jobID string) (ui.AgentLogResult, error) {
	j, err := s.store.Job(ctx, jobID)
	if err != nil {
		return ui.AgentLogResult{}, fmt.Errorf("load job: %w", err)
	}
	if j.Stage == "scanner" {
		return ui.AgentLogResult{State: ui.LogNone, Note: "not an agent job"}, nil
	}
	if j.Status == state.StatusRunning {
		var h executor.Handle
		if len(j.Handle) == 0 || json.Unmarshal(j.Handle, &h) != nil || h.LogPath == "" {
			return ui.AgentLogResult{State: ui.LogRunning}, nil
		}
		c, _, err := readLogFile(h.LogPath + logtail.Suffix) // no tail yet: empty
		if err != nil {
			return ui.AgentLogResult{}, err
		}
		return ui.AgentLogResult{State: ui.LogRunning, Entries: s.parse(c)}, nil
	}
	c, ok, err := s.committed.CommittedLog(ctx, jobID)
	if err != nil {
		return ui.AgentLogResult{}, err
	}
	if !ok {
		return ui.AgentLogResult{State: ui.LogWithheld, Note: "no redacted copy committed yet"}, nil
	}
	return ui.AgentLogResult{State: ui.LogRedacted, Entries: s.parse(c)}, nil
}

// parse splits a stream-json log and parses each line with the adapter whose
// format the log has: Kimi lines start with a role, Claude lines with a type.
func (s *agentLogSource) parse(content string) []ui.AgentEntry {
	var lines []string
	for _, l := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(l) != "" {
			lines = append(lines, l)
		}
	}
	if len(lines) == 0 {
		return nil
	}
	d := s.displayer["claude"]
	if strings.HasPrefix(strings.TrimSpace(lines[0]), `{"role"`) {
		d = s.displayer["kimi"]
	}
	out := make([]ui.AgentEntry, 0, len(lines))
	for _, l := range lines {
		e := ui.AgentEntry{Raw: l}
		for _, dl := range d.Display([]byte(l)) {
			e.Lines = append(e.Lines, ui.AgentLine{Kind: string(dl.Kind), Text: dl.Text, Tool: dl.Tool, Arg: dl.Arg,
				Body: dl.Body, Input: dl.Input, Detail: dl.Detail, Tokens: dl.Tokens, Time: dl.Time,
				Status: dl.Status, Turns: dl.Turns, DurationMS: dl.DurationMS, InputTokens: dl.InputTokens,
				OutputTokens: dl.OutputTokens, CacheTokens: dl.CacheTokens, CostUSD: dl.CostUSD, Result: dl.Result})
		}
		out = append(out, e)
	}
	return out
}

func newUISources(store jobStore, g jobGit, clone string, sc *scannerInfoSource) uiSources {
	ji := newJobInfoSource(store, g, clone)
	return uiSources{ji, sc, newAgentLogSource(store, ji), nil, nil, nil}
}
