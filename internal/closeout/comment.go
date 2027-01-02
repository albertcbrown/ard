package closeout

import (
	"fmt"
	"github.com/albertcbrown/ard/internal/timefmt"
	"slices"
	"strings"

	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/labels"
)

const (
	maxSummaryRunes = 4000
	maxReasonRunes  = 300
	markerPrefix    = "<!-- ard:closeout job="
)

// marker is the hidden first line of the close-out comment. Resume looks for
// it so a replay never posts a second comment.
func marker(jobID string, attempt int) string {
	return fmt.Sprintf("%s%s attempt=%d -->", markerPrefix, jobID, attempt)
}

func markerFor(jobID string) string { return markerPrefix + jobID + " " }

// Sanitize makes agent text safe to post: it cannot forge an ard marker
// (<!-- ard:closeout, ard:status, ard:fp) and cannot ping anyone. The worker
// loop uses it for the PR body.
func Sanitize(s string) string { return sanitize(s) }

// sanitize is Sanitize.
func sanitize(s string) string {
	s = strings.ReplaceAll(s, "<!--", "&lt;!--")
	var b strings.Builder
	rs := []rune(s)
	for i, r := range rs {
		b.WriteRune(r)
		if r == '@' && i+1 < len(rs) && isAlnum(rs[i+1]) {
			b.WriteRune('​')
		}
	}
	return b.String()
}

func isAlnum(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
}

// codeSpan renders s on one line inside backticks, cut to max runes.
func codeSpan(s string, max int) string {
	s = strings.Join(strings.Fields(strings.ReplaceAll(s, "`", "'")), " ")
	if r := []rune(s); len(r) > max {
		s = string(r[:max-1]) + "…"
	}
	return "`" + sanitize(s) + "`"
}

// cutSummary cuts s to maxSummaryRunes at a line end.
func cutSummary(s string) string {
	r := []rune(s)
	if len(r) <= maxSummaryRunes {
		return s
	}
	cut := string(r[:maxSummaryRunes])
	if i := strings.LastIndex(cut, "\n"); i > 0 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, "\n") + "\n… (truncated; full text in the committed file)"
}

func headerWord(p Plan) string {
	switch p.Outcome {
	case OutcomeNeedsHuman, OutcomeNeedsNetwork:
		if p.Status == StatusBlocked {
			return "blocked"
		}
		return "needs-human"
	case OutcomeWaiting:
		return "blocked"
	case OutcomeRetry:
		return "retrying"
	case OutcomeLimited:
		return "usage limit"
	default:
		return string(p.Outcome)
	}
}

// fenceFor returns a code fence one backtick longer than the longest backtick
// run in s, and at least three, so s cannot close it.
func fenceFor(s string) string {
	longest, run := 0, 0
	for _, r := range s {
		if r == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	return strings.Repeat("`", max(3, longest+1))
}

// evidenceLines are the extra lines of a failed or retry comment: what will
// happen next, the log tail and how long the evidence is kept. Host paths are
// never printed; they would reveal the user's home directory.
func evidenceLines(r Record) (before []string, tail string) {
	p := r.Plan
	if p.Outcome != OutcomeFailed && p.Outcome != OutcomeRetry && p.Outcome != OutcomeLimited {
		return nil, ""
	}
	if p.Outcome == OutcomeRetry {
		before = append(before, "Retrying once as a new job.")
	}
	if p.Outcome == OutcomeLimited {
		before = append(before, limitLine(r.Job.Cause))
	}
	switch {
	case p.Tail != "":
		s := sanitize(p.Tail)
		f := fenceFor(s)
		tail = "Last log lines:\n" + f + "\n" + s + "\n" + f
	case p.TailWithheld:
		tail = "Log tail withheld."
	}
	if !p.KeepUntil.IsZero() {
		before = append(before, fmt.Sprintf("Kept until %s (worktree and host files of job `%s`); add `%s` to hold them longer.",
			timefmt.Current().DateTime(p.KeepUntil), r.Job.ID, labels.Keep))
	}
	return before, tail
}

// limitLine says when a usage-limit stop re-runs. The family is a fixed word
// (opus, sonnet) or "account"; nothing the CLI printed is echoed.
func limitLine(c Cause) string {
	who := "account"
	if c.Family != "" {
		who = c.Family
	}
	if c.ResetsAt.IsZero() {
		return "Paused for usage limit; re-runs after the reset (" + sanitize(who) + ")."
	}
	return fmt.Sprintf("Paused for usage limit until %s (%s); re-runs after the reset.",
		timefmt.Current().DateTime(c.ResetsAt), sanitize(who))
}

// IsStageComment reports whether body is a close-out comment written by
// RenderComment for one of the stages: it starts with the marker and its
// next line is the "**ard · <stage>:<role> · ...**" header.
func IsStageComment(body string, stages ...string) bool {
	if !strings.HasPrefix(body, markerPrefix) {
		return false
	}
	_, rest, ok := strings.Cut(body, "\n")
	if !ok {
		return false
	}
	line, _, _ := strings.Cut(rest, "\n")
	head, ok := strings.CutPrefix(line, "**ard · ")
	if !ok {
		return false
	}
	st, _, ok := strings.Cut(head, ":")
	return ok && slices.Contains(stages, st)
}

// Report is the four parts a stopped (needs-human, blocked, needs-network)
// report body may carry. A part that is missing, empty or repeated is "".
type Report struct{ Tried, StuckAt, Decision, NextStep string }

// ParseReport reads the report headings from a report body. Decision is the
// first non-blank line of its section; empty or "None." gives "".
func ParseReport(summary string) Report {
	doc := parsePlan([]byte(summary))
	part := func(heading string) string {
		var text string
		n := 0
		for _, s := range doc.sections {
			if s.heading == heading {
				n++
				text = s.text
			}
		}
		if n != 1 {
			return ""
		}
		text = strings.TrimPrefix(text, strings.SplitN(text, "\n", 2)[0])
		return strings.TrimSpace(text)
	}
	r := Report{Tried: part("Tried"), StuckAt: part("Stuck at"), NextStep: part("Smallest next step")}
	d := part("Decision needed")
	if i := strings.IndexByte(d, '\n'); i >= 0 {
		d = d[:i]
	}
	d = strings.TrimSpace(d)
	if d != "None." {
		r.Decision = d
	}
	return r
}

// decisionLine is the promoted Decision needed line, or "" when none applies.
func decisionLine(p Plan) string {
	switch p.Status {
	case "needs-human", "blocked", "needs-network":
	default:
		return ""
	}
	if !(p.Outcome == OutcomeNeedsHuman || (p.Outcome == OutcomeNeedsNetwork && !p.Bounced)) {
		return ""
	}
	d := ParseReport(p.Summary).Decision
	if d == "" {
		return ""
	}
	return "**Decision needed:** " + codeSpan(d, maxReasonRunes)
}

// RenderComment builds the close-out comment for a record. In dry-run, or
// when nothing was committed, output paths are plain text with no link.
func RenderComment(r Record, repo github.Repo, dryRun bool) string {
	j, p := r.Job, r.Plan
	var b strings.Builder
	b.WriteString(marker(j.ID, j.Attempt) + "\n")
	fmt.Fprintf(&b, "**ard · %s:%s · %s**\n", j.Stage, j.Role, headerWord(p))
	if d := decisionLine(p); d != "" {
		b.WriteString("\n" + d + "\n")
	}
	if s := strings.TrimSpace(p.Summary); s != "" {
		b.WriteString("\n" + sanitize(cutSummary(s)) + "\n")
	}
	if p.Reason != "" {
		b.WriteString("\n" + codeSpan(p.Reason, maxReasonRunes) + "\n")
	}
	if len(p.Network) > 0 {
		b.WriteString("\nNetwork inputs needed:\n")
		for _, n := range p.Network {
			fmt.Fprintf(&b, "- %s: %s · %s", sanitize(n.What), codeSpan(n.URL, MaxNetworkURL), sanitize(n.Why))
			if n.Verify != "" {
				b.WriteString(" · verify: " + sanitize(n.Verify))
			}
			b.WriteString("\n")
		}
		if p.Bounced {
			b.WriteString("\nSent to the triage engineer to plan how to provide these inputs; the worker re-runs afterwards.\n")
		}
	}
	var lines []string
	if len(p.Requests) > 0 {
		names := make([]string, len(p.Requests))
		for i, l := range p.Requests {
			names[i] = "`" + l.Name + "`"
		}
		lines = append(lines, "Requested next: "+strings.Join(names, ", "))
	}
	if len(p.Deferred) > 0 {
		names := make([]string, len(p.Deferred))
		for i, d := range p.Deferred {
			names[i] = "`" + d.String() + "`"
		}
		lines = append(lines, "Deferred until the PR exists: "+strings.Join(names, ", "))
	}
	if len(p.Skipped) > 0 {
		parts := make([]string, len(p.Skipped))
		for i, s := range p.Skipped {
			parts[i] = codeSpan(s.Entry, 60) + " (" + sanitize(s.Why) + ")"
		}
		lines = append(lines, "Skipped: "+strings.Join(parts, ", "))
	}
	lines = append(lines, workerLines(j)...)
	if j.TokensUnreported {
		lines = append(lines, "Tokens not reported: this job's token use is not counted, so the day's token count for this role is low.")
	}
	if out := outputLine(r, repo, dryRun); out != "" {
		lines = append(lines, out)
	}
	extra, tail := evidenceLines(r)
	lines = append(lines, extra...)
	if len(lines) > 0 {
		b.WriteString("\n" + strings.Join(lines, "\n") + "\n")
	}
	if tail != "" {
		b.WriteString("\n" + tail + "\n")
	}
	if p.WaitNote != "" {
		b.WriteString("\n" + p.WaitNote + "\n")
	}
	if p.Outcome == OutcomeWaiting && len(p.Blockers) > 0 {
		b.WriteString("\n" + waitLine(p.Blockers) + "\n")
	}
	return b.String()
}

// waitLine is the last line of a waiting comment.
func waitLine(blockers []int) string {
	ns := slices.Clone(blockers)
	slices.Sort(ns)
	parts := make([]string, len(ns))
	for i, n := range ns {
		parts[i] = fmt.Sprintf("#%d", n)
	}
	verb := "close"
	if len(ns) == 1 {
		verb = "closes"
	}
	return "ard re-triages this when " + strings.Join(parts, ", ") + " " + verb + "."
}

func outputLine(r Record, repo github.Repo, dryRun bool) string {
	j, p := r.Job, r.Plan
	link := func(path string) string {
		if dryRun || r.SHA == "" {
			return path
		}
		return fmt.Sprintf("[%s](https://github.com/%s/%s/blob/%s/%s)", path, repo.Owner, repo.Name, r.SHA, path)
	}
	var parts []string
	if p.RolePath != "" {
		parts = append(parts, link(p.RolePath))
	}
	switch {
	case p.LogPath != "":
		parts = append(parts, "log "+link(p.LogPath))
	case p.LogWithheld:
		parts = append(parts, "log withheld (secret scan)")
	}
	for _, e := range p.ExtraLogPaths {
		parts = append(parts, "log "+link(e))
	}
	if len(parts) == 0 {
		return ""
	}
	parts = append(parts, fmt.Sprintf("job `%s`", j.ID), fmt.Sprintf("attempt %d", j.Attempt))
	return "Output: " + strings.Join(parts, " · ")
}
